#!/usr/bin/env python3
"""Private, offline v3 snapshots. Never schedule, stop or start services."""
import argparse
from contextlib import contextmanager
from dataclasses import dataclass
import datetime as dt
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import stat
import subprocess
import tempfile

FORMAT = "media-core-snapshot-v3"
DB = "media-core.db"
MANIFEST = "manifest.json"
DIRS = {"artwork", "blobs", "inbox", "quarantine", "snapshots", "sources", "translations"}
TABLES = {"content_sources", "content_revisions", "content_chapters",
          "translation_versions", "translation_chapters"}
NAME = re.compile(r"mc-pair-(\d{8}T\d{12}Z)-[a-f0-9]{16}")
RECEIPT = "verified.json"
CAPTURE = "capture.json"


class Rejected(Exception):
    """Only fixed, non-sensitive reasons reach the command output."""


def require(ok, reason="invalid_archive"):
    if not ok:
        raise Rejected(reason)


def disk_set(root):
    """Fail closed on unsupported filesystems. Collapse partitions and DM/MD."""
    dev = root.stat().st_dev
    node = Path(f"/sys/dev/block/{os.major(dev)}:{os.minor(dev)}").resolve(strict=True)

    def leaves(device):
        if (device / "partition").exists():
            device = device.parent
        slaves = list((device / "slaves").iterdir())
        if slaves:
            return set().union(*(leaves(p.resolve(strict=True)) for p in slaves))
        require("virtual" not in device.parts, "unsupported_volume")
        return {device}
    return leaves(node)


def identity(path):
    info = path.lstat()
    require(stat.S_ISDIR(info.st_mode) and path.is_absolute() and path != Path("/")
            and path.resolve(strict=True) == path, "unexpected_root")
    return f"{info.st_dev}:{info.st_ino}"


def private(path):
    ident = identity(path)
    info = path.stat()
    require(info.st_uid == os.geteuid() and stat.S_IMODE(info.st_mode) == 0o700,
            "private_directory_required")
    return ident


def regular(path):
    info = path.lstat()
    require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1, "unsafe_entry")
    return info


def digest(path):
    regular(path)
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def inventory(root):
    """Walk observed paths only, never paths constructed from manifest strings."""
    device = root.stat().st_dev
    identity(root)
    for parent, dirs, files in os.walk(root, onerror=raise_io):
        for name in dirs + files:
            item = Path(parent) / name
            info = item.lstat()
            require(info.st_dev == device and not item.is_symlink(), "unsafe_entry")
            if stat.S_ISDIR(info.st_mode):
                require(not os.path.ismount(item), "nested_mount")
                yield item, None
            else:
                yield item, regular(item).st_size


def raise_io(error):
    raise error


def footprint(root):
    # Include room for small files, directories and their manifest entries.
    return sum((size or 0) + 8192 for _, size in inventory(root))


def check_tree(root, staged=False):
    manifest = root / MANIFEST
    regular(manifest)
    m = json.loads(manifest.read_bytes())
    require(m["format"] == FORMAT and type(m["schema"]) is int and m["schema"] > 0)
    lib, art = m["library"], m["artwork"]
    require(isinstance(lib["rows"],dict) and isinstance(lib["directories"],list)
            and isinstance(lib["files"],list) and isinstance(art["files"],list))
    require(set(lib["rows"]) == TABLES and all(type(n) is int and n >= 0
            for n in lib["rows"].values()))
    require(DIRS <= set(lib["directories"]) and m["db"]["name"] == DB)
    require(isinstance(art["missing"], list) and not art["missing"], "missing_cover")
    prefix = "state/" if staged else ""
    # CLI reconciliation creates only this empty transient directory.
    expected = {"library": None, "library/staging": None,
                MANIFEST: (manifest.stat().st_size, digest(manifest))}
    if staged:
        expected["state"] = None
    for sub in lib["directories"]:
        require(isinstance(sub, str))
        name = "library/" + sub
        require(name not in expected and sub.split("/")[0] in DIRS)
        expected[name] = None
    if art["files"]:
        expected[prefix + "artwork-cache"] = None
    for base, entries in (("library/", lib["files"]), (prefix + "artwork-cache/", art["files"]),
                          (prefix, [m["db"]])):
        for entry in entries:
            name = base + entry["name"]
            require(name not in expected and type(entry["size"]) is int)
            if base == "library/":
                require(entry["name"].split("/")[0] in DIRS)
            if base.endswith("artwork-cache/"):
                require("/" not in entry["name"])
            expected[name] = (entry["size"], entry["sha256"])
    actual = {str(p.relative_to(root)): None if n is None else (n, digest(p))
              for p, n in inventory(root)}
    require(actual == expected, "inventory_mismatch")
    return m, actual[MANIFEST][1], actual


def encoded(data):
    return json.dumps(data, sort_keys=True).encode()


def publish(folder, name, data):
    """Link a fully flushed private file without replacing existing evidence."""
    final = folder / name
    if os.path.lexists(final):
        info = regular(final)
        require(info.st_mode & 0o077 == 0 and info.st_size < 4096
                and final.read_bytes() == encoded(data), "conflicting_record")
        return
    with tempfile.NamedTemporaryFile(dir=folder, delete=False) as f:
        temp = Path(f.name)
        try:
            f.write(encoded(data))
            f.flush()
            os.fsync(f.fileno())
            os.link(temp, final)
        finally:
            temp.unlink()
    fd = os.open(folder, os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


@dataclass(frozen=True)
class Config:
    binary: Path
    state: Path
    library: Path
    dest: Path
    state_id: str
    library_id: str
    dest_id: str


class PairedBackup:
    def __init__(self, cfg, disks=disk_set, run=subprocess.run, usage=shutil.disk_usage):
        self.cfg, self.disks, self.run, self.usage = cfg, disks, run, usage

    def roots(self):
        c = self.cfg
        require(identity(c.state) == c.state_id and private(c.dest) == c.dest_id,
                "unexpected_volume")
        lib_id = identity(c.library)
        marker = c.library / ".media-core-root"
        require(regular(marker).st_size == 65, "unexpected_library")
        raw = marker.read_bytes()
        require(re.fullmatch(b"[0-9a-f]{64}\n", raw)
                and lib_id + ":" + raw[:64].decode() == c.library_id, "unexpected_library")
        paths = (c.state, c.library, c.dest)
        require(all(a != b and a not in b.parents and b not in a.parents
                    for i, a in enumerate(paths) for b in paths[i+1:]), "overlap")
        source, target = self.disks(c.library), self.disks(c.dest)
        require(source and target and source.isdisjoint(target), "shared_disk")
        require(c.binary.is_absolute() and c.binary.is_file() and os.access(c.binary, os.X_OK),
                "missing_binary")

    def space(self, size):
        require(self.usage(self.cfg.dest).free >= size + (64 << 20), "insufficient_space")

    def preflight(self):
        self.roots()
        c = self.cfg
        regular(c.state / DB)
        for name in DIRS:
            identity(c.library / name)
        self.space(2 * (footprint(c.library) + footprint(c.state)))
        return {"status": "ready"}

    @contextmanager
    def lock(self):
        self.roots()
        fd = os.open(self.cfg.dest, os.O_DIRECTORY | os.O_NOFOLLOW)
        try:
            fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            require(os.path.samestat(os.fstat(fd), self.cfg.dest.stat()), "volume_changed")
            yield
        finally:
            os.close(fd)

    def cli(self, *args):
        c = self.cfg
        self.roots()
        env = {"MEDIA_CORE_LIBRARY_EXPECTED_ROOT": str(c.library),
               "MEDIA_CORE_LIBRARY_IDENTITY": c.library_id}
        result = self.run([str(c.binary), *map(str, args)], capture_output=True,
                          env=env, timeout=3600, check=False, shell=False)
        require(result.returncode == 0, "busy" if result.returncode == 4 else "cli_failed")
        envelope = json.loads(result.stdout)
        require(envelope["ok"] is True, "cli_failed")
        return envelope["data"]

    def capture(self):
        with self.lock():
            self.preflight()
            c = self.cfg
            stamp = dt.datetime.now(dt.timezone.utc).strftime("%Y%m%dT%H%M%S%fZ")
            folder = c.dest / ("mc-pair-" + stamp + "-" + secrets.token_hex(8))
            folder.mkdir(mode=0o700)
            ident = private(folder)
            archive = folder / "snapshot"
            data = self.cli("backup", "create", "--with-library", "--state-dir", c.state,
                            "--library-root", c.library, "--dest", folder, "--name", "snapshot")
            self.roots()
            require(private(folder) == ident and data["archive"] == str(archive)
                    and data["format"] == FORMAT, "wrong_capture")
            private(archive)
            regular(archive / MANIFEST)
            m = json.loads((archive / MANIFEST).read_bytes())
            require(m["format"] == FORMAT and m["db"] == data["db"] and m["schema"] == data["schema"])
            publish(folder, CAPTURE, self.record(folder, digest(archive / MANIFEST)))
            return {"status": "captured", "name": folder.name}

    def record(self, folder, sha):
        sources = encoded([self.cfg.state_id, self.cfg.library_id])
        return {"producer": "media-core-pair-1", "name": folder.name,
                "sources": hashlib.sha256(sources).hexdigest(),
                "dest": self.cfg.dest_id, "set": private(folder),
                "archive": private(folder / "snapshot"), "sha256": sha}

    def inspect(self, name, verified):
        require(NAME.fullmatch(name), "invalid_name")
        folder = self.cfg.dest / name
        private(folder)
        require(folder.stat().st_dev == self.cfg.dest.stat().st_dev
                and not os.path.ismount(folder), "unexpected_volume")
        files = {p.name for p in folder.iterdir()}
        allowed = {CAPTURE, "snapshot", ".media-core-archive.lock"}
        if verified or RECEIPT in files:
            allowed.add(RECEIPT)
        require(files == allowed, "unexpected_entries")
        require(regular(folder / ".media-core-archive.lock").st_size == 0)
        archive = folder / "snapshot"
        private(archive)
        require(archive.stat().st_dev == folder.stat().st_dev
                and not os.path.ismount(archive), "unexpected_volume")
        m, sha, tree = check_tree(archive)
        record = self.record(folder, sha)
        for label in (CAPTURE, RECEIPT):
            if label in files:
                info = regular(folder / label)
                expected = record if label == CAPTURE else dict(record, phase=RECEIPT)
                require(info.st_size < 4096 and info.st_mode & 0o077 == 0
                        and (folder / label).read_bytes() == encoded(expected), "conflicting_record")
        return m, record, tree

    def verify(self, name, keep=3, apply=False):
        """Restore once per invocation, even for a repeat or retention request."""
        require(keep >= 1, "invalid_retention")
        with self.lock():
            c = self.cfg
            manifest, record, tree = self.inspect(name, False)
            folder = c.dest / name
            archive = folder / "snapshot"
            self.space(footprint(archive))
            self.roots()
            with tempfile.TemporaryDirectory(prefix=".trial-", dir=c.dest) as tmp:
                stage = Path(tmp) / "pair"
                data = self.cli("restore", archive, "--stage-pair", stage)
                self.roots()
                require(data["status"] == "staged" and data["dispatch_started"] is False
                        and data["state_dir"] == str(stage / "state")
                        and data["library_root"] == str(stage / "library")
                        and data["db"] == manifest["db"] and data["schema"] == manifest["schema"],
                        "invalid_stage")
                private(stage)
                require(check_tree(stage, staged=True)[1] == record["sha256"], "changed_stage")
            self.roots()
            require(self.inspect(name, False) == (manifest, record, tree), "changed_archive")
            publish(folder, RECEIPT, dict(record, phase=RECEIPT))
            candidates = self.retention_plan(name, keep)
            if apply:
                for old, old_record in candidates:
                    self.roots()
                    require(self.inspect(name, True)[1] == record, "changed_archive")
                    self.remove_verified(old, old_record)
            return {"status": "verified", "name": name, "eligible": len(candidates),
                    "removed": len(candidates) if apply else 0}

    def retention_plan(self, current, keep):
        # Only older verified pairs can expire. Re-verifying an old set
        # can never make a more recent pair eligible.
        older = []
        for folder in self.cfg.dest.iterdir():
            if not NAME.fullmatch(folder.name) or folder.name >= current:
                continue
            try:
                _, receipt, _ = self.inspect(folder.name, True)
            except (Rejected, OSError, ValueError, KeyError, TypeError):
                continue  # retain incomplete, conflicting or damaged sets
            older.append((folder.name, receipt))
        return sorted(older, reverse=True)[keep-1:]

    def remove_verified(self, name, expected):
        # Require the exact verified inventory again. Remove those entries
        # individually. A newly arrived extra file must survive.
        _, record, tree = self.inspect(name, True)
        require(record == expected, "changed_archive")
        folder = self.cfg.dest / name
        archive = folder / "snapshot"
        (folder / RECEIPT).unlink()
        for relative in sorted(tree, key=lambda p: p.count("/"), reverse=True):
            item = archive / relative
            if tree[relative] is None:
                item.rmdir()
            else:
                item.unlink()
        archive.rmdir()
        (folder / CAPTURE).unlink()
        (folder / ".media-core-archive.lock").unlink()
        folder.rmdir()


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    for key in ("binary", "state", "library", "dest"):
        parser.add_argument("--" + key, type=Path, required=True)
    for key in ("state-id", "library-id", "dest-id"):
        parser.add_argument("--" + key, required=True)
    actions = parser.add_subparsers(dest="action", required=True)
    actions.add_parser("preflight")
    actions.add_parser("capture")
    verify = actions.add_parser("verify")
    verify.add_argument("name")
    verify.add_argument("--keep", type=int, default=3)
    verify.add_argument("--apply-retention", action="store_true")
    args = parser.parse_args(argv)
    backup = PairedBackup(Config(args.binary, args.state, args.library, args.dest,
                                 args.state_id, args.library_id, args.dest_id))
    try:
        if args.action == "verify":
            report = backup.verify(args.name, args.keep, args.apply_retention)
        elif args.action == "capture":
            report = backup.capture()
        else:
            report = backup.preflight()
    except Rejected as error:
        report = {"status": "failed", "reason": str(error)}
    except (OSError, ValueError, KeyError, TypeError, subprocess.SubprocessError):
        report = {"status": "failed", "reason": "storage_or_command_error"}
    print(json.dumps(report))
    return int(report["status"] == "failed")


if __name__ == "__main__":
    raise SystemExit(main())
