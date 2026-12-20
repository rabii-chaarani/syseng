"""Run only disposable Darwin ACL checks. Live probes require installer review."""
import json
from pathlib import Path
import subprocess
import tempfile
from verify_provision import HERE, ROOT

with tempfile.TemporaryDirectory(dir='/private/tmp') as directory:
    spec = Path(directory)/"overlay.json"
    package = ROOT/"src/Syseng/broker/projectRecords"
    mapping = {str(package/(name+"_test.go")):str(HERE/(name+".go.txt"))
               for name in ("installed_paths","acl_test")}
    spec.write_text(json.dumps({"Replace": mapping}))
    subprocess.run(["go","test","-race","-count=1","-mod=readonly","-overlay",spec,"-v",
                    "-run","^Test(InstalledPaths|ControllerSearchGrant)","./src/Syseng/broker/projectRecords"],
                   cwd=ROOT,check=True)
