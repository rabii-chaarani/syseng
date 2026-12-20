"""The installed-only entry refuses caller selection, local copies and ordinary users."""
from pathlib import Path
import os
import plistlib
import subprocess
import tempfile

if not __debug__ or os.getuid()==0:
    raise SystemExit("Use an ordinary login without optimization")
root=Path('/private/var/db/syseng-native-test-407/deployment')
with tempfile.TemporaryDirectory(dir='/private/tmp') as tmp:
    exe=Path(tmp)/'syseng'
    subprocess.run(['go','build','-mod=readonly','-o',exe,'./src/Syseng/cmd/syseng'],check=True)
    for args in [[],['-config','user.json'],['-endpoint','local.rogue'],['-exe','/usr/bin/true']]:
        p=subprocess.run([exe,'managed-broker',*args],capture_output=True,text=True,
            env={'PATH':'/usr/bin:/bin','SYSENG_ENABLE_NATIVE_DESIGN':'1',
                 'SYSENG_TEST_ENDPOINT':'rogue','SYSENG_MANAGED':'1'},timeout=10)
        assert p.returncode==1 and not p.stdout,(args,p)
        wanted='managed broker rejects arguments' if args else 'managed broker requires the installed service identity'
        assert p.stderr.strip()==wanted,(args,p.stderr)
    print('PASS ordinary UID and caller-controlled setup denied')
job=plistlib.loads(Path('src/Syseng/nativeSetup/service.plist').read_bytes())
assert job=={'Label':'local.syseng.native-test-407',
             'ProgramArguments':[str(root/'bin/syseng'),'managed-broker'],
             'UserName':'_syseng_test','GroupName':'_syseng_test',
             'RunAtLoad':False,'KeepAlive':False,'Umask':63,
             'WorkingDirectory':'/private/var/empty'}
print('PASS fixed, inactive system job with no demand or boot triggers')
