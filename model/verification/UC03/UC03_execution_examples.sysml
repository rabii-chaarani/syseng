package SysengUC03VerificationExamples {
    private import ScalarValues::*;
    private import SysengUC03Structure::*;

    item def ReplyObservation {
        doc /* Fields used for observed and independently expected replies. */
        attribute hasStructure : Boolean;
        attribute hasFailure : Boolean;
        attribute why : String[*];
        attribute selection : String[*];
        attribute categories : String[*];
        attribute correctUse : Boolean;
        attribute folders : String[*];
        attribute modules : String[*];
        attribute internalParts : String[*];
        attribute interfaces : String[*];
        attribute dependencies : String[*];
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        item modelInput : SubmittedModel;
        attribute selectionKey : String;
        attribute intendedUse : StructureUse;
        item expected : ReplyObservation;
    }
}
