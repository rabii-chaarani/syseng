"""Check the narrow R3 transport projection without re-generating the runtime."""

from hashlib import sha256
import subprocess

PUBLIC = "src/Syseng/contracts/types.gen.go"
BROKER = "src/Syseng/broker/contracts/types.gen.go"
IMPACT = "src/Syseng/broker/codeEvidence/contracts/types.gen.go"
# The protected UC01 projection immediately preceding R3.
PUBLIC_BASE = "f86da7ce769874660475ab892f85f800e8de24c2d4f602d6900f9abdb3e728f8"
MARK = "// UC12 R3 projection SHA-256: "
# WorkflowDispatch is a concrete Go channel element. Only the enriched
# ChangeImpactEvidenceDispatch specializes it with an optional base scope.
BASE_SCOPE = '\tCompletedBaseScope *EvidenceScope `json:"completedBaseScope,omitempty"`\n'


def section(source, first, after):
    start = source.index("// " + first + " represents ")
    end = source.index("// " + after + " represents ", start)
    return source[start:end].rstrip() + "\n"


def formatted(gofmt, text):
    return subprocess.run([gofmt], input=text, text=True, capture_output=True,
                          check=True, timeout=30).stdout


def project(gofmt, path, original, standalone, revision):
    if f"// Model SHA-256: {revision}\n" not in standalone:
        raise ValueError("Different UC12 standalone model")
    if path == PUBLIC:
        extra = section(standalone, "AssessChangeImpactWithEvidenceCall", "EditIntent")
        extra = extra.replace("[ImpactPath]", "[contractsSysengBrokerCodeEvidence.ImpactPath]")
    elif path == BROKER:
        extra = section(standalone, "CompareCompletedImpactChange", "EditEvidence")
        for name in ("RepositoryEvidenceCall", "RepositoryEvidenceResult"):
            marker = "type " + name + " struct {"
            i = original.index(marker)
            j = standalone.index(marker)
            original = (original[:i] + standalone[j:standalone.index("\n}", j)] +
                        original[original.index("\n}", i):])
        marker = "type WorkflowDispatch struct {\n"
        original = original.replace(marker, marker + BASE_SCOPE, 1)
    else:
        raise ValueError("Unexpected UC12 projection target")
    return formatted(gofmt, original + "\n" + MARK + revision + "\n" + extra)


def verify(gofmt, path, live, standalone, revision, baseline):
    original, marker, _ = live.partition("\n" + MARK)
    if not marker:
        raise ValueError("Missing UC12 projection marker")
    if path == BROKER:
        original = "".join(line for line in original.splitlines(keepends=True)
                           if not line.lstrip().startswith(("Uc12 ", "CompletedBaseScope ")))
        original = formatted(gofmt, original)
    if sha256(original.encode()).hexdigest() != baseline:
        raise ValueError(f"UC12 projection changed earlier declarations: {path}")
    if live != project(gofmt, path, original, standalone, revision):
        raise ValueError(f"UC12 projection differs from current contracts: {path}")
