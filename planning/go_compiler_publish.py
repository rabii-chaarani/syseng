"""Compare and publish only compiler-owned files, with recoverable replacement."""

from contextlib import contextmanager
import base64
from hashlib import sha256
import json
import os
from pathlib import PurePosixPath
import stat
from tempfile import NamedTemporaryFile


MANIFEST = ".opensysml-go.json"
JOURNAL = ".opensysml-go.journal"
LOCK = ".opensysml-go.lock"


def digest(content):
    return sha256(content).hexdigest()


def checked_path(root, name):
    path = PurePosixPath(name)
    if (path.is_absolute() or ".." in path.parts or "\\" in name or ":" in name
            or not path.parts or path.as_posix() != name):
        raise ValueError(f"Invalid generated path {name!r}")
    if name not in {MANIFEST, JOURNAL, LOCK}:
        if path.parts[0] not in {"src", "tests"} or path.suffix != ".go":
            raise ValueError(f"Generated path is outside the Go tree: {name}")
    target = root
    for part in path.parts:
        target /= part
        try:
            attributes = target.lstat()
        except FileNotFoundError:
            continue
        if stat.S_ISLNK(attributes.st_mode) or getattr(attributes, "st_file_attributes", 0) & 1024:
            raise ValueError(f"Generated path crosses a link or reparse point: {target}")
    return target


def read(root, name):
    try:
        return checked_path(root, name).read_bytes()
    except FileNotFoundError:
        return None


def old_files(root, legacy=None):
    manifest = read(root, MANIFEST)
    return json.loads(manifest)["files"] if manifest is not None else (legacy or {})


def drift(root, proposed, legacy=None):
    changes = {name for name, content in proposed.items() if read(root, name) != content}
    changes.update(name for name in old_files(root, legacy).keys() - proposed.keys() if read(root, name) is not None)
    return sorted(changes)


def write(root, name, content):
    target = checked_path(root, name)
    if content is None:
        target.unlink(missing_ok=True)
        return
    target.parent.mkdir(parents=True, exist_ok=True)
    mode = target.stat().st_mode & 0o777 if target.exists() else 0o644
    staged = None
    try:
        with NamedTemporaryFile(dir=target.parent, prefix=".go-generation-", delete=False) as handle:
            staged = target.with_name(os.path.basename(handle.name))
            handle.write(content)
            handle.flush()
            os.fsync(handle.fileno())
        staged.chmod(mode)
        os.replace(staged, target)
    finally:
        if staged is not None:
            staged.unlink(missing_ok=True)


@contextmanager
def publication_lock(root):
    with checked_path(root, LOCK).open("a+b") as handle:
        if os.name == "nt":
            import msvcrt
            if handle.tell() == 0:
                handle.write(b"0")
                handle.flush()
            handle.seek(0)
            msvcrt.locking(handle.fileno(), msvcrt.LK_NBLCK, 1)
        else:
            import fcntl
            fcntl.flock(handle, fcntl.LOCK_EX | fcntl.LOCK_NB)
        yield


def encoded(content):
    return base64.b64encode(content).decode("ascii") if content is not None else None


def decoded(content):
    return base64.b64decode(content, validate=True) if content is not None else None


def recover(root):
    journal = read(root, JOURNAL)
    if journal is None:
        return
    entries = [(name, decoded(before), decoded(after)) for name, before, after in json.loads(journal)]
    current = {name: read(root, name) for name, _, _ in entries}
    for name, before, after in entries:
        if current[name] not in {before, after}:
            raise ValueError(f"Publication recovery found a separately edited file: {name}")
    if any(current[name] != after for name, _, after in entries):
        for name, before, _ in entries:
            if current[name] != before:
                write(root, name, before)
    write(root, JOURNAL, None)


def publish(root, proposed, legacy=None):
    if MANIFEST not in proposed:
        raise ValueError("The candidate needs a generation manifest")
    with publication_lock(root):
        recover(root)
        owned = old_files(root, legacy)
        changes = []
        for name in sorted(proposed.keys() | owned.keys(), key=lambda value: (value == MANIFEST, value)):
            before, after = read(root, name), proposed.get(name)
            if before == after:
                continue
            if name != MANIFEST and before is not None and digest(before) != owned.get(name):
                raise ValueError(f"Refusing to replace an unmanaged or modified file: {name}")
            changes.append((name, before, after))
        if not changes:
            return ()
        journal = json.dumps([(name, encoded(before), encoded(after)) for name, before, after in changes])
        write(root, JOURNAL, journal.encode("utf-8"))
        try:
            for name, before, after in changes:
                if read(root, name) != before:
                    raise ValueError(f"File changed during publication: {name}")
                write(root, name, after)
        except BaseException:
            recover(root)
            raise
        write(root, JOURNAL, None)
        return tuple(name for name, _, _ in changes)
