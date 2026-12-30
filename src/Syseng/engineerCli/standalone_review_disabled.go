//go:build !darwin || !arm64 || !cgo

package engineerCli

import (
	"context"
	"errors"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const StandaloneReviewerChildMode = "standalone-design-review-child"

func ReviewStandalone(context.Context, string, string, string, string, []bc.SourceFile) (string, error) {
	return "", errors.New("standalone design review is unavailable on this platform")
}

func RunStandaloneReviewerChild() error {
	return errors.New("standalone design review is unavailable on this platform")
}
