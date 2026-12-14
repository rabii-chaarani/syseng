package gateway

import (
	"context"

	gatewaycontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func assessSourceAttempt(ctx context.Context, conditions gatewaycontracts.AttemptConditions) (string, error) {
	attempt, err := modelvalue.FromGo(conditions)
	if err != nil {
		return "", err
	}
	return runSourceDecision(ctx, "SysengUC15Admission::AssessAttempt", "decision", modelvalue.Slots{"attempt": attempt})
}

func checkSourcePublication(ctx context.Context, passed, current gatewaycontracts.AttemptConditions) (string, error) {
	original, err := modelvalue.FromGo(passed)
	if err != nil {
		return "", err
	}
	effect, err := modelvalue.FromGo(gatewaycontracts.ProposedEffect{Current: current, IndependentRulesPermit: true})
	if err != nil {
		return "", err
	}
	return runSourceDecision(ctx, "SysengUC15Effect::CheckEffect", "outcome", modelvalue.Slots{"passed": original, "effect": effect})
}

func runSourceDecision(ctx context.Context, action, output string, slots modelvalue.Slots) (string, error) {
	program, err := boundProgram(nil)
	if err != nil {
		return "", err
	}
	result, err := program.Run(ctx, action, slots, nil)
	if err != nil {
		return "", err
	}
	return modelvalue.ToGo[string](result.Slots[output], nil)
}
