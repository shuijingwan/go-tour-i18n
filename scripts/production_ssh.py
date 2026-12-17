"""Bounded connection attempts for Production SSH probes and control masters."""

import os
import pathlib
import re
import subprocess
import sys
import tempfile
import time


CONNECTION_OPTIONS = ["-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "-o", "ConnectionAttempts=1"]
BACKOFF = (2, 5)
CONNECT_ERROR = re.compile(
    r"Connection to \S+ port \d+ timed out|Connection timed out during banner exchange|"
    r"ssh: connect to host \S+ port \d+: "
    r"(?:Connection timed out|Connection refused|Connection reset by peer|Network is unreachable|No route to host)"
)


def error_lines(stderr):
    if isinstance(stderr, bytes):
        stderr = stderr.decode(errors="replace")
    return (stderr or "").strip().splitlines()


def retry_connection(host, attempt, *, can_retry=lambda: True, retry_silent_timeout=False):
    """Retry only caller-owned setup or explicitly read-only SSH operations."""
    total = len(BACKOFF) + 1
    for number in range(1, total + 1):
        timed_out = None
        try:
            result = attempt({**os.environ, "LC_ALL": "C"})
        except subprocess.TimeoutExpired as exc:
            timed_out = exc
            lines = error_lines(exc.stderr)
            transient = (lines or retry_silent_timeout) and all(CONNECT_ERROR.fullmatch(line) for line in lines)
            detail = f"local timeout after {exc.timeout}s"
        else:
            if result.returncode == 0:
                if number > 1:
                    print(f"[production-ssh] host={host} attempt={number}/{total} result=PASS", file=sys.stderr)
                return result
            lines = error_lines(result.stderr)
            transient = result.returncode == 255 and lines and all(CONNECT_ERROR.fullmatch(line) for line in lines)
            detail = lines[-1] if transient else f"non-retryable exit {result.returncode}"
        print(f"[production-ssh] host={host} attempt={number}/{total} result=FAILED reason={detail}", file=sys.stderr)
        if not (transient and number < total and can_retry()):
            if timed_out is not None:
                raise timed_out
            return result
        time.sleep(BACKOFF[number - 1])


def open_master(host, control, options=(), forwarding=()):
    """Establish a master without running a remote command."""
    control = pathlib.Path(control)
    command = ["ssh", *CONNECTION_OPTIONS, "-o", "ControlMaster=yes", "-o", "ExitOnForwardFailure=yes",
               "-o", f"ControlPath={control}", *options, "-f", "-N", *forwarding, host]

    def attempt(env):
        # A background master may inherit stderr. A file does not wait for EOF.
        with tempfile.TemporaryFile() as errors:
            try:
                result = subprocess.run(command, stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL,
                                        stderr=errors, env=env, timeout=30, check=False)
            except subprocess.TimeoutExpired as exc:
                errors.seek(0)
                exc.stderr = errors.read() or exc.stderr
                raise
            errors.seek(0)
            return subprocess.CompletedProcess(command, result.returncode,
                                               stderr=result.stderr or errors.read().decode(errors="replace"))

    def can_retry():
        # Also check for OpenSSH's temporary socket with a random suffix.
        return not any(entry == control or entry.name.startswith(control.name + ".")
                       for entry in control.parent.iterdir())

    # subprocess.run reaps its child, but ssh -f may have forked. Require
    # explicit pre-connection evidence and no control files before retrying.
    return retry_connection(host, attempt, can_retry=can_retry)


def probe(host):
    """Check authenticated reachability without forwarding or changing remote state."""
    result = retry_connection(host, lambda env: subprocess.run(
        ["ssh", *CONNECTION_OPTIONS, "-o", "ControlPath=none", "-o", "ClearAllForwardings=yes", "-T", host, "true"],
        stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE,
        env=env, text=True, timeout=15, check=False), retry_silent_timeout=True)
    if result.returncode and result.stderr:
        sys.stderr.write(result.stderr)
    result.check_returncode()


if __name__ == "__main__":
    # Internal shell adapter for existing private masters, optionally with a SOCKS port.
    host, control, *port = sys.argv[1:]
    options = ["-o", "ControlPersist=60", "-o", "ServerAliveInterval=5", "-o", "ServerAliveCountMax=3"]
    forwarding = ["-D", f"127.0.0.1:{int(port[0])}"] if port else []
    result = open_master(host, pathlib.Path(control), options, forwarding)
    if result.stderr:
        print(result.stderr, end="", file=sys.stderr)
    raise SystemExit(result.returncode)
