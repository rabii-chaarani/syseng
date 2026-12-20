"""Launch the Go ledger for callers using the original command."""

import os
from pathlib import Path
import sys


def main():
    # Resolve from the launcher so an absolute invocation works in any worktree.
    directory = Path(__file__).resolve().parent
    # Reuse the reviewed local installation in shells without Go on PATH.
    binary = directory / ".bin" / ("ledger.exe" if os.name == "nt" else "ledger")
    command = [os.fspath(binary)] if binary.is_file() else [
        "go", "-C", os.fspath(directory.parents[1]), "run", "./planning/task-ledger"
    ]
    args = [*command, "--db", os.fspath(directory / "syseng-tasks.sqlite3"), *sys.argv[1:]]
    # Replace the process so signals and exit codes reach the original caller.
    try:
        os.execvp(command[0], args)
    except FileNotFoundError:
        sys.exit("Ledger: install the Go ledger as described in planning/task-ledger/README.md")


if __name__ == "__main__":
    main()
