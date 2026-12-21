package modeladapter

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func validateStructureRequest(ctx context.Context, call contracts.ModelEvidenceCall) error {
	if os.Getenv(artifactSetupFlag) != "1" {
		return errors.New("component structure inspection disabled by configuration")
	}
	if call.Exchange == nil || strings.TrimSpace(call.Exchange.InvocationId) == "" || strings.TrimSpace(call.Exchange.RequestId) == "" {
		return errors.New("component structure inspection requires a complete exchange")
	}
	if ctx.Err() != nil {
		return errors.New("component structure inspection was canceled")
	}
	return nil
}
