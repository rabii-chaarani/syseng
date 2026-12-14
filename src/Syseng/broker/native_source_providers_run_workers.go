package broker

import (
	"errors"
	"fmt"
)

func (run *nativeSourceProviderRun) start(name string, worker func() error) {
	done := make(chan nativeSourceWorkerExit, 1)
	run.workers = append(run.workers, done)
	go func() {
		err := worker()
		unexpected := run.ctx.Err() == nil
		if unexpected {
			err = providerStoppedUnexpectedly(name, err)
			run.cancel()
		}
		done <- nativeSourceWorkerExit{err: err, unexpected: unexpected}
	}()
}

func providerStoppedUnexpectedly(name string, err error) error {
	if err == nil {
		return fmt.Errorf("%s stopped before the source invocation completed", name)
	}
	return fmt.Errorf("%s stopped before the source invocation completed: %w", name, err)
}

func (run *nativeSourceProviderRun) stop() error {
	run.cancel()
	var failures []error
	for _, done := range run.workers {
		exit := <-done
		if exit.unexpected {
			failures = append(failures, exit.err)
		}
	}
	return errors.Join(failures...)
}
