import contextlib
from dataclasses import replace
import io
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from types import SimpleNamespace
from unittest.mock import patch

import paired_backup as pair


def describe(path):
    return dict(name=path.name, size=path.stat().st_size, sha256=pair.digest(path))


class TestPairedBackup(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        root = Path(temp.name).resolve()
        self.state, self.lib, self.dest = (root / s for s in ("state", "library", "target"))
        for p in (self.state, self.lib, self.dest):
            p.mkdir(mode=0o700)
        for sub in pair.DIRS:
            (self.lib / sub).mkdir()
        (self.state / pair.DB).write_bytes(b"private db")
        (self.lib / "blobs" / "test").write_bytes(b"private fixture")
        (self.lib / ".media-core-root").write_text("a"*64 + "\n")
        self.cfg = pair.Config(Path(sys.executable), self.state, self.lib, self.dest,
                               pair.identity(self.state), pair.identity(self.lib)+":"+"a"*64,
                               pair.identity(self.dest))
        self.calls = []
        self.error = ""
        self.job = pair.PairedBackup(self.cfg, disks=lambda p: {p}, run=self.fake)

    def fake(self, args, **kwargs):
        self.assertFalse(kwargs["shell"])
        self.assertNotIn("--force", args)
        self.calls.append(args[1])
        if self.error == "busy":
            return subprocess.CompletedProcess(args, 4, b"secret path")
        if args[1] == "backup":
            self.assertIn("--with-library", args)
            parent = Path(args[args.index("--dest")+1])
            (parent / ".media-core-archive.lock").touch()
            arc = parent / "snapshot"
            arc.mkdir(mode=0o700)
            shutil.copyfile(self.state / pair.DB, arc / pair.DB)
            shutil.copytree(self.lib, arc / "library", ignore=shutil.ignore_patterns(".media-core-root"))
            (arc / "library" / "staging").mkdir()
            art = arc / "artwork-cache" / "cover"
            art.parent.mkdir()
            art.write_bytes(b"private cover")
            entry = describe(arc / "library/blobs/test")
            entry["name"] = "blobs/test"
            m = dict(format=pair.FORMAT, db=describe(arc / pair.DB), schema=25,
                     library=dict(directories=sorted(pair.DIRS), files=[entry],
                                  rows=dict.fromkeys(pair.TABLES, 0)),
                     artwork=dict(files=[describe(art)], missing=[]))
            (arc / pair.MANIFEST).write_text(json.dumps(m))
            data = dict(m, archive=str(arc))
            if self.error == "interrupt":
                raise InterruptedError()
            if self.error == "wrong_format":
                data["format"] = "media-core-snapshot-v2"
        else:
            self.assertEqual(args[1], "restore")
            self.assertEqual(args[3], "--stage-pair")
            if self.error == "stage":
                return subprocess.CompletedProcess(args, 2, b"private path")
            arc, dst = Path(args[2]), Path(args[4])
            self.assertFalse(dst.exists())
            self.assertEqual(dst.parent.stat().st_mode & 0o777, 0o700)
            shutil.copytree(arc, dst)
            state = dst / "state"
            state.mkdir()
            for f in (pair.DB, "artwork-cache"):
                (dst / f).rename(state / f)
            data = dict(status="staged", dispatch_started=False, state_dir=str(state),
                        library_root=str(dst / "library"), schema=25, db=describe(state / pair.DB))
            if self.error == "corrupt_stage":
                (dst / "library/blobs/test").write_bytes(b"wrong")
            if self.error == "wrong_stage":
                data["state_dir"] = str(self.state)
            if self.error == "changed_archive":
                (arc / "artwork-cache/cover").write_bytes(b"changed")
        return subprocess.CompletedProcess(args, 0, json.dumps(dict(ok=True, data=data)).encode())

    def capture(self):
        return self.job.capture()["name"]

    def good(self):
        name = self.capture()
        folder = self.dest / name
        self.assertFalse((folder / pair.RECEIPT).exists())
        self.job.verify(name)
        self.assertTrue((folder / pair.RECEIPT).is_file())
        return folder

    def test_preview_repeat_and_last_good(self):
        first, second = self.good(), self.good()
        receipt = second / pair.RECEIPT
        previous = receipt.stat().st_ino
        self.assertEqual(self.job.verify(second.name, 1)["eligible"], 1)
        self.assertTrue(first.exists())
        self.assertEqual(previous, receipt.stat().st_ino)
        self.assertEqual(self.job.verify(first.name, 1, True)["removed"], 0)
        self.assertEqual(self.job.verify(second.name, 1, True)["removed"], 1)
        self.assertFalse(first.exists())
        self.assertEqual(self.job.verify(second.name, 1, True)["removed"], 0)
        self.assertTrue(receipt.is_file())

    def test_interruption_marker_link_and_v2(self):
        older = self.good()
        swapped = self.good()
        shutil.copyfile(older / pair.RECEIPT, swapped / pair.RECEIPT)
        linked = self.good()
        sentinel = self.state / pair.DB
        path = linked / "snapshot/library/blobs/test"
        path.unlink()
        path.symlink_to(sentinel)
        extra = self.good()
        (extra / "snapshot/library/keep").touch()
        self.error = "interrupt"
        with self.assertRaises(InterruptedError):
            self.capture()
        partial = next(p for p in self.dest.iterdir() if not (p / pair.CAPTURE).exists())
        self.error = ""
        unc = self.dest / "media-core-auto-20261230T010000Z"
        unc.mkdir()
        unc.with_suffix(".verified").touch()
        (self.dest / "other").touch()
        current = self.good()
        for invalid in (swapped, linked, extra, partial):
            with self.assertRaises((pair.Rejected, OSError)):
                self.job.verify(invalid.name, 1, True)
        self.assertTrue(older.exists())
        self.assertEqual(self.job.verify(current.name, 1, True)["removed"], 1)
        for kept in (swapped, linked, extra, partial, unc, unc.with_suffix(".verified"),
                     self.dest / "other", current):
            self.assertTrue(kept.exists())
        self.assertTrue(path.is_symlink())
        self.assertEqual(sentinel.read_bytes(), b"private db")

    def test_stage_and_capture_failures(self):
        old = self.good()
        for reason in ("busy", "wrong_format"):
            self.error = reason
            with self.assertRaises(pair.Rejected):
                self.capture()
        for reason in ("stage", "wrong_stage", "corrupt_stage", "changed_archive"):
            self.error = reason
            name = self.capture()
            with self.assertRaises(pair.Rejected):
                self.job.verify(name, 1, True)
            self.assertFalse((self.dest / name / pair.RECEIPT).exists())
            self.assertTrue((old / pair.RECEIPT).exists())
        self.assertFalse(list(self.dest.glob(".trial-*")))

    def test_preflight_no_writes(self):
        for cfg in (replace(self.cfg, dest_id="wrong"), replace(self.cfg, state_id="wrong"),
                    replace(self.cfg, library_id="wrong")):
            with self.assertRaises(pair.Rejected):
                pair.PairedBackup(cfg, lambda p: {p}, self.fake).capture()
        with self.assertRaisesRegex(pair.Rejected, "shared_disk"):
            pair.PairedBackup(self.cfg, lambda p: {1}, self.fake).capture()
        with self.assertRaisesRegex(pair.Rejected, "insufficient_space"):
            pair.PairedBackup(self.cfg, lambda p: {p}, self.fake,
                              lambda p: SimpleNamespace(free=1)).capture()
        self.lib.rename(self.lib.with_name("offline"))
        with self.assertRaises(OSError):
            self.capture()
        self.assertFalse(self.lib.exists())
        self.assertEqual(list(self.dest.iterdir()), [])
        self.assertEqual(self.calls, [])

    def test_lost_destination_and_lock(self):
        with self.job.lock():
            with self.assertRaises(BlockingIOError):
                self.capture()
        moved = self.dest.with_name("moved")
        self.dest.rename(moved)
        with self.assertRaises(OSError):
            self.capture()
        self.assertFalse(self.dest.exists())
        self.dest.symlink_to(moved)
        with self.assertRaises(pair.Rejected):
            self.capture()
        self.assertFalse(list(moved.iterdir()))

    def test_no_cleanup_on_late_change(self):
        old, current = self.good(), self.good()
        plan = self.job.retention_plan
        def changed(*args):
            items = plan(*args)
            (old / "snapshot" / pair.DB).write_bytes(b"changed")
            return items
        with patch.object(self.job, "retention_plan", changed):
            with self.assertRaises(pair.Rejected):
                self.job.verify(current.name, 1, True)
        self.assertTrue((old / pair.RECEIPT).exists())

    def test_source_binding_and_conflicting_json(self):
        old = self.good()
        other = self.good()
        # Same backup volume, different library identity and state root.
        fresh = self.state.with_name("another-state")
        shutil.copytree(self.state, fresh)
        (self.lib / ".media-core-root").write_text("b"*64 + "\n")
        self.job.cfg = replace(self.cfg, state=fresh, state_id=pair.identity(fresh),
                               library_id=pair.identity(self.lib)+":"+"b"*64)
        with self.assertRaises(pair.Rejected):
            self.job.verify(other.name, 1, True)
        new = self.good()
        self.assertEqual(self.job.verify(new.name, 1, True)["removed"], 0)
        self.assertTrue(old.exists() and other.exists())
        receipt = new / pair.RECEIPT
        receipt.write_bytes(b'{"sha256": "conflicting", ' + receipt.read_bytes()[1:])
        latest = self.good()
        self.assertEqual(self.job.verify(latest.name, 1, True)["removed"], 0)
        self.assertTrue(receipt.exists())
        with self.assertRaises(pair.Rejected):
            self.job.verify(new.name, 1, True)

    def test_redacted_output(self):
        args = [v for k, val in vars(self.cfg).items()
                for v in ("--" + k.replace("_", "-"), str(val))]
        with contextlib.redirect_stdout(io.StringIO()) as out:
            self.assertEqual(pair.main(args + ["verify", "../foreign"]), 1)
        self.assertNotIn(str(self.dest.parent), out.getvalue())
        self.assertNotIn("private", out.getvalue())


def load_tests(loader, tests, pattern):
    if not tests.countTestCases():
        raise RuntimeError("no paired backup tests collected")
    return tests
