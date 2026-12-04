"""Exercise the Stage 8 qualification verdict with synthetic evidence."""

from pathlib import Path

from check_uc01_workflow import invoke


ROOT = Path(__file__).resolve().parents[2]
SYSTEM = "SysengSystem::Syseng"
ANALYSIS = "SysengDesktopQualification::QualifyNativeDesktop"
CASES = (
    ("complete passing evidence", "true, 3, 3, 0", "pass"),
    ("observed failure amid missing evidence", "false, 3, 1, 1", "fail"),
    ("incomplete observations", "true, 3, 2, 0", "pending"),
    ("unconfirmed inventory with passing observations", "false, 3, 3, 0", "pending"),
    ("empty required inventory", "true, 0, 0, 0", "pending"),
    ("omitted evidence", "", "pending"),
)


def main():
    flags = ["-instantiate", SYSTEM]
    for _, arguments, _ in CASES:
        flags.extend(("-analysis", f"{ANALYSIS}({arguments}) {SYSTEM}"))

    checks = invoke("sysml", [ROOT / "model"], flags, "")
    assert len(checks) == len(CASES), f"Expected {len(CASES)} verdicts, got {len(checks)}"
    for (name, _, expected), check in zip(CASES, checks):
        values = {pin["name"]: pin["value"] for pin in check["values"]}
        actual = values.get("verdict")
        assert actual == f"[QualificationVerdict::{expected}]", (name, expected, actual)
        print(f"{name}: {expected}")


if __name__ == "__main__":
    main()
