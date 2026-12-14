package SysengUC14Workflow {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC14Examination::*;
    private import SysengUC14Validation::*;
    private import SysengUC14::CreateSysMLModelFromExistingCodebase;
    private import SysengSystem::Syseng;

    action def ModelExistingCodebaseWorkflow {
        doc /* The engineer identifies the scope. The agent identifies the version
               and requests evidence. New information after a blocked request
               starts a fresh invocation. For resolved requests, the transcript
               supplies the initial submission and any engineer-directed revisions. */
        in item examination : Examination;
        in item submissions : Submission[*] ordered;
        out item evidence : Examination[0..1];
        out attribute clarification : String[*];
        out item presentations : ValidationReply[*] ordered;
        attribute position : Integer = 1;

        first start;
        then action requestScopedEvidence;
        then action examine : ExamineSources { in item :>> request = examination; }
        then decide evidenceRoute;
        if examine.evidence->isEmpty() then askEngineerForInformation;
        else returnEvidenceToAgent;
        action askEngineerForInformation { assign clarification := examine.clarification; }
        then done;
        action returnEvidenceToAgent { assign evidence := examine.evidence; }
        then decide drafting;
        if evidence.gaps->notEmpty() then draftWithExplicitGaps;
        else draftSupportedModel;
        action draftWithExplicitGaps;
        then draftReady;
        action draftSupportedModel;
        then draftReady;
        merge draftReady;
        then decide submissionAvailable;
        if position <= submissions->size() then submitExactDraft;
        else done;
        action submitExactDraft : ValidateSubmission {
            in item :>> submission = submissions#(position);
        }
        then action presentDraftEvidenceGapsAndStatus {
            assign presentations := (presentations, submitExactDraft.reply);
        }
        then decide review;
        if position < submissions->size() then reviseFromCorrections;
        else done;
        action reviseFromCorrections { assign position := position + 1; }
        then draftReady;
    }

    part syseng : Syseng {
        perform action examine : ExamineSources;
        perform action validate : ValidateSubmission;
    }
    dependency useCaseTrace from ModelExistingCodebaseWorkflow to CreateSysMLModelFromExistingCodebase;
}
