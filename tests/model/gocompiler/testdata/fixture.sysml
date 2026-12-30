
package Fixture {
    private import ScalarValues::*;

    action def Compute {
        in attribute operand : Integer;
        out attribute answer : Integer;
        first start;
        then action calculate { assign answer := operand + 1; }
        then done;
    }

    item def Request;
    state def Activity {
        attribute enabled : Boolean = true;
        entry; then idle;
        state idle;
        transition activate first idle accept request : Request if enabled then active;
        state active;
    }

    port def Delivery {
        in attribute request : Integer;
        out attribute reply : Integer;
    }

    part def Worker {
        port server : Delivery;
        port client : ~Delivery;
        perform action compute : Compute;
        part job { exhibit state phase : Activity; }
    }

    part def SpecializedWorker :> Worker {
        port :>> server : Delivery;
    }

    part def Assembly {
        part west : SpecializedWorker;
        part east : SpecializedWorker;
        connection peer connect west.client to east.server;
    }
}
