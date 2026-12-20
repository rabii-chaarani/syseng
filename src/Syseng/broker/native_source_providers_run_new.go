package broker

import (
	"context"
	"errors"
)

func newNativeSourceProviderRun(parent context.Context) (*nativeSourceProviderRun, error) {
	if parent == nil {
		return nil, errors.New("native source provider requires a context")
	}
	ctx, cancel := context.WithCancel(parent)
	return &nativeSourceProviderRun{ctx: ctx, cancel: cancel}, nil
}
