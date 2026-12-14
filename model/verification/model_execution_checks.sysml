package SysengVerificationExecution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;

    calc def SameIdentifiers {
        doc /* Compare unique identity lists without asserting an order. */
        in attribute actual : String[*];
        in attribute expected : String[*];
        return attribute matches : Boolean = actual->size() == expected->size()
            and expected->forAll { in identity : String; actual->includes(identity) };
    }

    calc def SameSequence {
        doc /* Compare ordered observations, including repeated values. */
        in attribute actual : String[*] ordered nonunique;
        in attribute expected : String[*] ordered nonunique;
        return attribute matches : Boolean =
            if expected->isEmpty() ? actual->isEmpty() else actual == expected;
    }

    abstract analysis def CompareObservedOrder {
        doc /* Judge an attributed, bounded trace against its independent expectation. */
        subject system : Syseng;
        in attribute complete : Boolean;
        in attribute observed : String[*] ordered nonunique;
        in attribute expected : String[*] ordered nonunique;
        objective { doc /* Verify the complete modeled event order and multiplicity. */ }
        return verdict : VerdictKind = if not complete ? VerdictKind::inconclusive
            else if SameSequence(observed, expected) ? VerdictKind::pass else VerdictKind::fail;
    }
}
