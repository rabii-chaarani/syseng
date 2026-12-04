package SysengUC02PlanVerificationObservations {
    private import ScalarValues::String;

    item def PlanObservation {
        doc /* Ordered tasks and scoped context from a returned model plan. */
        attribute tasks : String[*] ordered nonunique;
        attribute outcomes : String[*] ordered nonunique;
        attribute prerequisites : String[*];
        attribute actions : String[*];
        attribute components : String[*];
        attribute interfaces : String[*];
        attribute cases : String[*];
    }
}
