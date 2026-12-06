package ProbeState {
    private import ScalarValues::Integer;
    attribute def Ping;
    part def Worker {
        attribute hits : Integer = 0;
        state Gate {
            entry; then idle;
            state idle;
            state accepted {
                entry action { assign hits := hits + 1; }
            }
            transition first idle accept Ping then accepted;
        }
    }
    action def Drive {
        action create { out result : Worker = new Worker(); }
        action launch { in worker : Worker; perform worker.Gate.start; }
        action notify { in worker : Worker; send new Ping() to worker; }
        flow create.result to launch.worker;
        flow create.result to notify.worker;
        first start then create;
        first create then launch;
        first launch then notify;
        first notify then done;
    }
}
