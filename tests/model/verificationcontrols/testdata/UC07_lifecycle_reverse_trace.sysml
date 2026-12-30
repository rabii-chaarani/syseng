package Fixture {
private import ScalarValues::*;
private import SequenceFunctions::*;
private import SysengUC07Lifecycle::*;
private import SysengUC07Workflow::*;
item def Launch;
part emptyWithoutExpectations { exhibit state harness {
                entry; then ready; state ready;
                transition launch first ready accept Launch then life;
                state life : ReviewInvocation { ref item :>> boundSelection = new SelectedModelEvidence(readBlocker = (), resolved = new ReviewMaterial(architecture = (), interfaces = (), needs = (), requirements = (), constraints = (), establishedLinks = ()), expectedDesign = (), expectedLinks = ()); }
            } }
part emptyReadable { exhibit state harness {
                entry; then ready; state ready;
                transition launch first ready accept Launch then life;
                state life : ReviewInvocation { ref item :>> boundSelection = new SelectedModelEvidence(readBlocker = (), resolved = new ReviewMaterial(architecture = (), interfaces = (), needs = (), requirements = (), constraints = (), establishedLinks = ()), expectedDesign = ("C::Controller"), expectedLinks = ("C::Controller -> N1")); }
            } }
part bothGaps { exhibit state harness {
                entry; then ready; state ready;
                transition launch first ready accept Launch then life;
                state life : ReviewInvocation { ref item :>> boundSelection = new SelectedModelEvidence(readBlocker = (), resolved = new ReviewMaterial(architecture = ("B::Controller", "BLibrary::ReferencedPart"), interfaces = ("B::Port"), needs = ("B::N1"), requirements = ("B::R1"), constraints = ("B::C1"), establishedLinks = ("B::Controller -> B::N1")), expectedDesign = ("B::Controller", "BLibrary::ReferencedPart", "B::Port", "B::Monitor"), expectedLinks = ("B::Controller -> B::N1", "B::Port -> R2")); }
            } }
part missingLink { exhibit state harness {
                entry; then ready; state ready;
                transition launch first ready accept Launch then life;
                state life : ReviewInvocation { ref item :>> boundSelection = new SelectedModelEvidence(readBlocker = (), resolved = new ReviewMaterial(architecture = ("A::Controller", "ALibrary::ReferencedPart"), interfaces = ("A::Port"), needs = ("A::N1"), requirements = ("A::R1"), constraints = ("A::C1"), establishedLinks = ("A::Controller -> A::N1")), expectedDesign = ("A::Controller", "ALibrary::ReferencedPart", "A::Port"), expectedLinks = ("A::Controller -> A::N1", "A::Port -> R2")); }
            } }
part missingElement { exhibit state harness {
                entry; then ready; state ready;
                transition launch first ready accept Launch then life;
                state life : ReviewInvocation { ref item :>> boundSelection = new SelectedModelEvidence(readBlocker = (), resolved = new ReviewMaterial(architecture = ("A::Controller", "ALibrary::ReferencedPart"), interfaces = ("A::Port"), needs = ("A::N1"), requirements = ("A::R1"), constraints = ("A::C1"), establishedLinks = ("A::Controller -> A::N1")), expectedDesign = ("A::Controller", "ALibrary::ReferencedPart", "A::Port", "A::Monitor"), expectedLinks = ("A::Controller -> A::N1")); }
            } }
part unreadable { exhibit state harness {
                entry; then ready; state ready;
                transition launch first ready accept Launch then life;
                state life : ReviewInvocation { ref item :>> boundSelection = new SelectedModelEvidence(readBlocker = ("permission denied for B"), resolved = new ReviewMaterial(architecture = ("B::Controller", "BLibrary::ReferencedPart"), interfaces = ("B::Port"), needs = ("B::N1"), requirements = ("B::R1"), constraints = ("B::C1"), establishedLinks = ("B::Controller -> B::N1")), expectedDesign = ("B::Controller", "BLibrary::ReferencedPart", "B::Port"), expectedLinks = ("B::Controller -> B::N1")); }
            } }
part otherModel { exhibit state harness {
                entry; then ready; state ready;
                transition launch first ready accept Launch then life;
                state life : ReviewInvocation { ref item :>> boundSelection = new SelectedModelEvidence(readBlocker = (), resolved = new ReviewMaterial(architecture = ("B::Controller", "BLibrary::ReferencedPart"), interfaces = ("B::Port"), needs = ("B::N1"), requirements = ("B::R1"), constraints = ("B::C1"), establishedLinks = ("B::Controller -> B::N1")), expectedDesign = ("B::Controller", "BLibrary::ReferencedPart", "B::Port"), expectedLinks = ("B::Controller -> B::N1")); }
            } }
part complete { exhibit state harness {
                entry; then ready; state ready;
                transition launch first ready accept Launch then life;
                state life : ReviewInvocation { ref item :>> boundSelection = new SelectedModelEvidence(readBlocker = (), resolved = new ReviewMaterial(architecture = ("A::Controller", "ALibrary::ReferencedPart"), interfaces = ("A::Port"), needs = ("A::N1"), requirements = ("A::R1"), constraints = ("A::C1"), establishedLinks = ("A::Controller -> A::N1")), expectedDesign = ("A::Controller", "ALibrary::ReferencedPart", "A::Port"), expectedLinks = ("A::Controller -> A::N1")); }
            } }
action inspectAll {
first start;
then send new Launch() to emptyWithoutExpectations;
then send new Launch() to emptyReadable;
then send new Launch() to bothGaps;
then send new Launch() to missingLink;
then send new Launch() to missingElement;
then send new Launch() to unreadable;
then send new Launch() to otherModel;
then send new Launch() to complete;
then accept after 1 [SI::s]; then action inspect {
} then done; } }