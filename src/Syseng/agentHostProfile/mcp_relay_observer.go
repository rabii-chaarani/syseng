package agentHostProfile

import "context"

func (s *relayState) startObserver(ctx context.Context, id nativeIDKey, observer MCPToolCallObserver, call MCPToolCallObservation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	callCtx, cancel := context.WithCancelCause(ctx)
	if err := ctx.Err(); err != nil {
		cancel(err)
		return err
	}
	s.mu.Lock()
	s.observers[id] = cancel
	s.mu.Unlock()
	s.callbacks.Add(1)
	go func() {
		defer s.callbacks.Done()
		defer cancel(context.Canceled)
		defer s.forgetObserver(id)
		defer func() { _ = recover() }()
		if callCtx.Err() != nil {
			return
		}
		_ = observer(callCtx, call)
	}()
	return nil
}

func (s *relayState) forgetObserver(id nativeIDKey) {
	s.mu.Lock()
	delete(s.observers, id)
	s.mu.Unlock()
}

func (s *relayState) cancelAndWait() {
	s.mu.Lock()
	cancels := make([]context.CancelCauseFunc, 0, len(s.observers))
	for _, cancel := range s.observers {
		cancels = append(cancels, cancel)
	}
	s.observers = make(map[nativeIDKey]context.CancelCauseFunc)
	s.mu.Unlock()
	for _, cancel := range cancels {
		cancel(context.Canceled)
	}
	s.callbacks.Wait()
}
