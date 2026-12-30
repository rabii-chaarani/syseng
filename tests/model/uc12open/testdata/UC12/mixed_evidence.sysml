package UC12Trace {
        private import ScalarValues::*;
        private import SysengUC12Evidence::*;
        private import SysengUC12Workflow::*;
        action exercise {
            out attribute directKeys : String[*] ordered;
out attribute targetsMissing : String[*] ordered;
out attribute relationsMissing : String[*] ordered;
out attribute effects : String[*] ordered;
out attribute nodes0 : String[*] ordered;
out attribute relationIds0 : String[*] ordered;
out attribute nodes1 : String[*] ordered;
out attribute relationIds1 : String[*] ordered;
            out attribute partial : Boolean;
            first start;
            then action call : AssessCodeChangeImpactWorkflow {
                in item :>> submittedRepository = new RepositoryEvidence(elements = ("A", "B", "C", "Other"), relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B")), new ImpactRelation(identity = "bc", origin = "B", affected = ("C")), new ImpactRelation(identity = "gap", origin = "A", affected = ())));
                in item :>> submittedChange = new SubmittedChange(targets = ("A", "X"), evidencedElements = (), superseded = (), relations = ());
            }
            then action inspect { assign directKeys := call.report.direct;
assign targetsMissing := call.report.unresolvedTargets;
assign relationsMissing := call.report.unresolvedRelations;
assign effects := call.report.downstream.effect;
assign nodes0 := call.report.downstream#(1).nodes;
assign relationIds0 := call.report.downstream#(1).relationIds;
assign nodes1 := call.report.downstream#(2).nodes;
assign relationIds1 := call.report.downstream#(2).relationIds; assign partial := call.report.incomplete; }
            then done;
        }
    }