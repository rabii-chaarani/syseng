package SysengDesktopQualification {
    private import ScalarValues::Boolean;
    private import ScalarValues::Integer;
    private import SysengSystem::Syseng;

    enum def QualificationVerdict {
        doc /* Readiness of one native configuration based on its applicable evidence. */
        enum fail;
        enum pending;
        enum pass;
    }

    analysis def QualifyNativeDesktop {
        doc /* Assess one exact native configuration against the approved desktop
               deployments. The assumptions are that the host confines authority,
               planning keeps its durable state and caller boundaries, and generated
               artifacts match their selected model. Qualify the configuration after
               its applicable observations pass, or hold it when evidence is missing
               or a criterion fails. */
        subject system : Syseng;

        in attribute inventoryComplete : Boolean = false {
            doc /* The required scopes and criterion IDs were reconciled with the
                   approved target, profile, routes and applicable backend. */
        }
        in attribute requiredCriteria : Integer = 0 {
            doc /* Count distinct applicable mandatory criterion IDs, including
                   those awaiting observations. */
        }
        in attribute passingCriteria : Integer = 0 {
            doc /* Count distinct required IDs with complete passing native evidence
                   for this configuration. */
        }
        in attribute failedCriteria : Integer = 0 {
            doc /* Count distinct required IDs with an observed native failure that
                   applies to this configuration. */
        }

        objective {
            doc /* Establish whether applicable native evidence supports governed work
                   for this configuration. */
        }

        return verdict : QualificationVerdict =
            if failedCriteria > 0 ? QualificationVerdict::fail
            else if inventoryComplete and requiredCriteria > 0 and
                passingCriteria == requiredCriteria and failedCriteria == 0
            ? QualificationVerdict::pass
            else QualificationVerdict::pending;
    }

    dependency approvedDeployments from QualifyNativeDesktop to
        SysengDesktopDeployment::MacOSAppleSilicon, SysengDesktopDeployment::WindowsX64,
        SysengDesktopDeployment::LinuxX64;
}
