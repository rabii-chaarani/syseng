"""Build two fixed, independently identifiable macOS GUI readiness probes."""
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile


def session():
    text = subprocess.check_output(['/bin/launchctl', 'print', 'gui/501'], text=True)
    asids = re.findall(r'^\s*asid = ([0-9]+)$', text, re.M)
    if (len(asids) != 1 or 'session = Aqua' not in text or
            os.stat('/dev/console').st_uid != 501 or os.getuid() != 501):
        raise SystemExit("No unique active GUI login for UID 501")
    return asids[0]


def main():
    os.umask(0o077)
    dest = Path(sys.argv[1]).resolve(strict=True)
    st = dest.stat()
    if st.st_uid != os.getuid() or st.st_mode & 0o077 or any(dest.iterdir()):
        raise SystemExit("Require an empty, private build directory")
    asid = session()
    with tempfile.TemporaryDirectory(dir=dest) as work:
        source = Path(work) / 'main.go'
        source.write_bytes(Path(__file__).with_name('login_role.go.txt').read_bytes())
        for role in ('host', 'dispatch'):
            app = source.parent / role
            link = f'-X main.role={role} -X main.auditSession={asid}'
            subprocess.run(['go', 'build', '-trimpath', '-buildvcs=false', '-ldflags', link,
                            '-o', app, source], check=True, env=dict(os.environ, CGO_ENABLED='1'))
            subprocess.run(['/usr/bin/codesign', '--force', '--sign', '-', '--options', 'runtime',
                            '--timestamp=none', '-i', f'local.syseng.{role}-407', app], check=True)
            os.link(app, dest / role)
    print('Bound to foreground audit session', asid)


if __name__ == '__main__':
    main()
