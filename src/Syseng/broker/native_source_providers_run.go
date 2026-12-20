package broker

import "context"

type nativeSourceProviderRun struct {
	ctx     context.Context
	cancel  context.CancelFunc
	workers []<-chan nativeSourceWorkerExit
}

type nativeSourceWorkerExit struct {
	err        error
	unexpected bool
}
