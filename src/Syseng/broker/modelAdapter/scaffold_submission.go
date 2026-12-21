package modeladapter

import (
	"context"
	"errors"
	"os"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const artifactSetupFlag = "SYSENG_ENABLE_ARTIFACT_SETUP"

// ScaffoldSubmission reads the selected immutable model and projects named,
// composite PartUsage containment into the UC04 owner contract. It stages facts
// only; it never creates or applies repository directories.
func (a Adapter) ScaffoldSubmission(ctx context.Context, selected bc.BoundModelSelection) (facts.ScaffoldSubmission, error) {
	if err := scaffoldRequestContext(ctx); err != nil {
		return facts.ScaffoldSubmission{}, err
	}
	root, entry, err := a.scaffoldEntry(selected)
	if err != nil {
		return facts.ScaffoldSubmission{}, err
	}
	if err := readScaffoldEntry(root, entry); err != nil {
		return scaffoldReadFailure(err), nil
	}
	return a.projectScaffold(ctx, root, entry)
}

func scaffoldRequestContext(ctx context.Context) error {
	if os.Getenv(artifactSetupFlag) != "1" {
		return errors.New("artifact setup is disabled by configuration")
	}
	if ctx == nil {
		return errors.New("scaffold submission requires a context")
	}
	return ctx.Err()
}
