package UC01FixtureMaterial {
    private import SysengDesignTypes::DesignInput;
    private import SysengModelTypes::FileChanges;
    private import SysengUC01Workflow::*;
    private import SysengUC01Stage::UC01StageDiscussion;

    item problem : DesignInput {
        attribute :>> text = "Design a review workflow.";
    }
    item needs : UC01NeedsInformation {
        attribute :>> problemContext = "Engineering";
        attribute :>> affectedStakeholders = ("Engineer");
        attribute :>> desiredOutcomes = ("Approve the exact draft");
        attribute :>> rationale = ("Retain traceability");
    }
    item knownRules : UC01EditRules {
        attribute :>> hasAllowRule = true;
    }
    item emptyDiscussion : UC01StageDiscussion;
    item fileChange : FileChanges {
        attribute :>> paths = ("model/design.sysml");
        attribute :>> changeText = "Write the proposed scoped model revision.";
    }
}
