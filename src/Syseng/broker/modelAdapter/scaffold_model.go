package modeladapter

import (
	"context"
	"fmt"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
)

func (a Adapter) projectScaffold(ctx context.Context, root, entry string) (facts.ScaffoldSubmission, error) {
	export, err := a.openModelAPI(ctx, root, entry)
	if err != nil {
		if ctx.Err() != nil {
			return facts.ScaffoldSubmission{}, ctx.Err()
		}
		return scaffoldReadFailure(err), nil
	}
	if err := ctx.Err(); err != nil {
		return facts.ScaffoldSubmission{}, err
	}
	components, err := scaffoldComponents(export)
	if err != nil {
		return scaffoldLayoutFailure(err), nil
	}
	if err := ctx.Err(); err != nil {
		return facts.ScaffoldSubmission{}, err
	}
	return facts.ScaffoldSubmission{Components: components}, nil
}

func scaffoldReadFailure(err error) facts.ScaffoldSubmission {
	return facts.ScaffoldSubmission{ReadDiagnostic: stringPointer(fmt.Sprintf("read bound model entry: %v", err))}
}
