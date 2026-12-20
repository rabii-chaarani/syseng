package verification_test

import (
	"slices"
	"strings"
	"testing"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func TestUC05PortableOwnerRejectsDuplicateProjectedNames(t *testing.T) {
	colliding := uc05ScriptBooleanUnit("logic", "ready")
	literal := "true"
	decl := &colliding.Declarations[0]
	decl.Inputs = nil
	decl.Body = &brokercontracts.SourceExpression{
		Form:         brokercontracts.SourceExpressionFormLiteral,
		Value:        &literal,
		TypeIdentity: "ScalarValues::Boolean",
	}
	grouped := *decl
	grouped.QualifiedName += "::ready"
	colliding.Declarations = append(colliding.Declarations, grouped)
	independent := uc05ScriptBooleanUnit("logic", "available")
	independent.Declarations[0].Inputs = nil
	independent.Declarations[0].Body = decl.Body

	for _, language := range []string{"Rust", "TypeScript", "JavaScript"} {
		t.Run(language, func(t *testing.T) {
			reply, _ := uc05RunValidOwner(t, "projected-name-"+language, language,
				[]brokercontracts.SourceGenerationUnit{colliding, independent}, nil)
			if !reply.Incomplete || !slices.Equal(reply.AffectedParts, []string{colliding.QualifiedName}) || len(reply.Files) == 0 {
				t.Fatalf("duplicate projected name did not isolate the affected unit: %#v", reply)
			}
			for _, artifact := range reply.Files {
				if !strings.HasPrefix(artifact.Path, "feature_gate/logic/available.") {
					t.Fatalf("duplicate name escaped into %s", artifact.Path)
				}
			}
		})
	}
}
