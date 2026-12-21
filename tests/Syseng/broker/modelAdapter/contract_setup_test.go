package modeladapter_test

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	modeladapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
)

func TestInspectContractsAcceptsExplicitlyAbstractDeclaration(t *testing.T) {
	root, scope, exchange, result := runInspectContracts(t, map[string]string{
		"model/contracts.sysml": `package Api {
    abstract calc def Bounds {
        in attribute low : ScalarValues::Real;
        in attribute high : ScalarValues::Real;
        return attribute valid : ScalarValues::Boolean;
    }
}
`,
	}, "1")
	selection := contracts.BoundModelSelection{Scope: scope, ModelEntry: "model/contracts.sysml"}
	if result.Scope != scope || result.Exchange == nil || *result.Exchange != exchange || result.Exchange == &exchange {
		t.Fatalf("contract inspection did not preserve the exact scoped exchange: %+v", result)
	}
	if result.Blocker != nil || result.SourceGenerationReadFailure != nil || result.SourceGeneration == nil {
		t.Fatalf("explicit abstract signature was not accepted: blocker=%v readFailure=%+v receipt=%+v", result.Blocker, result.SourceGenerationReadFailure, result.SourceGeneration)
	}
	receipt := result.SourceGeneration
	if receipt.Selection != selection || len(receipt.Units) != 1 {
		t.Fatalf("contract receipt selection/units = %+v, want selection %+v and one unit", receipt, selection)
	}
	unit := receipt.Units[0]
	if unit.QualifiedName != "Api::Bounds" || len(unit.Gaps) != 0 || len(unit.Declarations) != 1 {
		t.Fatalf("abstract contract unit = %+v, want Api::Bounds with one declaration and no gaps", unit)
	}
	declaration := unit.Declarations[0]
	if declaration.QualifiedName != "Api::Bounds" || declaration.Kind != "CalculationDefinition" || declaration.Body != nil {
		t.Fatalf("abstract signature = %+v, want a body-free Api::Bounds calculation declaration", declaration)
	}
	if got := uc05SourceGenerationSnapshotID(t, root); got != scope.SnapshotId {
		t.Fatalf("contract inspection changed the immutable fixture: snapshot %s became %s", scope.SnapshotId, got)
	}
}

func TestInspectContractsRejectsNonDeclarationEvidenceAsReceipt(t *testing.T) {
	tests := []struct {
		name     string
		files    map[string]string
		unit     string
		gap      string
		allUnits []string
	}{
		{
			name: "bodyless non-abstract calculation",
			files: map[string]string{"model/contracts.sysml": `package Api {
    calc def Pending {
        in attribute input : ScalarValues::Boolean;
        return attribute result : ScalarValues::Boolean;
    }
}
`},
			unit: "Api::Pending", gap: "not explicitly abstract", allUnits: []string{"Api::Pending"},
		},
		{
			name: "behavior-bearing dependency",
			files: map[string]string{
				"model/contracts.sysml": `package Api {
    abstract calc def Bounds {
        in attribute low : ScalarValues::Real;
        return attribute valid : ScalarValues::Boolean;
    }
    dependency NeedsReady from Bounds to Impl::Ready;
}
`,
				"model/impl.sysml": `package Impl {
    calc def Ready {
        in attribute input : ScalarValues::Boolean;
        return attribute result : ScalarValues::Boolean = input;
    }
}
`,
			},
			unit: "Impl::Ready", gap: "not explicitly abstract", allUnits: []string{"Api::Bounds", "Impl::Ready"},
		},
		{
			name: "imperative main action",
			files: map[string]string{"model/contracts.sysml": `package Api {
    action def main {
    }
}
`},
			unit: "Api::main", gap: "imperative", allUnits: []string{"Api::main"},
		},
		{
			name: "unsupported part usage",
			files: map[string]string{"model/contracts.sysml": `package Api {
    abstract part def System {
        part unit : Unit;
    }
    abstract part def Unit {
    }
}
`},
			unit: "Api::System::unit", gap: "not a supported declaration definition", allUnits: []string{"Api::System", "Api::System::unit", "Api::Unit"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, scope, _, result := runInspectContracts(t, test.files, "1")
			if result.Scope != scope || result.Blocker != nil || result.SourceGenerationReadFailure != nil || result.SourceGeneration == nil {
				t.Fatalf("incompatible model scope did not return a typed receipt: blocker=%v readFailure=%+v receipt=%+v", result.Blocker, result.SourceGenerationReadFailure, result.SourceGeneration)
			}
			units := result.SourceGeneration.Units
			if len(units) != len(test.allUnits) {
				t.Fatalf("receipt unit count = %d, want %d: %+v", len(units), len(test.allUnits), units)
			}
			for index, wantName := range test.allUnits {
				if units[index].QualifiedName != wantName {
					t.Fatalf("receipt unit %d = %q, want %q; units=%+v", index, units[index].QualifiedName, wantName, units)
				}
				if len(units[index].Declarations) != 0 {
					t.Fatalf("incompatible scope leaked declarations from %s: %+v", wantName, units[index].Declarations)
				}
			}
			for _, unit := range units {
				if unit.QualifiedName == test.unit && !containsString(unit.Gaps, test.gap) {
					t.Fatalf("%s gaps = %v, want cause containing %q", unit.QualifiedName, unit.Gaps, test.gap)
				}
			}
		})
	}
}

func TestInspectContractsRequiresArtifactSetupFlag(t *testing.T) {
	_, _, _, result := runInspectContracts(t, map[string]string{}, "")
	if result.Blocker == nil || *result.Blocker == "" || result.SourceGeneration != nil || result.SourceGenerationReadFailure != nil {
		t.Fatalf("disabled setup returned evidence: %+v", result)
	}
}

func TestInspectContractsTurnsVerifiedSyntaxFailureIntoGapReceipt(t *testing.T) {
	_, scope, _, result := runInspectContracts(t, map[string]string{
		"model/contracts.sysml": "package Bad {\n",
	}, "1")
	if result.Scope != scope || result.Blocker != nil || result.SourceGenerationReadFailure != nil || result.SourceGeneration == nil {
		t.Fatalf("readable syntax failure did not return a scoped receipt: blocker=%v readFailure=%+v receipt=%+v", result.Blocker, result.SourceGenerationReadFailure, result.SourceGeneration)
	}
	if len(result.SourceGeneration.Units) != 1 {
		t.Fatalf("syntax failure unit count = %d, want one named gap unit: %+v", len(result.SourceGeneration.Units), result.SourceGeneration.Units)
	}
	unit := result.SourceGeneration.Units[0]
	if unit.QualifiedName != "model/contracts.sysml" || len(unit.Declarations) != 0 ||
		!containsString(unit.Gaps, "syntax is invalid") || !containsString(unit.Gaps, "expected '}'") {
		t.Fatalf("syntax failure receipt = %+v, want the entry named with a specific syntax gap", unit)
	}
}

func TestInspectContractsSuppressesDeclarationsForUnopenedBehaviorAndInputs(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		unit  string
		gap   string
	}{
		{
			name: "unrelated action in selected model source tree",
			files: map[string]string{
				"model/contracts.sysml": `package Api {
    abstract calc def Bounds {
        in attribute low : ScalarValues::Real;
        return attribute valid : ScalarValues::Boolean;
    }
}
`,
				"model/other.sysml": `package Other {
    action def main {
    }
}
`,
			},
			unit: "Other::main", gap: "imperative",
		},
		{
			name: "abstract signature with an executable output expression",
			files: map[string]string{"model/contracts.sysml": `package Api {
    abstract calc def Bounds {
        in attribute low : ScalarValues::Real;
        return attribute valid : ScalarValues::Boolean = low > 0;
    }
}
`},
			unit: "Api::Bounds", gap: "unprojected executable or behavior-bearing evidence",
		},
		{
			name: "abstract signature with an input default value",
			files: map[string]string{"model/contracts.sysml": `package Api {
    abstract calc def Bounds {
        in attribute low : ScalarValues::Real = 1.0;
        return attribute valid : ScalarValues::Boolean;
    }
}
`},
			unit: "Api::Bounds", gap: "unprojected executable or behavior-bearing evidence",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, scope, _, result := runInspectContracts(t, test.files, "1")
			if result.Scope != scope || result.Blocker != nil || result.SourceGenerationReadFailure != nil || result.SourceGeneration == nil {
				t.Fatalf("incompatible model input did not return a scoped receipt: blocker=%v readFailure=%+v receipt=%+v", result.Blocker, result.SourceGenerationReadFailure, result.SourceGeneration)
			}
			for _, unit := range result.SourceGeneration.Units {
				if len(unit.Declarations) != 0 {
					t.Fatalf("incompatible scope leaked declarations from %s: %+v", unit.QualifiedName, unit.Declarations)
				}
				if unit.QualifiedName == test.unit && !containsString(unit.Gaps, test.gap) {
					t.Fatalf("%s gaps = %v, want cause containing %q", unit.QualifiedName, unit.Gaps, test.gap)
				}
			}
		})
	}
}

func runInspectContracts(t *testing.T, files map[string]string, enabled string) (string, contracts.EvidenceScope, contracts.EvidenceExchange, contracts.ModelEvidenceResult) {
	t.Setenv("SYSENG_ENABLE_MACOS_WORKER", "1")
	t.Helper()
	t.Setenv("SYSENG_ENABLE_ARTIFACT_SETUP", enabled)
	sysml, err := exec.LookPath("sysml")
	if err != nil {
		t.Fatalf("find pinned OpenSysML CLI: %v", err)
	}
	root := writeEvidenceFixture(t, files)
	scope := contracts.EvidenceScope{ProjectId: "artifact-setup-contracts", SnapshotId: uc05SourceGenerationSnapshotID(t, root)}
	exchange := contracts.EvidenceExchange{InvocationId: "artifact-setup-contracts", RequestId: "abstract-signature"}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	result := (modeladapter.Adapter{SysML: sysml, Scope: scope, SnapshotRoot: root}).InspectContracts(ctx, contracts.ModelEvidenceCall{
		Scope: scope, ModelEntry: "model/contracts.sysml", Operation: contracts.ModelEvidenceOperationInspectSourceGeneration, Exchange: &exchange,
	})
	return root, scope, exchange, result
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if strings.Contains(value, target) {
			return true
		}
	}
	return false
}

func TestInspectContractsPackageBehavior(t *testing.T) {
	const signature = `package Api { abstract calc def Bounds { return attribute ok : ScalarValues::Boolean; } }`
	const behavior = `package Events { action work { action inner; } }`
	for _, sameFile := range []bool{true, false} {
		files := map[string]string{"model/contracts.sysml": signature}
		if sameFile {
			files["model/contracts.sysml"] += behavior
		} else {
			files["model/events.sysml"] = behavior
		}
		_, _, _, result := runInspectContracts(t, files, "1")
		if result.SourceGeneration == nil {
			t.Fatalf("missing named gap: %+v", result)
		}
		named := false
		for _, unit := range result.SourceGeneration.Units {
			if len(unit.Declarations) > 0 {
				t.Errorf("same file %v: action scope leaked %s", sameFile, unit.QualifiedName)
			}
			if unit.QualifiedName == "Events::work" && containsString(unit.Gaps, "imperative") {
				named = true
			}
		}
		if !named {
			t.Errorf("missing qualified action diagnostic: %+v", result.SourceGeneration)
		}
	}
}
