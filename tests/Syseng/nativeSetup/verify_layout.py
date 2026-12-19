"""Check the native setup command on an unprivileged disposable target."""
from pathlib import Path
import fcntl
import hashlib
import os
import shlex
import subprocess
import tempfile

tool = Path('src/Syseng/nativeSetup/layout.sh')
if not tool.is_file():
    raise SystemExit('Red: missing native setup layout command')
source = tool.read_text()
if os.getuid()==0 or not __debug__:
    raise SystemExit('Use a non-root test process with assertions')
os.umask(0o077)
with tempfile.TemporaryDirectory(dir='/private/tmp') as folder:
    root=Path(folder)/'store'
    root.mkdir()
    for name in ('backup','controller','journal','records'):
        (root/name).mkdir()
    (root/'bootstrap-ready').write_text('native407\n')
    (root/'controller/lease').touch()
    old = (root/'records/keep')
    old.write_bytes(os.urandom(32))
    pin = hashlib.sha256(old.read_bytes()).hexdigest()
    def replace(text, before, after):
        assert text.count(before)==1
        return text.replace(before,after)
    test = replace(source,'root=/private/var/db/syseng-native-test-407','root='+shlex.quote(str(root)))
    test = replace(test,'owner=0','owner='+str(os.getuid()))
    def invoke(action,success=True,script=test):
        result=subprocess.run(['/bin/sh','-c',script,'native-layout',action],
                              env={'PATH':'/usr/bin:/bin','LC_ALL':'C'},cwd='/',
                              text=True,capture_output=True,timeout=12)
        if (result.returncode==0)!=success:
            raise AssertionError((action,result.returncode,result.stdout,result.stderr))
        assert hashlib.sha256(old.read_bytes()).hexdigest()==pin
    site=root/'deployment'
    invoke('check', False)
    invoke('../../bad',False)
    invoke('prepare',False,replace(test,'minimum_kib=1048576','minimum_kib=999999999999'))
    assert not site.exists()
    with (root/'controller/lease').open('rb') as lease:
        fcntl.flock(lease,fcntl.LOCK_EX|fcntl.LOCK_NB)
        invoke('prepare',False)
    assert not site.exists()
    print('PASS missing layout, path input, insufficient capacity and lease conflict')
    site.symlink_to(root/'backup')
    invoke('prepare',False)
    assert not list((root/'backup').iterdir())
    site.unlink()
    site.mkdir()
    invoke('prepare',False)
    invoke('check',False)
    site.rmdir()
    root.chmod(0o750)
    invoke('prepare',False)
    root.chmod(0o700)
    invoke('prepare')
    invoke('prepare',False)
    invoke('check')
    invoke('check')
    print('PASS fresh prepare, no replacement and two clean reopens')
    meta=site/'release'
    data=meta.read_bytes()
    meta.write_bytes(b'invalid')
    invoke('check',False)
    meta.write_bytes(data)
    link=root/'second'
    os.link(meta,link)
    invoke('check',False)
    link.unlink()
    for file in (site,site/'bin',site/'run',meta):
        mode=file.stat().st_mode & 0o777
        file.chmod(mode|0o040)
        invoke('check',False)
        file.chmod(mode)
    (site/'bin').rmdir()
    (site/'bin').symlink_to(root/'backup')
    invoke('check',False)
    (site/'bin').unlink()
    (site/'bin').mkdir()
    (site/'run/live').touch()
    invoke('retire',False)
    assert meta.read_bytes()==data
    (site/'run/live').unlink()
    print('PASS changed identity, links, permissions and nonempty teardown refused')
    invoke('retire')
    assert not site.exists() and (root/'bootstrap-ready').is_file()
    invoke('retire',False)
    print('PASS scoped teardown preserves Records and administrator root')
