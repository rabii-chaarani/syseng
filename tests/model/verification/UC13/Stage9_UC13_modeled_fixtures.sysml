package Stage9UC13Fixtures {
    private import SysengSystem::Syseng;
    private import ControlFunctions::*;
    private import SysengUC13Workflow::*;
    private import SysengUC13Evidence::*;
    private import SysengUC13VerificationExecution::*;

    part system : Syseng;

    item qualifiedTarget : VerificationExample = new VerificationExample(
        submittedIntent = new EditIntent(requiredRoles = ("parser"), openQuestions = ()),
        submittedEvidence = (
            new EditEvidence(
                editRole = "parser",
                qualifiedName = "core::parse",
                location = "src/core:12",
                relevance = "change syntax"),
            new EditEvidence(
                editRole = "legacy parser",
                qualifiedName = "old::parse",
                location = "src/old:4",
                relevance = "legacy syntax"),
            new EditEvidence(
                editRole = "caller",
                qualifiedName = "ui::render",
                location = "src/ui:7",
                relevance = "invoke parser")),
        expected = new ExpectedReply(
            complete = true,
            gaps = (),
            targets = ("core::parse|src/core:12|change syntax")));

    item relocatedTarget : VerificationExample = new VerificationExample(
        submittedIntent = new EditIntent(requiredRoles = ("parser"), openQuestions = ()),
        submittedEvidence = (
            new EditEvidence(
                editRole = "parser",
                qualifiedName = "core::parse",
                location = "src/new:40",
                relevance = "change syntax"),
            new EditEvidence(
                editRole = "legacy parser",
                qualifiedName = "old::parse",
                location = "src/old:4",
                relevance = "legacy syntax")),
        expected = new ExpectedReply(
            complete = true,
            gaps = (),
            targets = ("core::parse|src/new:40|change syntax")));

    item underspecified : VerificationExample = new VerificationExample(
        submittedIntent = new EditIntent(requiredRoles = (), openQuestions = ()),
        submittedEvidence = (
            new EditEvidence(
                editRole = "parser",
                qualifiedName = "core::parse",
                location = "src/core:12",
                relevance = "change syntax"),
            new EditEvidence(
                editRole = "legacy parser",
                qualifiedName = "old::parse",
                location = "src/old:4",
                relevance = "legacy syntax"),
            new EditEvidence(
                editRole = "caller",
                qualifiedName = "ui::render",
                location = "src/ui:7",
                relevance = "invoke parser")),
        expected = new ExpectedReply(
            complete = false,
            gaps = ("intended edit unspecified"),
            targets = ()));

    item missingEvidence : VerificationExample = new VerificationExample(
        submittedIntent = new EditIntent(requiredRoles = ("writer"), openQuestions = ()),
        submittedEvidence = (
            new EditEvidence(
                editRole = "parser",
                qualifiedName = "core::parse",
                location = "src/core:12",
                relevance = "change syntax"),
            new EditEvidence(
                editRole = "legacy parser",
                qualifiedName = "old::parse",
                location = "src/old:4",
                relevance = "legacy syntax"),
            new EditEvidence(
                editRole = "caller",
                qualifiedName = "ui::render",
                location = "src/ui:7",
                relevance = "invoke parser")),
        expected = new ExpectedReply(
            complete = false,
            gaps = ("writer"),
            targets = ()));

    item ambiguousRole : VerificationExample = new VerificationExample(
        submittedIntent = new EditIntent(requiredRoles = ("parser", "renderer"), openQuestions = ()),
        submittedEvidence = (
            new EditEvidence(
                editRole = "parser",
                qualifiedName = "core::parse",
                location = "src/core:12",
                relevance = "change syntax"),
            new EditEvidence(
                editRole = "legacy parser",
                qualifiedName = "old::parse",
                location = "src/old:4",
                relevance = "legacy syntax"),
            new EditEvidence(
                editRole = "caller",
                qualifiedName = "ui::render",
                location = "src/ui:7",
                relevance = "invoke parser"),
            new EditEvidence(
                editRole = "renderer",
                qualifiedName = "text::render",
                location = "src/text:3",
                relevance = "render new syntax"),
            new EditEvidence(
                editRole = "renderer",
                qualifiedName = "web::render",
                location = "src/web:6",
                relevance = "render new syntax"),
            new EditEvidence(
                editRole = "text renderer",
                qualifiedName = "text::render",
                location = "src/text:3",
                relevance = "render new syntax")),
        expected = new ExpectedReply(
            complete = false,
            gaps = ("renderer"),
            targets = ("core::parse|src/core:12|change syntax")));

    item clarifiedRole : VerificationExample = new VerificationExample(
        submittedIntent = new EditIntent(requiredRoles = ("parser", "text renderer"), openQuestions = ()),
        submittedEvidence = (
            new EditEvidence(
                editRole = "parser",
                qualifiedName = "core::parse",
                location = "src/core:12",
                relevance = "change syntax"),
            new EditEvidence(
                editRole = "legacy parser",
                qualifiedName = "old::parse",
                location = "src/old:4",
                relevance = "legacy syntax"),
            new EditEvidence(
                editRole = "caller",
                qualifiedName = "ui::render",
                location = "src/ui:7",
                relevance = "invoke parser"),
            new EditEvidence(
                editRole = "renderer",
                qualifiedName = "text::render",
                location = "src/text:3",
                relevance = "render new syntax"),
            new EditEvidence(
                editRole = "renderer",
                qualifiedName = "web::render",
                location = "src/web:6",
                relevance = "render new syntax"),
            new EditEvidence(
                editRole = "text renderer",
                qualifiedName = "text::render",
                location = "src/text:3",
                relevance = "render new syntax")),
        expected = new ExpectedReply(
            complete = true,
            gaps = (),
            targets = (
                "core::parse|src/core:12|change syntax",
                "text::render|src/text:3|render new syntax")));

    item openQuestion : VerificationExample = new VerificationExample(
        submittedIntent = new EditIntent(requiredRoles = ("parser"), openQuestions = ("which output format?")),
        submittedEvidence = (
            new EditEvidence(
                editRole = "parser",
                qualifiedName = "core::parse",
                location = "src/core:12",
                relevance = "change syntax"),
            new EditEvidence(
                editRole = "legacy parser",
                qualifiedName = "old::parse",
                location = "src/old:4",
                relevance = "legacy syntax"),
            new EditEvidence(
                editRole = "caller",
                qualifiedName = "ui::render",
                location = "src/ui:7",
                relevance = "invoke parser")),
        expected = new ExpectedReply(
            complete = false,
            gaps = ("which output format?"),
            targets = ("core::parse|src/core:12|change syntax")));
}
