"""Return data from the production runtime-input verifier for Go assertions."""

import hashlib
import json
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[3]
sys.path[:0] = [str(ROOT / "planning"), str(ROOT / "tests" / "model")]

import check_traceability
import go_compiler_binding_check as verifier


request = json.load(sys.stdin)
try:
    operation = request["operation"]
    if operation == "metadata":
        value = {"manifest": verifier.MANIFEST, "runtimeDirectories": verifier.RUNTIME_DIRECTORIES}
    elif operation == "reviewed":
        sources = verifier._reviewed_runtime(Path(request["root"]), request.get("model"))
        value = {name: hashlib.sha256(data).hexdigest() for name, data in sources.items()}
    elif operation == "fallback":
        value = verifier._runtime_fingerprint_for_model(request["model"])
    elif operation == "pr1":
        value = check_traceability.pr1_baseline_identity_matches(
            request["model"], request["metadata"], request["approved"],
        )
    else:
        raise ValueError(f"unknown observation {operation}")
    print(json.dumps({"value": value}))
except Exception as error:
    print(json.dumps({"error": str(error), "errorType": type(error).__name__}))
