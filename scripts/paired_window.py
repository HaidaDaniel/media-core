#!/usr/bin/env python3
"""Opt-in local coordinator for paired_backup.py, with durable recovery."""
import argparse
from contextlib import contextmanager
import fcntl
import http.client
import json
import os
from pathlib import Path
import re
import signal
import stat
import subprocess
import sys
import tempfile
import time


WRITERS = ("media-core.service", "media-core-mcp.service")
TIMERS = ("media-core-backup.timer", "media-core-replica.timer", "media-core-acquire.timer")
JOBS = tuple(t.replace(".timer", ".service") for t in TIMERS)
CONTROLLED = TIMERS + WRITERS
ROOT = Path("/var/lib/media-core-paired")
NAME = re.compile(r"mc-pair-\d{8}T\d{12}Z-[a-f0-9]{16}")


class Refused(Exception):
    """Fixed reason codes only. Never echo child output or environment."""


def require(condition, code):
    if not condition:
        raise Refused(code)


def reason(error):
    if isinstance(error, Refused):
        return str(error)
    if isinstance(error, subprocess.TimeoutExpired):
        return "deadline"
    return "controller_or_storage_failure"


def persist(root, filename, data):
    with tempfile.NamedTemporaryFile(mode="w", dir=root, delete=False) as f:
        json.dump(data, f)
        f.flush()
        os.fsync(f.fileno())
    os.replace(f.name, root / filename)
    fd = os.open(root, os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def read(root, filename, empty):
    path = root / filename
    try:
        info = path.lstat()
    except FileNotFoundError:
        return empty
    require(stat.S_ISREG(info.st_mode) and info.st_nlink == 1 and info.st_size <= 4096,
            "unsafe_record")
    return json.loads(path.read_bytes())


def validate_root(root):
    info = root.lstat()
    require(root.resolve(strict=True) == root and stat.S_ISDIR(info.st_mode)
            and info.st_uid == os.geteuid() and stat.S_IMODE(info.st_mode) == 0o700,
            "private_state_required")


@contextmanager
def exclusive(root, filename="coordinator.lock"):
    validate_root(root)
    fd = os.open(root / filename, os.O_RDWR | os.O_CREAT | os.O_NOFOLLOW, 0o600)
    try:
        require(stat.S_ISREG(os.fstat(fd).st_mode), "unsafe_lock")
        try:
            fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            raise Refused("busy_window_or_transfer") from None
        yield
    finally:
        os.close(fd)


class Window:
    def __init__(self, root, controller, backup, enabled=False, seconds=120,
                 clock=time.monotonic, wall=time.time):
        self.root, self.control, self.backup = root, controller, backup
        self.enabled, self.seconds = enabled, seconds
        self.clock, self.wall = clock, wall
        self.interrupted = False

    def interrupt(self, *_):
        # Poll rather than throwing out of the journal or recovery code.
        self.interrupted = True

    def check(self):
        require(not self.interrupted, "interrupted")

    def status(self):
        record = read(self.root, "status.json", {})
        last = record.get("last_success")
        pending = bool(read(self.root, "resume.json", []))
        return {**record, "age_seconds": None if last is None else int(self.wall()) - last,
                "recovery_needed": pending}

    def report(self, outcome, code, **fields):
        now = int(self.wall())
        last = now if outcome == "verified" else read(self.root, "status.json", {}).get("last_success")
        persist(self.root, "status.json", dict(status=outcome, reason=code, updated=now,
                                               last_success=last, **fields))
        return self.status()

    def remaining(self, deadline):
        self.check()
        if deadline is None:
            return 25
        seconds = deadline - self.clock()
        require(seconds > 0, "deadline")
        return min(25, seconds)

    def active(self, unit, deadline=None):
        return self.control.active(unit, timeout=self.remaining(deadline))

    def idle(self, deadline=None):
        for name in JOBS:
            require(not self.active(name, deadline), "busy_" + name)
        self.check()

    def restore(self, touched):
        # Retry idempotently even if a stop was interrupted before acknowledgement.
        require(isinstance(touched, list) and all(n in CONTROLLED for n in touched)
                and len(set(touched)) == len(touched), "invalid_resume_record")
        if not touched:
            return
        failures = []
        for unit in WRITERS + TIMERS:
            if unit in touched:
                try:
                    self.control.change("start", unit)
                except Exception:
                    failures.append("start_" + unit)
        for unit in touched:
            try:
                require(self.control.active(unit), "not_active")
                if unit in WRITERS:
                    self.control.healthy(unit)
            except Exception:
                failures.append("health_" + unit)
        if failures:
            raise Refused(failures[0])
        persist(self.root, "resume.json", [])

    def capture(self, active):
        touched = []
        deadline = self.clock() + self.seconds
        try:
            for unit in CONTROLLED:
                self.idle(deadline)
                require(self.active(unit, deadline) == (unit in active), "unit_changed")
                if unit not in active:
                    continue
                self.remaining(deadline)
                touched.append(unit)
                persist(self.root, "resume.json", touched)
                self.control.change("stop", unit, timeout=self.remaining(deadline))
                require(not self.active(unit, deadline), "stop_" + unit)
            self.idle(deadline)
            for unit in CONTROLLED:
                require(not self.active(unit, deadline), "unit_reappeared")
            self.remaining(deadline)
            left = deadline - self.clock()
            require(left > 0, "deadline")
            data = self.backup("capture", left, self.check)
            self.check()
            self.remaining(deadline)
            require(data["status"] == "captured" and NAME.fullmatch(data["name"]), "capture_failed")
            return data["name"]
        finally:
            self.restore(touched)

    def execute(self, mode):
        if mode == "status":
            validate_root(self.root)
            return self.status()
        with exclusive(self.root):
            try:
                pending = read(self.root, "resume.json", [])
                if pending != []:
                    require(mode == "recover" or (mode == "run" and self.enabled is True), "recovery_required")
                    self.restore(pending)
                    return self.report("recovered", "previous_window_interrupted")
                if mode == "recover":
                    if self.status().get("status") == "running":
                        return self.report("failed", "interrupted_outside_capture")
                    return {"status": "idle"}
                require(mode in ("preflight", "run"), "invalid_action")
                require(mode == "preflight" or self.enabled is True, "disabled")
                require(1 <= self.seconds <= 600, "invalid_deadline")
                with exclusive(self.root, "window.lock"):
                    return self.cycle(mode)
            except Exception as error:
                return self.report("failed", reason(error))

    def cycle(self, mode):
        self.idle()
        ready = self.backup("preflight", 1800, self.check)
        require(ready["status"] == "ready", "preflight_failed")
        active = [unit for unit in CONTROLLED if self.control.active(unit)]
        for unit in WRITERS:
            if unit in active:
                self.control.healthy(unit)
        self.idle()
        if mode == "preflight":
            return {"status": "ready", "active": active}
        self.report("running", "capture")
        start = self.clock()
        name = self.capture(active)
        duration = self.clock() - start
        self.check()
        self.report("running", "verify", window_seconds=duration)
        result = self.backup("verify", 3900, self.check, name)
        self.check()
        require(result["status"] == "verified" and result["name"] == name, "verification_failed")
        return self.report("verified", "ok", window_seconds=duration, name=name)


class Systemd:
    """The fixed optional timers may be absent. Fail closed on unknown states."""
    def __init__(self, env):
        self.env = env

    @staticmethod
    def call(*args, timeout=25):
        return subprocess.run(["/usr/bin/systemctl", "--no-ask-password", *args],
                              capture_output=True, timeout=timeout, check=True, text=True).stdout

    def active(self, name, timeout=25):
        require(name in CONTROLLED + JOBS, "unexpected_unit")
        response = self.call("show", "--property=LoadState,ActiveState", name, timeout=timeout)
        values = dict(line.split("=", 1) for line in response.splitlines())
        if values == {"LoadState": "not-found", "ActiveState": "inactive"}:
            require(name != WRITERS[0], "web_unit_missing")
            return False
        require(values.get("LoadState") == "loaded" and
                values.get("ActiveState") in ("active", "inactive"), "check_unit_" + name)
        return values["ActiveState"] == "active"

    def change(self, action, name, timeout=25):
        require(name in CONTROLLED and action in ("start", "stop"), "unexpected_control")
        self.call(action, name, timeout=timeout)

    def healthy(self, unit):
        # This tests listener readiness without requiring a session or a secret.
        key, path = {WRITERS[0]: ("WEB_PORT", "/api/v1/works"),
                     WRITERS[1]: ("MCP_PORT", "/mcp")}[unit]
        port = int(self.env[key])
        require(1 <= port <= 65535, "bad_health_port")
        for _ in range(10):
            conn = http.client.HTTPConnection("127.0.0.1", port, timeout=1)
            try:
                conn.request("GET", path)
                if conn.getresponse().status == 401:
                    return
            except (OSError, http.client.HTTPException):
                pass
            finally:
                conn.close()
            time.sleep(0.3)
        raise Refused("health_" + unit)


def command(argv, timeout, check):
    # The helper launches a Go CLI child. A timeout must also release its
    # exclusive lock before we restart a writer. systemd owns the whole
    # cgroup if the coordinator itself is killed.
    deadline = time.monotonic() + timeout
    with subprocess.Popen(argv, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
                          stdin=subprocess.DEVNULL, start_new_session=True) as child:
        try:
            while True:
                check()
                left = deadline - time.monotonic()
                require(left > 0, "deadline")
                try:
                    out, _ = child.communicate(timeout=min(left, 0.25))
                    break
                except subprocess.TimeoutExpired:
                    pass
        except BaseException:
            try:
                os.killpg(child.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            child.wait()
            raise
    report = json.loads(out)
    if child.returncode != 0:
        code = report.get("reason", "")
        raise Refused(code if re.fullmatch("[a-z_]{1,48}", code) else "helper_failed")
    return report


class Helper:
    def __init__(self, env):
        self.env = env

    def __call__(self, action, timeout, check, name=None):
        args = [sys.executable, "-I", str(Path(__file__).with_name("paired_backup.py")),
                "--binary", "/opt/media-core/media-core"]
        for key in ("state", "library", "dest", "state-id", "library-id", "dest-id"):
            args.extend(["--" + key, self.env["PAIR_" + key.upper().replace("-", "_")]])
        if action == "verify":
            require(NAME.fullmatch(name), "unexpected_name")
            args.extend(["verify", name])
        else:
            require(action in ("capture", "preflight"), "unexpected_action")
            args.append(action)
        return command(args, timeout, check)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=["status", "preflight", "run", "recover"])
    args = parser.parse_args()
    env = os.environ
    try:
        seconds = int(env.get("PAIR_SECONDS", "120")) if args.mode in ("run", "preflight") else 120
        window = Window(ROOT, Systemd(env), Helper(env), env.get("PAIR_ENABLED") == "yes", seconds)
        for sig in (signal.SIGINT, signal.SIGTERM):
            signal.signal(sig, window.interrupt)
        result = window.execute(args.mode)
    except Exception as error:
        result = {"status": "failed", "reason": reason(error)}
    print(json.dumps(result))
    return int(result.get("status") == "failed" or result.get("recovery_needed", False)
               or (result.get("status") == "recovered" and args.mode != "recover"))


if __name__ == "__main__":
    raise SystemExit(main())
