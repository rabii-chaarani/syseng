package broker

import (
	"context"
	"errors"
	"os"

	evidence "github.com/rabii-chaarani/syseng/src/Syseng/broker/codeEvidence"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	review "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution"
)

// ReviewEvidenceOwner enrolls a workflow on a broker-controlled dispatch port.
// UC08 and UC10 retain their dedicated, admission-bound execution handlers.
func ReviewEvidenceOwner(uc string) func(context.Context, bc.WorkflowDispatchPort) error {
	if os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") != "1" {
		return nil
	}
	var run func(context.Context, bc.WorkflowDispatchPort) error
	switch uc {
	case "UC06":
		run = evidence.Run
	case "UC07":
		run = review.RunReviewOwner
	case "UC09":
		run = evidence.RunTraceOwner
	case "UC11":
		run = evidence.RunTestSelectionOwner
	case "UC12":
		run = evidence.RunImpactOwner
	case "UC13":
		run = evidence.RunLocateEditTargetsOwner
	case "UC14":
		run = evidence.RunExaminationOwner
	default:
		return nil
	}
	return func(ctx context.Context, p bc.WorkflowDispatchPort) error {
		if ctx == nil || os.Getenv("SYSENG_ENABLE_REVIEW_EVIDENCE") != "1" {
			return errors.New("review evidence disabled")
		}
		return run(ctx, p)
	}
}
