package gateway

import "context"

func (gateway *OperationGateway) acquireAdmission(ctx context.Context) error {
	gateway.admissionOnce.Do(func() { gateway.admission = make(chan struct{}, 1) })
	select {
	case <-ctx.Done():
		return ctx.Err()
	case gateway.admission <- struct{}{}:
		return nil
	}
}

func (gateway *OperationGateway) releaseAdmission() {
	<-gateway.admission
}
