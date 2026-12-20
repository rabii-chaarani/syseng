package verification_test

import "testing"

func TestUC05SourceGenerationOwnerPreservesExactPublicationText(t *testing.T) {
	const prefix = "owner-text-"
	t.Run("reject invalid UTF-8", func(t *testing.T) {
		dispatch, _ := uc05SelectionReadFailureDispatch(prefix+"\xff", "Go")
		ports := newUC05OwnerPorts()
		ports.dispatch <- dispatch
		allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
		if err := uc05Receive(t, startUC05Owner(t.Context(), ports, allocator)); err == nil {
			t.Fatal("owner accepted an invocation with invalid UTF-8")
		}
		if len(ports.staged) != 0 {
			t.Fatal("owner staged a result for an invalid publication identity")
		}
	})
	t.Run("accept a literal replacement character", func(t *testing.T) {
		dispatch, _ := uc05SelectionReadFailureDispatch(prefix+"\uFFFD", "Go")
		ports := newUC05OwnerPorts()
		ports.dispatch <- dispatch
		allocator := &uc05ExchangeAllocator{invocationID: dispatch.InvocationId}
		if err := uc05Receive(t, startUC05Owner(t.Context(), ports, allocator)); err != nil {
			t.Fatalf("owner rejected valid Unicode text: %v", err)
		}
		assertUC05Publication(t, dispatch.InvocationId, uc05Receive(t, ports.staged))
	})
}
