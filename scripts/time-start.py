#!/usr/bin/env python3
"""Time ccl commands in a pseudo terminal that never answers a terminal query.

Usage: scripts/time-start.py {ccl binary} [limit in seconds]

Each command runs three times. The script prints each time and exits 1 if any
run takes longer than the limit. The default limit is 0.5 seconds.
"""
import os
import pty
import select
import sys
import time

COMMANDS = (["--help"], ["project", "list"])
RUNS = 3


def run(binary, args):
    start = time.time()
    pid, fd = pty.fork()
    if pid == 0:
        os.execv(binary, [binary] + args)
    while True:
        ready, _, _ = select.select([fd], [], [], 15)
        if not ready:
            break
        try:
            data = os.read(fd, 4096)
        except OSError:
            break
        if not data:
            break
    os.waitpid(pid, 0)
    return time.time() - start


def main():
    if len(sys.argv) < 2:
        print(__doc__)
        return 2
    binary = os.path.abspath(sys.argv[1])
    limit = float(sys.argv[2]) if len(sys.argv) > 2 else 0.5
    slowest = 0.0
    for args in COMMANDS:
        for _ in range(RUNS):
            took = run(binary, args)
            slowest = max(slowest, took)
            print("%-14s %.3f s" % (" ".join(args), took))
    print("slowest %.3f s, limit %.3f s" % (slowest, limit))
    return 0 if slowest < limit else 1


if __name__ == "__main__":
    sys.exit(main())
