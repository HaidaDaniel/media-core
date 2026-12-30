"""All controllers here are local doubles. Never call a service manager."""
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

import paired_window as w

NAME = "mc-pair-20261230T120000000000Z-" + "a" * 16


class Fake:
    def __init__(self, root, active):
        self.root = root
        self.original = set(active)
        self.running = set(active)
        self.calls = []
        self.fail = self.after = None
        self.clock = 1
        self.healthy_now = True

    def active(self, unit, timeout=25):
        assert unit in w.CONTROLLED + w.JOBS
        return unit in self.running

    def change(self, action, unit, timeout=25):
        assert unit in w.CONTROLLED
        self.calls.append((action, unit))
        assert unit in json.loads((self.root / "resume.json").read_bytes())
        if self.fail == (action, unit):
            raise OSError("synthetic")
        if action == "stop":
            self.running.remove(unit)
        else:
            self.running.add(unit)
        if self.after:
            self.after(action, unit)

    def healthy(self, unit):
        self.calls.append(("healthy", unit))
        w.require(unit in self.running and self.healthy_now, "health_" + unit)

    def backup(self, action, timeout, check, name=None):
        self.calls.append((action, name))
        check()
        if action == "preflight":
            return dict(status="ready")
        if action == "capture":
            assert not self.running and 0 < timeout <= 120
            return dict(status="captured", name=NAME)
        assert action == "verify" and name == NAME and self.running == self.original
        assert not json.loads((self.root / "resume.json").read_bytes())
        return dict(status="verified", name=name)


class PairedWindowTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name).resolve()
        self.reset()

    def reset(self, active=w.CONTROLLED):
        self.c = Fake(self.root, active)
        self.window = w.Window(self.root, self.c, self.c.backup, True,
                               clock=lambda: self.c.clock, wall=lambda: self.c.clock + 100)

    def test_disabled_dry_run_and_retained_inactive(self):
        self.reset((w.TIMERS[0], w.WRITERS[0]))
        self.window.enabled = False
        self.assertEqual(self.window.execute("run")["reason"], "disabled")
        self.assertEqual(self.window.execute("preflight")["status"], "ready")
        self.assertNotIn("stop", dict(self.c.calls))
        self.window.enabled = True
        self.assertEqual(self.window.execute("run")["name"], NAME)
        changes = [(a, n) for a,n in self.c.calls if a in ("stop", "start")]
        self.assertEqual(changes, [("stop",w.TIMERS[0]), ("stop",w.WRITERS[0]),
                                   ("start",w.WRITERS[0]), ("start",w.TIMERS[0])])
        self.assertEqual(self.c.calls[-1], ("verify",NAME))
        self.c.clock += 63
        self.assertEqual(self.window.execute("status")["age_seconds"], 63)
        self.reset([])
        self.assertEqual(self.window.execute("run")["status"], "verified")
        self.assertNotIn("start", dict(self.c.calls))

    def test_preflight_guards_never_stop(self):
        for reason in ("insufficient_space", "unexpected_volume", "shared_disk"):
            self.reset()
            def reject(*args):
                raise w.Refused(reason)
            self.window.backup = reject
            self.assertEqual(self.window.execute("run")["reason"],reason)
            self.assertFalse(self.c.calls)
        for job in w.JOBS:
            self.reset()
            self.c.running.add(job)
            self.assertEqual(self.window.execute("run")["reason"], "busy_" + job)
            self.assertFalse(self.c.calls)
        self.reset()
        self.c.healthy_now = False
        self.assertEqual(self.window.execute("run")["status"],"failed")
        self.assertNotIn("stop", dict(self.c.calls))

    def test_overlapping_tick_or_manual_transfer(self):
        with w.exclusive(self.root):
            with self.assertRaisesRegex(w.Refused,"busy_window_or_transfer"):
                self.window.execute("run")
        self.assertFalse(self.c.calls)

    def test_late_writer_and_job_refused(self):
        self.reset(w.TIMERS + w.WRITERS[:1])
        self.c.after = lambda op,n: self.c.running.add(w.WRITERS[1]) if op=="stop" else None
        self.assertEqual(self.window.execute("run")["reason"], "unit_changed")
        self.assertNotIn(("stop",w.WRITERS[1]), self.c.calls)
        self.assertNotIn("capture",dict(self.c.calls))
        self.reset()
        self.c.after = lambda op,n: self.c.running.add(w.JOBS[0]) if op=="stop" else None
        self.assertEqual(self.window.execute("run")["reason"],"busy_"+w.JOBS[0])
        self.assertNotIn(("stop",w.WRITERS[0]),self.c.calls)
        self.assertTrue(self.c.original.issubset(self.c.running))

    def test_every_transition_recovers_or_leaves_retryable_record(self):
        for action in ("stop","start"):
            for unit in w.CONTROLLED:
                with self.subTest(action=action,unit=unit):
                    self.reset()
                    self.c.fail = (action,unit)
                    report = self.window.execute("run")
                    self.assertEqual(report["status"],"failed")
                    self.assertNotIn("verify",dict(self.c.calls))
                    if action == "start":
                        self.assertTrue(report["recovery_needed"])
                        self.assertEqual(self.c.running,self.c.original-{unit})
                        self.c.fail=None
                        self.assertEqual(self.window.execute("recover")["status"],"recovered")
                    self.assertEqual(self.c.running,self.c.original)

    def test_capture_verify_timeout_and_signal(self):
        self.assertEqual(self.window.execute("run")["last_success"],101)
        for phase in ("capture","verify","timeout","signal","busy"):
            self.reset()
            self.c.clock = 30
            def fault(action,*args):
                if action == phase:
                    raise OSError("private path")
                if action == "capture":
                    if phase=="timeout":
                        self.c.clock+=121
                    if phase=="signal":
                        self.window.interrupt()
                    if phase=="busy":
                        raise w.Refused("busy")
                return self.c.backup(action,*args)
            self.window.backup = fault
            report=self.window.execute("run")
            self.assertEqual(report["status"],"failed")
            self.assertEqual(report["last_success"],101)
            self.assertEqual(report["age_seconds"],150 if phase=="timeout" else 29)
            self.assertNotIn("private path",str(report))
            self.assertEqual(self.c.running,self.c.original)
            if phase!="verify":
                self.assertNotIn("verify", dict(self.c.calls))

    def test_crash_before_capture_and_restart_without_configuration(self):
        class PowerCut(BaseException):
            pass
        def cut(op,name):
            if name == w.WRITERS[0]:
                raise PowerCut()
        self.c.after = cut
        with patch.object(self.window,"restore",side_effect=PowerCut), self.assertRaises(PowerCut):
            self.window.execute("run")
        self.assertEqual(self.c.running,{w.WRITERS[1]})
        self.c.after = None
        new = w.Window(self.root,self.c,None)
        self.assertTrue(new.execute("status")["recovery_needed"])
        self.assertEqual(new.execute("recover")["status"],"recovered")
        self.assertEqual(self.c.running,self.c.original)
        self.assertEqual(new.execute("recover")["status"],"idle")
        self.assertNotIn("capture",dict(self.c.calls))

    def test_lost_health_blocks_verification_and_recovers(self):
        self.c.after = lambda op,n: setattr(self.c,"healthy_now",False)
        report=self.window.execute("run")
        self.assertTrue(report["recovery_needed"])
        self.assertTrue(report["reason"].startswith("health_"))
        self.assertEqual(self.c.running,self.c.original)
        self.assertNotIn("verify",dict(self.c.calls))
        self.c.after=None
        self.c.healthy_now=True
        self.assertEqual(self.window.execute("recover")["status"],"recovered")

    def test_controller_denies_foreign_journal_and_invalid_states(self):
        w.persist(self.root,"resume.json",["release-watcher.service"])
        self.assertEqual(self.window.execute("recover")["reason"],"invalid_resume_record")
        self.assertFalse(self.c.calls)
        controller=w.Systemd({})
        with patch.object(controller,"call",return_value="LoadState=loaded\nActiveState=activating\n") as runner:
            with self.assertRaises(w.Refused):
                controller.change("stop","release-watcher.service")
            runner.assert_not_called()
            with self.assertRaises(w.Refused):
                controller.active(w.JOBS[1])
            runner.return_value="LoadState=not-found\nActiveState=inactive\n"
            self.assertFalse(controller.active(w.TIMERS[-1]))

    def test_helper_deadline_and_template(self):
        with self.assertRaisesRegex(w.Refused,"deadline"):
            w.command([sys.executable,"-c","import time;time.sleep(10)"],0.1,lambda:None)
        deploy=Path(__file__).resolve().parents[1]/"deploy"
        service=(deploy/"media-core-paired.service").read_text()
        self.assertIn("ExecStopPost=",service)
        self.assertIn("paired_window.py recover",service)
        self.assertIn("KillMode=control-group",service)
        self.assertIn("PAIR_ENABLED=no",(deploy/"media-core-paired.conf.example").read_text())
        self.assertIn("Unit=media-core-paired.service",(deploy/"media-core-paired.timer").read_text())

    def test_helper_arguments_never_apply_retention(self):
        env={"PAIR_"+k:"x" for k in ("LIBRARY","STATE","DEST","STATE_ID","LIBRARY_ID","DEST_ID")}
        with patch.object(w,"command") as runner:
            w.Helper(env)("verify",2,lambda:None,NAME)
            argv=runner.call_args.args[0]
            self.assertEqual(argv[-2:],["verify",NAME])
            self.assertNotIn("--apply-retention",argv)

    def test_manual_transfer_after_crash_cannot_block_recovery(self):
        self.reset((w.TIMERS[0], w.WRITERS[0]))
        self.c.running.clear()
        w.persist(self.root, "resume.json", list(self.c.original))
        with (self.root / "window.lock").open("ab") as manual:
            w.fcntl.flock(manual, w.fcntl.LOCK_SH)
            self.assertEqual(self.window.execute("recover")["status"], "recovered")
            self.assertEqual(self.c.running, self.c.original)
            self.assertEqual(self.window.execute("run")["reason"], "busy_window_or_transfer")
            self.assertNotIn("stop", dict(self.c.calls))
        self.assertEqual(self.window.execute("recover")["status"], "idle")

    def test_slow_query_does_not_extend_the_stopped_window(self):
        self.window.seconds = 1
        delays = []
        original = self.c.active

        def slow(unit, timeout=25):
            if not self.c.running:
                delays.append(timeout)
                self.c.clock += 20
            return original(unit)

        self.c.active = slow
        result = self.window.execute("run")
        self.assertEqual(result["reason"], "deadline")
        self.assertEqual(delays, [1])
        self.assertEqual(self.c.running, self.c.original)
        self.assertNotIn("capture", dict(self.c.calls))
