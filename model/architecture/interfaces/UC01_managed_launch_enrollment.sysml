package SysengUC01ManagedLaunchEnrollment {
    private import ScalarValues::String;
    private import SysengUC01ManagedLaunchGrant::UC01ManagedLaunchGrant;

    item def UC01ManagedLaunchEnrollment {
        doc /* Private record of one independently observed exact installed
               live role process and its registered public verification key.
               The protected deployment controller issues the one-use launch
               grant and private child handoff. It verifies the actual signed
               process lifetime, binds the fresh registered key and consumes
               the exact handoff grant before accepting enrollment. No
               private key or bearer grant is exported. The process keeps its
               key isolated under the managed OS boundary, closes enrollment
               handles and inherits no authority into tool workers. Reject
               wrong role, stale installation, missing lifetime evidence,
               duplicated handoff and uncertain or failed enrollment. */
        item consumedGrant : UC01ManagedLaunchGrant;
        attribute registrationIdentity : String;
        attribute roleArtifactIdentity : String;
        attribute processLifetimeIdentity : String;
        attribute publicVerificationKeyId : String;
    }
}
