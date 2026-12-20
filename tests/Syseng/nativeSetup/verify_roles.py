"""Check the two readiness builds without granting either role access."""
import hashlib
import os
from pathlib import Path
import subprocess
import tempfile

if not __debug__ or os.getuid()!=501:
    raise SystemExit('use the approved foreground login')
os.umask(0o077)
build=Path(__file__).with_name("build_roles.py")
with tempfile.TemporaryDirectory(dir="/private/tmp") as tmp:
    dest=Path(tmp)
    if not build.is_file():
        raise SystemExit("Missing paired hardened GUI readiness build")
    def compile_roles():
        return subprocess.run(["python3","-IB",build,dest],capture_output=True,text=True)
    a=compile_roles()
    assert a.returncode==0,(a.stdout,a.stderr)
    assert sorted(p.name for p in dest.iterdir())==["dispatch","host"]
    identities=set()
    for name in ("dispatch","host"):
        app=dest/name
        identities.add(hashlib.sha256(app.read_bytes()).digest())
        subprocess.run(["/usr/bin/codesign","--verify","--strict","-R",'=identifier "local.syseng.'+name+'-407"',app],check=True)
        detail=subprocess.check_output(["/usr/bin/codesign","-dvvv",app],stderr=subprocess.STDOUT,text=True)
        assert "runtime" in detail
        for args in ([],["--role",name],["--authority","forged"]):
            result=subprocess.run([app,*args],timeout=5,capture_output=True)
            assert result.returncode==77 and not result.stdout, (result.returncode,result.stderr)
    assert len(identities)==2
    assert compile_roles().returncode!=0
    assert {hashlib.sha256(p.read_bytes()).digest() for p in dest.iterdir()}==identities
    print("PASS distinct hardened identities, direct/caller denial and no overwrite")
