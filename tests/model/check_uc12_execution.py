"""Bind the approved UC12 occurrence to the authenticated route and shared traversal."""

from hashlib import sha256
import json

from check_owner_actions import ASSESS, IMPACT, NATIVE, TERMINAL, identity
from owner_evidence import BROKER, operation, run_case

SITE_SIGNATURE = "2dd7084d9099498ff5f46f03f8cd5ff97d21a6f1966e596fa74f29d06714eced"
BUILD = "32179c8ab79bf94920d32bbc28e0da26c3e08118bff0e801c0355c7133f09089"
OWNER = "codeEvidence/impact_evidence_owner.go"
SUBMISSION = "codeEvidence/impact_evidence_submission.go"
TRACE = "TestRunImpactEvidenceAssessmentPreservesWorkflowTraceScopes"
ROUTE = "TestUC12ProtectedImpact/"
WORKFLOW = "out, steps, err := RunAssessCodeChangeImpactWorkflow(ctx, AssessCodeChangeImpactWorkflowInput{"
WITNESSES = {
    ASSESS + "assess": (OWNER, "assessment, err := runImpactEvidenceAssessment(ctx, input.snapshot.repository, input.change, input.gaps, input.comparison)"),
    ASSESS + "retainReply": (TERMINAL, "assessment := impactAssessment{trace: trace, unresolvedChangeEvidence: slices.Clone(unresolvedChangeEvidence)}"),
    IMPACT: (SUBMISSION, "return impactEvidenceAssessment{terminal: retainImpactTerminal(out.Report, gaps), steps: steps}, nil"),
    IMPACT + "::trace": (SUBMISSION, WORKFLOW),
    IMPACT + "::reportComplete": (TERMINAL, "return impactTerminal{state: impactCompleteReported, assessment: assessment}"),
    IMPACT + "::reportPartial": (TERMINAL, "return impactTerminal{state: impactPartialReported, assessment: assessment}"),
}


def signature(groups):
    return sha256(json.dumps(groups, sort_keys=True, separators=(",", ":")).encode()).hexdigest()


def require_sites(groups):
    # The live export is already canonically ordered by occurrence and location.
    # The mixed trace site includes both the owner and shared invocation rows.
    if signature(groups) != SITE_SIGNATURE:
        raise ValueError("Unreviewed UC12 occurrence, route, model or nested table")


def reviewed_inputs(root):
    files = [root / name for name in ("go.mod", "go.sum")]
    for folder in ("src/Syseng", NATIVE):
        files.extend((root / folder).rglob("*.go"))
    digest = sha256()
    for path in sorted(files):
        if path.resolve(strict=True) != path:
            raise ValueError(f"Unexpected link in UC12 inputs: {path}")
        digest.update(path.relative_to(root).as_posix().encode() + b"\0" + sha256(path.read_bytes()).digest())
    return digest.hexdigest()


def execute(root, go, expected_build=BUILD):
    build = reviewed_inputs(root)
    if build != expected_build:
        raise ValueError("Unreviewed UC12 build or verification source")
    package = BROKER + "/codeEvidence"
    # The in-package test asserts all eight ordered action scopes, including
    # the distinct inner partial and outer evidence-only partial branches.
    trace = run_case(root, go, package, TRACE, [package])
    step = operation(root, trace, SUBMISSION, WORKFLOW)
    if step["blockHits"] != 3:
        raise ValueError("Missing or repeated UC12 traversal")
    evidence, runs = {}, {}
    for mode in ("proposed", "completed", "inner_partial", "evidence_partial"):
        test = ROUTE + mode
        profile = run_case(root, go, NATIVE, test, [BROKER, package])
        digest = sha256(profile.encode()).hexdigest()
        runs[mode] = digest
        for path, statement in (("evidence_request.go", "owner = evidence.RunImpactEvidenceOwner"),
                                (OWNER, "reply := input.reply(request.Kind, dispatch.RepositoryEvidenceScope, assessment.terminal)"),
                                ("evidence_dispatch.go", "return publish(fence, r)")):
            if operation(root, profile, path, statement)["blockHits"] != 1:
                raise ValueError(f"Unconfirmed UC12 dispatch or publication: {mode}")
        exclude = "::reportComplete" if mode.endswith("partial") else "::reportPartial"
        for action, (file, statement) in WITNESSES.items():
            if action.endswith(exclude):
                continue
            proof = operation(root, profile, file, statement)
            if proof["blockHits"] != 1:
                raise ValueError(f"Repeated UC12 owner effect: {action}")
            evidence.setdefault(action, dict(proof, test=NATIVE + "/" + test, profile=digest))
    for mode in ("changed", "denied", "cancelled", "retry", "other_head", "missing_base"):
        profile = run_case(root, go, NATIVE, ROUTE + mode, [BROKER, package])
        runs[mode] = sha256(profile.encode()).hexdigest()
    return evidence, {"build": build, "cases": runs, "trace": package + "/" + TRACE,
                      "traceProfile": sha256(trace.encode()).hexdigest(), "siteDigest": SITE_SIGNATURE}


def verify(root, go, report, actions, expected_build=BUILD):
    groups = report["unmatchedSites"]
    require_sites(groups)
    live = {row["model"] for group in groups for row in group["current"]}
    installed = {row["model"] for row in report["matchedRows"]}
    ids = {action: identity(actions, action) for action in WITNESSES}
    if live - installed != set(ids.values()) or not ids.keys() <= set(report["unmatchedActions"]):
        raise ValueError("UC12 action identities do not match the enriched occurrence")
    proofs, receipt = execute(root, go, expected_build)
    if proofs.keys() != ids.keys():
        raise ValueError("Missing UC12 owner proof")
    receipt["sites"] = [signature(group) for group in groups]
    return {action: dict(proof, model=ids[action]) for action, proof in proofs.items()}, receipt
