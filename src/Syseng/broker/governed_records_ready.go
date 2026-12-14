package broker

import "context"

func waitForProjectRecords(ctx context.Context, cancel context.CancelFunc, ready <-chan struct{}, done <-chan error) error {
	select {
	case <-ready:
		if err := ctx.Err(); err != nil {
			cancel()
			<-done
			return err
		}
		return nil
	case startupErr := <-done:
		if err := ctx.Err(); err != nil {
			return err
		}
		return startupErr
	case <-ctx.Done():
		cancel()
		<-done
		return ctx.Err()
	}
}
