import hashlib
import json
import os
from contextlib import closing
from pathlib import Path
import select
import subprocess
import sys

input_root = Path(sys.argv[1]).resolve()
output_root = Path(sys.argv[2]).resolve()
test_binary = sys.argv[3]
test_filter = sys.argv[4]
project_id = sys.argv[5]
snapshot_id = sys.argv[6]
output_root.mkdir(parents=True, exist_ok=True)
profile = output_root / "read-only-model.sb"
rules = [
    "(version 1)",
    "(allow default)",
    f"(deny file-write* (subpath {json.dumps(str(input_root))}))",
]
rules.extend(f"(deny file-write* (literal {json.dumps(str(path))}))" for path in [input_root, *input_root.parents])
profile.write_text("\n".join(rules) + "\n")
flags = (
    select.KQ_NOTE_WRITE
    | select.KQ_NOTE_RENAME
    | select.KQ_NOTE_DELETE
    | select.KQ_NOTE_LINK
    | select.KQ_NOTE_EXTEND
    | select.KQ_NOTE_ATTRIB
)


def watch(queue, paths):
    opened = {os.open(path, os.O_RDONLY): str(path) for path in paths}
    registrations = [
        select.kevent(
            fd,
            filter=select.KQ_FILTER_VNODE,
            flags=select.KQ_EV_ADD | select.KQ_EV_CLEAR,
            fflags=flags,
        )
        for fd in opened
    ]
    queue.control(registrations, 0, 0)
    return opened


def watcher_events(queue, count):
    return queue.control(None, max(1, count), 0)


def sandboxed(*args):
    return subprocess.run(
        ["/usr/bin/sandbox-exec", "-f", str(profile), *map(str, args)],
        cwd=output_root,
        env={"PATH": "/opt/homebrew/bin:/usr/bin:/bin", "TMPDIR": str(output_root)},
        text=True,
        capture_output=True,
        timeout=60,
    )


calibration = output_root / "watch-calibration"
calibration.mkdir(exist_ok=True)
with closing(select.kqueue()) as queue:
    calibration_fds = watch(queue, [calibration])
    canary = calibration / "created-and-removed"
    canary.write_text("temporary probe")
    canary.unlink()
    calibration_events = watcher_events(queue, 2)
    assert calibration_events, "kqueue did not observe the calibrated transient write"
    for fd in calibration_fds:
        os.close(fd)

input_paths_for_mode = [input_root, *sorted(input_root.rglob("*"))]
for path in input_paths_for_mode:
    path.chmod(0o700 if path.is_dir() else 0o600)
write_probe = sandboxed("/usr/bin/touch", input_root / "unexpected.sysml")
rename_probe = sandboxed("/bin/mv", input_root, output_root / "renamed-input")
assert write_probe.returncode != 0, (write_probe.returncode, write_probe.stderr)
assert rename_probe.returncode != 0, (rename_probe.returncode, rename_probe.stderr)
assert not (input_root / "unexpected.sysml").exists()
assert not (output_root / "renamed-input").exists()
for path in reversed(input_paths_for_mode):
    path.chmod(0o500 if path.is_dir() else 0o400)


def source_hashes():
    return {
        path.relative_to(input_root).as_posix(): hashlib.sha256(path.read_bytes()).hexdigest()
        for path in input_root.rglob("*")
        if path.is_file() and not path.is_symlink()
    }


before = source_hashes()
input_paths = [input_root, *sorted(input_root.rglob("*"))]
with closing(select.kqueue()) as queue:
    input_fds = watch(queue, input_paths)
    output_fds = watch(queue, [output_root])
    child_env = os.environ.copy()
    child_env.update(
        {
            "TMPDIR": str(output_root),
            "SYSENG_UC05_OUTPUT": str(output_root),
            "SYSENG_UC05_MATERIALIZATION_CHILD": "1",
            "SYSENG_UC05_ROOT": str(input_root),
            "SYSENG_UC05_PROJECT": project_id,
            "SYSENG_UC05_SNAPSHOT": snapshot_id,
        }
    )
    child = subprocess.run(
        [
            "/usr/bin/sandbox-exec",
            "-f",
            str(profile),
            test_binary,
            "-test.run=" + test_filter,
            "-test.v",
        ],
        cwd=output_root,
        env=child_env,
        text=True,
        capture_output=True,
        timeout=60,
    )
    assert child.returncode == 0, (child.returncode, child.stdout, child.stderr)
    output_marker = output_root / "provider-output-writable"
    assert output_marker.is_file(), ("provider could not write its separate output scratch", child.stdout, child.stderr, child_env.get("TMPDIR"))
    events = watcher_events(queue, len(input_fds) + len(output_fds))
    input_events = [event for event in events if event.ident in input_fds]
    output_events = [event for event in events if event.ident in output_fds]
    assert not input_events, [(input_fds[event.ident], event.fflags) for event in input_events]
    output_marker.unlink()
    for fd in [*input_fds, *output_fds]:
        os.close(fd)

after = source_hashes()
assert before == after, (before, after)
print(
    json.dumps(
        {
            "write_denied": write_probe.returncode,
            "root_rename_denied": rename_probe.returncode,
            "calibrated_transient_write_detected": True,
            "model_adapter_exit": child.returncode,
            "input_mutation_events": len(input_events),
            "output_scratch_events": len(output_events),
            "input_hashes_unchanged": True,
        },
        sort_keys=True,
    )
)
