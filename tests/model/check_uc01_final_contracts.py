"""Compare the protected final-review projection with standalone compiler output."""

import argparse
import json
from pathlib import Path
import re
from tempfile import TemporaryDirectory

from sys import path

ROOT = Path(__file__).resolve().parents[2]
path.insert(0, str(ROOT / "planning"))
from go_compiler_model import snapshot_model


def declaration(source, name):
    marker = f"// {name} represents "
    start = source.index(marker)
    end = source.find("\n// ", start)
    return " ".join(source[start:end if end != -1 else None].split())


def check(generated):
    public = Path("src/Syseng/contracts/types.gen.go")
    standalone = (generated / public).read_text()
    product = (ROOT / public).read_text()
    owner = (ROOT / "src/Syseng/broker/designControl/contracts/types.gen.go").read_text()
    base = json.loads((ROOT / ".opensysml-go.json").read_text())["model"]
    with TemporaryDirectory() as temp:
        revision, _ = snapshot_model(Path(temp))
    from check_current_bindings import SYS14_MODEL, CURRENT_MODEL
    installed = CURRENT_MODEL if revision == SYS14_MODEL else revision
    compare(standalone, product, owner, base, revision, installed_revision=installed)
    print("Verified three final review declarations and three Design Control types")


def compare(standalone, product, owner, base, revision, *, installed_revision=None):
    if f"// Model SHA-256: {revision}\n" not in standalone:
        raise ValueError("Regenerate standalone contracts for the current model")
    if (f"// Base model SHA-256: {base}\n" not in product or
            f"// UC01 final review projection SHA-256: {installed_revision or revision}\n" not in product):
        raise ValueError("Missing separate base and final review model provenance")
    if declaration(standalone, "StandaloneDesignStatus") != declaration(product, "StandaloneDesignStatus"):
        raise ValueError("The standalone Design status differs from its model")
    design = declaration(product, "DesignReply")
    for prefix in ("contractbase.", "contractsSysengBrokerDesignControl."):
        design = design.replace(prefix, "")
    if declaration(standalone, "DesignReply") != design:
        raise ValueError("The integrated Design reply differs from its model")
    for name in ("UC01Decision", "UC01FinalOffer", "UC01FeedbackKind"):
        if declaration(standalone, name) != declaration(owner, name):
            raise ValueError(f"The Design Control declaration differs for {name}")
    for name in ("DecideReviewOffer", "ReviewReceipt", "UC01FinalConfirmation"):
        expected = declaration(standalone, name)
        for symbol, package in (("UC01Decision", "contractsSysengBrokerDesignControl"),
                                ("UC01FinalOffer", "contractsSysengBrokerDesignControl"),
                                ("UC01FeedbackKind", "contractsSysengBrokerDesignControl"),
                                ("UC01Outcome", "contractbase")):
            expected = re.sub(rf"(?<![.\w]){symbol}\b", f"{package}.{symbol}", expected)
        if expected != declaration(product, name):
            raise ValueError(f"Standalone and integrated contracts differ for {name}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("generated", type=Path, help="Output directory of planning/generate_go.py")
    check(parser.parse_args().generated)
