package optionalpins

import (
	"reflect"
	"testing"

	legacycontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution/contracts"
	contracts "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestUC07LegacyReviewTypeNamesRemainAssignable(t *testing.T) {
	var material legacycontracts.ReviewMaterial

	reply := contracts.DesignReviewReply{Material: &material}
	lifecycle := legacycontracts.CompletedReview{Material: &material}
	selected := legacycontracts.SelectedModelEvidence{Resolved: material}

	if reply.Material != lifecycle.Material {
		t.Fatal("design review and lifecycle material pointers differ")
	}
	materialType := reflect.TypeOf(reply.Material).Elem()
	selectedType := reflect.TypeOf(selected)
	if selectedType.PkgPath() != materialType.PkgPath() || selectedType.Name() != "SelectedModelEvidence" {
		t.Fatalf("selected evidence type = %v, material type = %v", selectedType, materialType)
	}
}
