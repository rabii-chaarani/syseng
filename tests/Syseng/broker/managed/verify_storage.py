"""Run the Darwin managed storage controls using only disposable files."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
from verify_provision import ROOT, HERE, overlay

if __name__ == "__main__":
    os.umask(0o077)
    mapping=overlay()
    path=ROOT/"src/Syseng/broker/projectRecords/native_storage_test.go"
    mapping["Replace"][str(path)]=str(HERE/"storage.go.txt")
    with tempfile.TemporaryDirectory(dir="/private/tmp") as d:
        spec=Path(d)/"overlay.json"
        spec.write_text(json.dumps(mapping))
        subprocess.run(["go","test","-race","-count=1","-mod=readonly","-overlay",spec,
                        "-v","-run","^TestNativeStoragePaths$","./src/Syseng/broker/projectRecords"],
                       cwd=ROOT,check=True)
