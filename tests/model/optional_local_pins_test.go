package optionalpins

import (
	"encoding/json"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/lifecycle"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func TestOperationAttemptAcceptsEmptyOptionalEffectProposal(t *testing.T) {
	_, err := gateway.NewOperationAttempt(modelvalue.Slots{
		"proposedEffects": modelvalue.Sequence{},
	}, nil)
	if err != nil {
		t.Fatalf("empty optional effect proposal rejected: %v", err)
	}
}

func TestOperationAttemptAcceptsAbsentOptionalEffectProposal(t *testing.T) {
	admission, err := modelvalue.FromGo(contracts.AttemptConditions{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = gateway.NewOperationAttempt(modelvalue.Slots{"admission": admission}, nil)
	if err != nil {
		t.Fatalf("absent optional effect proposal rejected: %v", err)
	}
}

func TestOperationAttemptKeepsRequiredAdmissionControl(t *testing.T) {
	_, err := gateway.NewOperationAttempt(modelvalue.Slots{
		"admission": modelvalue.Sequence{},
	}, nil)
	if err == nil {
		t.Fatal("accepted an empty value for the required admission slot")
	}
}

func TestOperationAttemptTableMarksOnlyZeroLowerBoundOptional(t *testing.T) {
	var table struct {
		Attributes []struct {
			Name     string `json:"name"`
			Optional bool   `json:"optional"`
		} `json:"attributes"`
	}
	if err := json.Unmarshal([]byte(lifecycle.TableLifecycleOperationAttempt), &table); err != nil {
		t.Fatal(err)
	}
	attributes := make(map[string]bool, len(table.Attributes))
	for _, attribute := range table.Attributes {
		attributes[attribute.Name] = attribute.Optional
	}
	if !attributes["proposedEffects"] {
		t.Fatal("proposedEffects must preserve its zero lower bound")
	}
	if attributes["admission"] {
		t.Fatal("required admission slot became optional")
	}
}
