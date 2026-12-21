package designcontrol

import (
	"strings"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestOpeningActivation(t *testing.T) {
	problem := "Inspect alarms"
	d := bc.WorkflowDispatch{InvocationId: "owner", Request: api.DesignCall{ProblemInput: &api.DesignInput{Text: &problem, SupportingMaterialReferences: []string{}}}}
	for _, flag := range []string{"", "true", "1"} {
		t.Setenv("SYSENG_ENABLE_GUIDED_DESIGN", flag)
		staged, _, err := OpeningDesign(t.Context(), d)
		if err != nil {
			t.Fatal(err)
		}
		reason := staged.Reply.(api.DesignReply).Reason
		if strings.Contains(reason, "context") != (flag == "1") {
			t.Errorf("flag %q: %s", flag, reason)
		}
	}
}
