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
    (site/'bin').rename(root/'saved-bin')
    (site/'bin').symlink_to(root/'backup')
    invoke('check',False)
    (site/'bin').unlink()
    (root/'saved-bin').rename(site/'bin')
    (site/'run/live').touch()
    invoke('retire',False)
    assert meta.read_bytes()==data
    (site/'run/live').unlink()
    print('PASS changed identity, links, permissions and nonempty teardown refused')
    invoke('retire')
    assert not site.exists() and (root/'bootstrap-ready').is_file()
    invoke('retire',False)
    print('PASS scoped teardown preserves Records and administrator root')

# Check refusals against the complete on-disk inventory. Run this with
# the original layout checks so the expected cleanup is exercised too.
def snapshot(root):
    return [(str(p.relative_to(root)),p.lstat().st_ino,p.lstat().st_mode,
             os.readlink(p) if p.is_symlink() else p.read_bytes() if p.is_file() else None)
            for p in sorted(root.rglob('*'))]


with tempfile.TemporaryDirectory(dir='/private/tmp') as folder:
    root=Path(folder)
    for name in ('backup','journal','controller','records'):
        (root/name).mkdir()
    (root/'controller/lease').touch()
    (root/'bootstrap-ready').write_text('native407\n')
    test=replace(source,'root=/private/var/db/syseng-native-test-407','root='+shlex.quote(folder))
    test=replace(test,'owner=0','owner='+str(os.getuid()))
    def operation(action,ok=True,script=test):
        before=snapshot(root)
        p=subprocess.run(['/bin/sh','-c',script,'fixture',action],capture_output=True,text=True,timeout=15)
        if ok!=(p.returncode==0):
            raise AssertionError((action,p.returncode,p.stdout,p.stderr))
        if not ok:
            assert snapshot(root)==before, 'denial changed the installation'
    operation('prepare')
    site=root/'deployment'
    extra=site/'unknown'
    extra.write_bytes(b'preserve me')
    operation('check',False)
    operation('retire',False)
    extra.unlink()
    for name in ['run','bin']:
        saved=root/'original'
        (site/name).rename(saved)
        (site/name).mkdir()
        operation('check',False)
        operation('retire',False)
        (site/name).rmdir()
        saved.rename(site/name)
        operation('check')
    for action in ('check','retire'):
        operation(action,False,replace(test,'/usr/bin/find deployment','/usr/bin/false deployment'))
    operation('retire')
    print('PASS matching-mode replacements, unexpected content and scan errors denied without mutation')
