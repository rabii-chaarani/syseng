package SysengUC14Examination {
    private import ScalarValues::*;
    item def Examination {
        doc /* Evidence observations for the requested version and scope.
               Each evidence item includes its substantiating source reference.
               Each gap identifies the unresolved element and evidence needed. */
        attribute snapshotId : String;
        attribute scope : String;
        attribute accessible : Boolean;
        attribute clearScope : Boolean;
        attribute citedEvidence : String[*];
        attribute gaps : String[*];
    }
    action def ExamineSources {
        doc /* Respond to the agent's request. Withhold the evidence bundle
               whenever the requested version or scope cannot be resolved. */
        in item request : Examination;
        out item evidence : Examination[0..1];
        out attribute clarification : String[*];
        first start;
        then decide admission;
        if request.accessible and request.clearScope then examineScopedSources;
        else reportBlocked;
        action examineScopedSources { assign evidence := request; }
        then done;
        action reportBlocked {
            if not request.accessible {
                assign clarification := "Requested snapshot inaccessible. Supply access to the requested snapshot.";
            }
            if not request.clearScope {
                assign clarification := (clarification, "Ambiguous scope. Identify the intended code elements.");
            }
        }
        then done;
    }
}
