package modeladapter

import (
	"errors"
	"io/fs"
	"os"
)

func confinedSelectionOpenFailure(verifiedPath string, err error) (error, error) {
	var failure *os.PathError
	if errors.As(err, &failure) && errors.Is(failure.Err, fs.ErrPermission) {
		return &os.PathError{Op: "open", Path: verifiedPath, Err: failure.Err}, nil
	}
	return nil, err
}
