package LifeFixture {
private import ScalarValues::*;
private import SequenceFunctions::*;
private import SysengUC12Evidence::*;
private import SysengUC12Lifecycle::*;
state def proposalInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = (new ImpactRelation(identity = "bc", origin = "B", affected = ("C"))));
                in item :>> change = new SubmittedChange(targets = ("A"), evidencedElements = (), superseded = (), relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B"))));
            }
state def otherRevisionInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = ());
                in item :>> change = new SubmittedChange(targets = ("A"), evidencedElements = (), superseded = (), relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B"))));
            }
state def emptyScopeInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = ());
                in item :>> change = new SubmittedChange(targets = (), evidencedElements = (), superseded = (), relations = ());
            }
state def unresolvedChangeInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = (new ImpactRelation(identity = "bc", origin = "B", affected = ("C"))));
                in item :>> change = new SubmittedChange(targets = ("X"), evidencedElements = (), superseded = (), relations = ());
            }
state def originalInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = (new ImpactRelation(identity = "bc", origin = "B", affected = ("C")), new ImpactRelation(identity = "gap", origin = "A", affected = ())));
                in item :>> change = new SubmittedChange(targets = ("A"), evidencedElements = (), superseded = (), relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B"))));
            }
state def clarifiedInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = (new ImpactRelation(identity = "bc", origin = "B", affected = ("C")), new ImpactRelation(identity = "gap", origin = "A", affected = ("D"))));
                in item :>> change = new SubmittedChange(targets = ("A"), evidencedElements = (), superseded = (), relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B"))));
            }
part proposal { exhibit state life : proposalInputs; }
part otherRevision { exhibit state life : otherRevisionInputs; }
part emptyScope { exhibit state life : emptyScopeInputs; }
part unresolvedChange { exhibit state life : unresolvedChangeInputs; }
part original { exhibit state life : originalInputs; }
part clarified { exhibit state life : clarifiedInputs; }
action drive {
out attribute proposal_single : Boolean;
out attribute proposal_partial : Boolean;
out attribute proposal_direct : String[*];
out attribute proposal_unresolvedTargets : String[*];
out attribute proposal_unresolvedRelations : String[*];
out attribute proposal_effects : String[*];
out attribute proposal_nodes1 : String[*] ordered;
out attribute proposal_relationIds1 : String[*] ordered;
out attribute proposal_nodes2 : String[*] ordered;
out attribute proposal_relationIds2 : String[*] ordered;
out attribute otherRevision_single : Boolean;
out attribute otherRevision_partial : Boolean;
out attribute otherRevision_direct : String[*];
out attribute otherRevision_unresolvedTargets : String[*];
out attribute otherRevision_unresolvedRelations : String[*];
out attribute otherRevision_effects : String[*];
out attribute otherRevision_nodes1 : String[*] ordered;
out attribute otherRevision_relationIds1 : String[*] ordered;
out attribute emptyScope_single : Boolean;
out attribute emptyScope_partial : Boolean;
out attribute emptyScope_direct : String[*];
out attribute emptyScope_unresolvedTargets : String[*];
out attribute emptyScope_unresolvedRelations : String[*];
out attribute emptyScope_effects : String[*];
out attribute unresolvedChange_single : Boolean;
out attribute unresolvedChange_partial : Boolean;
out attribute unresolvedChange_direct : String[*];
out attribute unresolvedChange_unresolvedTargets : String[*];
out attribute unresolvedChange_unresolvedRelations : String[*];
out attribute unresolvedChange_effects : String[*];
out attribute original_single : Boolean;
out attribute original_partial : Boolean;
out attribute original_direct : String[*];
out attribute original_unresolvedTargets : String[*];
out attribute original_unresolvedRelations : String[*];
out attribute original_effects : String[*];
out attribute original_nodes1 : String[*] ordered;
out attribute original_relationIds1 : String[*] ordered;
out attribute original_nodes2 : String[*] ordered;
out attribute original_relationIds2 : String[*] ordered;
out attribute clarified_single : Boolean;
out attribute clarified_partial : Boolean;
out attribute clarified_direct : String[*];
out attribute clarified_unresolvedTargets : String[*];
out attribute clarified_unresolvedRelations : String[*];
out attribute clarified_effects : String[*];
out attribute clarified_nodes1 : String[*] ordered;
out attribute clarified_relationIds1 : String[*] ordered;
out attribute clarified_nodes2 : String[*] ordered;
out attribute clarified_relationIds2 : String[*] ordered;
out attribute clarified_nodes3 : String[*] ordered;
out attribute clarified_relationIds3 : String[*] ordered;
first start; then accept after 1 [SI::s]; then action inspect {
assign proposal_single := proposal.life.retained->size() == 1;
assign proposal_partial := proposal.life.retained.incomplete;
assign proposal_direct := proposal.life.retained.direct;
assign proposal_unresolvedTargets := proposal.life.retained.unresolvedTargets;
assign proposal_unresolvedRelations := proposal.life.retained.unresolvedRelations;
assign proposal_effects := proposal.life.retained.downstream.effect;
assign proposal_nodes1 := proposal.life.retained.downstream#(1).nodes;
assign proposal_relationIds1 := proposal.life.retained.downstream#(1).relationIds;
assign proposal_nodes2 := proposal.life.retained.downstream#(2).nodes;
assign proposal_relationIds2 := proposal.life.retained.downstream#(2).relationIds;
assign otherRevision_single := otherRevision.life.retained->size() == 1;
assign otherRevision_partial := otherRevision.life.retained.incomplete;
assign otherRevision_direct := otherRevision.life.retained.direct;
assign otherRevision_unresolvedTargets := otherRevision.life.retained.unresolvedTargets;
assign otherRevision_unresolvedRelations := otherRevision.life.retained.unresolvedRelations;
assign otherRevision_effects := otherRevision.life.retained.downstream.effect;
assign otherRevision_nodes1 := otherRevision.life.retained.downstream#(1).nodes;
assign otherRevision_relationIds1 := otherRevision.life.retained.downstream#(1).relationIds;
assign emptyScope_single := emptyScope.life.retained->size() == 1;
assign emptyScope_partial := emptyScope.life.retained.incomplete;
assign emptyScope_direct := emptyScope.life.retained.direct;
assign emptyScope_unresolvedTargets := emptyScope.life.retained.unresolvedTargets;
assign emptyScope_unresolvedRelations := emptyScope.life.retained.unresolvedRelations;
assign emptyScope_effects := emptyScope.life.retained.downstream.effect;
assign unresolvedChange_single := unresolvedChange.life.retained->size() == 1;
assign unresolvedChange_partial := unresolvedChange.life.retained.incomplete;
assign unresolvedChange_direct := unresolvedChange.life.retained.direct;
assign unresolvedChange_unresolvedTargets := unresolvedChange.life.retained.unresolvedTargets;
assign unresolvedChange_unresolvedRelations := unresolvedChange.life.retained.unresolvedRelations;
assign unresolvedChange_effects := unresolvedChange.life.retained.downstream.effect;
assign original_single := original.life.retained->size() == 1;
assign original_partial := original.life.retained.incomplete;
assign original_direct := original.life.retained.direct;
assign original_unresolvedTargets := original.life.retained.unresolvedTargets;
assign original_unresolvedRelations := original.life.retained.unresolvedRelations;
assign original_effects := original.life.retained.downstream.effect;
assign original_nodes1 := original.life.retained.downstream#(1).nodes;
assign original_relationIds1 := original.life.retained.downstream#(1).relationIds;
assign original_nodes2 := original.life.retained.downstream#(2).nodes;
assign original_relationIds2 := original.life.retained.downstream#(2).relationIds;
assign clarified_single := clarified.life.retained->size() == 1;
assign clarified_partial := clarified.life.retained.incomplete;
assign clarified_direct := clarified.life.retained.direct;
assign clarified_unresolvedTargets := clarified.life.retained.unresolvedTargets;
assign clarified_unresolvedRelations := clarified.life.retained.unresolvedRelations;
assign clarified_effects := clarified.life.retained.downstream.effect;
assign clarified_nodes1 := clarified.life.retained.downstream#(1).nodes;
assign clarified_relationIds1 := clarified.life.retained.downstream#(1).relationIds;
assign clarified_nodes2 := clarified.life.retained.downstream#(2).nodes;
assign clarified_relationIds2 := clarified.life.retained.downstream#(2).relationIds;
assign clarified_nodes3 := clarified.life.retained.downstream#(3).nodes;
assign clarified_relationIds3 := clarified.life.retained.downstream#(3).relationIds;
} then done; } }