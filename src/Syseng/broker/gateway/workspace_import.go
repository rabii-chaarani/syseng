package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"os"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	adapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelAdapter"
)

// ImportWorkspaceModel resolves a private snapshot. It never publishes a
// design revision or changes the project's approval state.
func ImportWorkspaceModel(ctx context.Context, files []bc.SourceFile) ([]json.RawMessage, error) {
	if os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" {
		return nil, errors.New("workspace disabled")
	}
	return (adapter.Adapter{SysML: "sysml"}).ViewSources(ctx, files)
}
