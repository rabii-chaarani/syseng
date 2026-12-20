package SysengUC01DraftValidationInterface {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01WorkingDraftSourceInterface::UC01WorkingDraftSource;
    private import SysengUC01DraftEffectInterface::UC01DraftValidationIdentity;
    private import SysengUC01Ledger::UC01ReviewLedger;
    private import SysengUC01Checks::UC01ValidationAttempt;

    item def UC01DraftValidationRegistration {
        doc /* Gateway-issued identity for one compare and register on the admitted
               Design Control invocation. Compare expectedDesignVersion, exact
               current source and observed approved inputs, and the prepared fresh
               identity and sequence in one authoritative Records transaction.
               Preserve the working source and approvals. No check starts here. */
        item exchange : EvidenceExchange;
        attribute effectId : String {
            doc /* The independently paired existing updateProject effect for this registration. */
        }
        attribute expectedDesignVersion : String;
        item source : UC01WorkingDraftSource;
        item validation : UC01DraftValidationIdentity;
    }

    enum def UC01DraftRegistrationDisposition {
        doc /* Authoritative status of one previously selected registration. */
        enum noAttempt;
        enum failed;
        enum unknown;
        enum registered;
    }

    item def UC01DraftValidationRegistrationReceipt {
        doc /* Correlate the exact original registration, including the old design
               version, source and prepared identity. Only a settled registration
               carries its new non-reused version and exact registered ledger.
               The committed version must differ from the retired pre-register
               version. The unknown result settles no registration and cannot
               authorize another submission of this update. */
        item registration : UC01DraftValidationRegistration;
        attribute disposition : UC01DraftRegistrationDisposition;
        attribute registeredDesignVersion : String[0..1] default = ();
        item registeredLedger : UC01ReviewLedger[0..1] default = ();
    }

    item def UC01DraftRegistrationRead {
        doc /* The authenticated Gateway correlates a separate fresh read with
               the one original registration. Records reads its authoritative
               settlement and currentness. A stale existing registration, a
               missing row and an unknown outcome are distinct from a confirmed
               current result. The read creates no registration. */
        item exchange : EvidenceExchange;
        item registration : UC01DraftValidationRegistration;
    }

    item def UC01DraftRegistrationObservation {
        doc /* Independently read the matching registration receipt and its
               current design version. Currentness additionally requires
               the same working source and approved input observations.
               Absent receipt or version grants no validation authority. */
        item request : UC01DraftRegistrationRead;
        item receipt : UC01DraftValidationRegistrationReceipt[0..1] default = ();
        attribute currentDesignVersion : String[0..1] default = ();
    }

    item def UC01RegisteredDraftValidation {
        doc /* A fresh ModelAdapter exchange, bound by the existing Gateway to
               the exact confirmed and still-current registration. Use the
               registered design version, same attempt and exact retained source,
               including normalized overlay and actual approved inputs. Project
               the registration and settled version, with no registered ledger. */
        item exchange : EvidenceExchange;
        item registration : UC01DraftValidationRegistration;
        attribute registeredDesignVersion : String;
    }

    item def UC01RegisteredDraftValidationEvidence {
        doc /* Independent ModelAdapter observation of the exact registered draft
               under this validation exchange. For a completed attempt include
               every applicable check actually observed, including model rules
               and applicable cycle and required API checks, plus attributable
               findings. Identifiers, checked revision and actual input reads
               match this exchange. Timeout or unavailable is explicit and
               cannot establish a checked offer. The Gateway must re-establish
               registration and source currentness separately at every actual
               protected offer persistence and release boundary. Generic diagnostics alone supply no check inventory. */
        item request : UC01RegisteredDraftValidation;
        item observed : UC01ValidationAttempt;
    }
}
