
package ExpressionFixture {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;

    item def Label {
        attribute tag : String default = "tag";
        attribute weight : Integer;
    }
    item def Note :> Label {
        attribute :>> tag default = "note";
    }

    calc def AddAscending {
        in values : Integer[0..*] ordered nonunique;
        return result : Integer = if values->isEmpty() ? 0 else
            values#(1) + AddAscending(values->select {
                in candidate : Integer;
                candidate > values#(1)
            });
    }

    calc def Mark {
        in additional : Integer default = 0;
        in totalWeight : Integer default = 5;
        item firstNote : Note = new Note(weight = 2);
        item secondNote : Note = new Note("note", 3);
        attribute weights : Integer[0..*] ordered nonunique = (firstNote, secondNote).weight;
        attribute score : Integer = AddAscending(weights);
        return completed : String = if score + additional == totalWeight and firstNote istype Label and
            firstNote != secondNote and ((firstNote, secondNote) as Note)->size() == 2
            ? firstNote.tag + secondNote.tag else "invalid";
    }

    calc def EntryPoint {
        return computed : String = Mark(totalWeight = 5);
    }
}
