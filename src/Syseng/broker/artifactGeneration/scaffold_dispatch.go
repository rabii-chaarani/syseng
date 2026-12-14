package artifactgeneration

import (
	"context"
	"errors"

	ports "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (evidence ScaffoldEvidence) receive(ctx context.Context, port ports.WorkflowDispatchPort) error {
	if ctx == nil || port.Dispatch == nil || port.Staged == nil {
		return errors.New("UC04 requires context and a complete dispatch port")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case dispatch, open := <-port.Dispatch:
		if !open {
			return errors.New("UC04 dispatch closed")
		}
		return evidence.validate(dispatch)
	}
}
