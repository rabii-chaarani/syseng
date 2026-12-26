import hashlib
import json
import os
from contextlib import closing
from pathlib import Path
import select
import shutil
import subprocess
import sys

input_root = Path(sys.argv[1]).resolve()
output_root = Path(sys.argv[2]).resolve()
test_binary = str(Path(sys.argv[3]).resolve())
test_filter = sys.argv[4]
output_root.mkdir(parents=True, exist_ok=True)

policy_input = output_root / "writable-calibration-input"
shutil.copytree(input_root, policy_input)
for path in [policy_input, *policy_input.rglob("*")]:
    path.chmod(0o700 if path.is_dir() else 0o600)
calibration_file = policy_input / "write-calibration"
calibration_file.write_text("write allowed")
calibration_file.unlink()
worker_scratch = output_root / "worker-scratch"
worker_scratch.mkdir(mode=0o700)
moved_input = worker_scratch / "renamed-input"
os.rename(policy_input, moved_input)
os.rename(moved_input, policy_input)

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


def tree_hashes(root):
    return {
        path.relative_to(root).as_posix(): hashlib.sha256(path.read_bytes()).hexdigest()
        for path in root.rglob("*")
        if path.is_file() and not path.is_symlink()
    }


calibration = output_root / "watch-calibration"
calibration.mkdir()
with closing(select.kqueue()) as queue:
    calibration_fds = watch(queue, [calibration])
    canary = calibration / "created-and-removed"
    canary.write_text("temporary probe")
    canary.unlink()
    calibration_events = watcher_events(queue, 2)
    assert calibration_events, "kqueue did not observe the calibrated transient write"
    for fd in calibration_fds:
        os.close(fd)

before = {"materialized": tree_hashes(input_root), "writable_copy": tree_hashes(policy_input)}
input_paths = [input_root, *sorted(input_root.rglob("*")), policy_input, *sorted(policy_input.rglob("*"))]
with closing(select.kqueue()) as queue:
    input_fds = watch(queue, input_paths)
    output_fds = watch(queue, [worker_scratch])
    child_env = os.environ.copy()
    child_env.update(
        {
            "TMPDIR": str(output_root),
            "SYSENG_UC05_WORKER_PARENT": "1",
            "SYSENG_UC05_POLICY_INPUT": str(policy_input),
            "SYSENG_UC05_OUTPUT": str(output_root),
        }
    )
    child = subprocess.run(
        [test_binary, "-test.run=" + test_filter, "-test.v"],
        cwd=output_root,
        env=child_env,
        text=True,
        capture_output=True,
        timeout=60,
    )
    assert child.returncode == 0, (child.returncode, child.stdout, child.stderr)
    assert "UC05_OBSERVED_ADAPTER_LOAD" in child.stdout, "real adapter load was outside the watch"
    output_marker = worker_scratch / "provider-output-writable"
    observation = output_marker.read_text()
    assert observation == "scratch=write; input=permission-denied; root-rename=permission-denied", observation
    assert not moved_input.exists(), "worker moved its disposable input root"
    events = watcher_events(queue, len(input_fds) + len(output_fds))
    input_events = [event for event in events if event.ident in input_fds]
    output_events = [event for event in events if event.ident in output_fds]
    assert not input_events, [(input_fds[event.ident], event.fflags) for event in input_events]
    assert output_events, "kqueue did not observe the permitted worker scratch write"
    for fd in [*input_fds, *output_fds]:
        os.close(fd)

after = {"materialized": tree_hashes(input_root), "writable_copy": tree_hashes(policy_input)}
assert before == after, (before, after)
print(
    json.dumps(
        {
            "worker_scratch_write": True,
            "input_write_denied_with_permission_error": True,
            "input_root_rename_denied_with_permission_error": True,
            "calibrated_write_and_rename": True,
            "calibrated_transient_write_detected": True,
            "input_mutation_events": len(input_events),
            "output_scratch_events": len(output_events),
            "input_hashes_unchanged": True,
        },
        sort_keys=True,
    )
)
