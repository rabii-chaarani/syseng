package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestTraceLinks(t *testing.T) {
	reference := func(id string) node { return node{"@id": id} }
	named := func(id, kind string) node {
		return node{"@id": id, "@type": kind, "declaredName": id, "sysx:sourceLine": 1}
	}
	link := func(id, from, to string) node {
		return node{"@id": id, "@type": "Dependency", "client": []any{reference(from)}, "supplier": []any{reference(to)}}
	}
	satisfaction := node{"@id": "satisfy", "@type": "SatisfyRequirementUsage", "owner": reference("system"), "isNegated": false, "type": []any{reference("req")}}
	verification := node{"@id": "verify", "@type": "RequirementVerificationMembership", "owner": reference("nested"), "memberElement": reference("claim")}
	graph := []node{named("need", "ConcernUsage"), named("use", "UseCaseDefinition"), named("req", "RequirementUsage"), named("system", "PartDefinition"), named("case", "VerificationCaseUsage"),
		link("require", "req", "use"), link("origin", "use", "need"),
		{"@id": "nested", "@type": "Namespace", "owner": reference("case")},
		{"@id": "claim", "@type": "RequirementUsage", "owningMembership": reference("verify"), "ownedReferenceSubsetting": reference("subset"), "sysx:sourceLine": 1},
		{"@id": "subset", "@type": "ReferenceSubsetting", "referencedFeature": reference("req")},
		{"@id": "subject", "@type": "SubjectMembership"}, satisfaction, verification}
	run := func(status int, want string) {
		t.Helper()
		var out bytes.Buffer
		a := audit{Graph: graph, Rows: []node{}, Output: &out}
		got, err := a.check()
		if err != nil || got != status || !strings.Contains(out.String(), want) {
			t.Fatalf("%d %v %s", got, err, out.String())
		}
	}
	run(0, "Requirements linked to verification: 1/1")
	satisfaction["isNegated"] = true
	run(1, "req has no positive satisfaction link.")
	satisfaction["isNegated"] = false
	satisfaction["ownedMembership"] = []any{reference("subject")}
	run(1, "req has no positive satisfaction link.")
	satisfaction["subject"] = reference("system")
	run(0, "Use cases linked to needs: 1/1")
	verification["owner"] = reference("system")
	run(1, "case has no verified requirement.")
}
