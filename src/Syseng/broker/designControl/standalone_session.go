package designcontrol

import (
	"context"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// StandaloneFinal receives only enrolled inputs and protected broker callbacks.
type StandaloneFinal struct {
	Settings      api.ApprovalSettings
	Reviewer      api.AuthenticatedCaller
	Qualification st.Qualification
	History       []st.Revision
	Current       st.Checkpoint
	Check         func(context.Context, []bc.SourceFile, bool) ([]map[string]string, error)
	Prompt        func(context.Context, string, string, string, string, []bc.SourceFile) (string, error)
	Save          func(st.Checkpoint, st.Checkpoint) error
}
