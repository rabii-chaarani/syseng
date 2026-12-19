"""Exercise private role renewal using the managed deployment test harness."""
import json
import os
import subprocess
import tempfile
from pathlib import Path
from verify_provision import HERE, ROOT, overlay

if __name__ == "__main__":
    os.umask(0o077)
    inputs = overlay()
    inputs["Replace"][str(ROOT/"src/Syseng/broker/renewal_test.go")] = str(HERE/"renewal.go.txt")
    inputs["Replace"][str(ROOT/"src/Syseng/broker/internal/firstneeds/renewal_fence_test.go")] = str(HERE/"renewal_fence.go.txt")
    with tempfile.TemporaryDirectory(dir="/private/tmp") as d:
        path = Path(d)/"overlay.json"
        path.write_text(json.dumps(inputs))
        subprocess.run(["go","test","-race","-mod=readonly","-overlay",path,"-v","-count=1",
                        "-timeout=160s","-run","^TestRenewal","./src/Syseng/broker","./src/Syseng/broker/internal/firstneeds"],cwd=ROOT,check=True)
