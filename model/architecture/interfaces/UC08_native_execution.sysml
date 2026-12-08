package SysengUC08NativeExecutionInterface {
    private import ScalarValues::Integer;
    private import ScalarValues::String;
    private import SysengWorkflowContracts::BoundModelSelection;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengWorkflowContracts::SourceFile;

    item def NativeScenarioBinding {
        doc /* Adapter-issued identity of the exact authorized request and
               one-use preparation. Every command and evidence frame carries
               this same identity. */
        item exchange : EvidenceExchange;
        attribute preparedBindingId : String;
        attribute modelDigest : String;
        attribute scenario : String;
    }

    item def NativeScenarioValue {
        doc /* Exactly one runtime value, encoded in the pinned OpenSysML
               Value protobuf JSON format. Typed variants and ordered
               sequences preserve their native meaning and repetitions.
               The value projects directly to that object on the wire. */
        attribute encodedValue : String;
    }

    item def NativeScenarioInput {
        doc /* One prepared input and its declared type. The launch retains
               submission order across all features, including repeated
               values. The provider forms any required native groups after
               validating the complete ordered input array. */
        attribute feature : String;
        attribute declaredType : String;
        item value : NativeScenarioValue;
    }

    item def NativeScenarioLaunch {
        doc /* First and only launch command of a confined child session.
               The provider verifies the source digest and the presence of
               the selected entry. It resolves the canonical action
               definition or usage uniquely within the exact bound source
               set before any modeled effect. */
        item 'binding' : NativeScenarioBinding;
        item selection : BoundModelSelection;
        item sources : SourceFile[1..*] ordered;
        item inputs : NativeScenarioInput[*] ordered;
    }

    item def NativeScenarioCancel {
        doc /* An optional cooperative stop request for the same launch,
               deliverable while native execution is outstanding. A cancel
               winning before admission establishes affirmative refusal.
               After admission it requests a stop. */
        item 'binding' : NativeScenarioBinding;
    }

    enum def NativeScenarioObservationKind {
        doc /* Committed records attributable to the bound model and the
               running native performance. */
        enum actionEntry;
        enum stateEnter;
        enum stateExit;
        enum stateTransition;
        enum 'send';
        enum 'accept';
        enum assignment;
        enum output;
    }

    item def NativeScenarioObservation {
        doc /* A committed observation from this native run. Element identity
               denotes a canonical node in the bound model, using the exact
               source span for an unnamed node. Performance identity
               distinguishes runtime occurrences of the same node and
               remains stable within the session. A transition supplies both
               canonical state endpoints. For an assignment or output,
               element identifies the feature and value carries its actual
               typed value. */
        attribute kind : NativeScenarioObservationKind;
        attribute element : String;
        attribute performance : String;
        attribute sourceState : String[0..1];
        attribute targetState : String[0..1];
        item value : NativeScenarioValue[0..1];
    }

    enum def NativeScenarioFrameKind {
        doc /* Distinguishes native admission, observations and affirmative
               terminal evidence. */
        enum admitted;
        enum observed;
        enum notStarted;
        enum completed;
        enum interrupted;
    }

    item def NativeScenarioFrame {
        doc /* Evidence in contiguous native order. Admission establishes
               actual accepted executor entry before the first modeled
               effect. An affirmative pre-entry refusal is the only frame
               of a notStarted result. Completion or interruption follows
               admission and any committed observations. Interruption and
               refusal carry a reason. The committed native outcome fixes
               the terminal kind before encoding. The adapter accepts it
               after bounded closure of the evidence stream. Missing or
               invalid evidence leaves the result unestablished. */
        item 'binding' : NativeScenarioBinding;
        attribute sequence : Integer;
        attribute kind : NativeScenarioFrameKind;
        item observation : NativeScenarioObservation[0..1];
        attribute reason : String[0..1];
    }

    port def NativeScenarioExecutionPort {
        doc /* Provider view of one child session private to ModelAdapter.
               The adapter supplies commands on stdin and receives framed
               evidence on stdout. */
        in item launch : NativeScenarioLaunch;
        in item cancel : NativeScenarioCancel[0..1];
        out item evidence : NativeScenarioFrame[*] ordered;
    }
}
