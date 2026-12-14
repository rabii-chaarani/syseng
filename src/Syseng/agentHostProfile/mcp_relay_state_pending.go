package agentHostProfile

import "fmt"

func (s *relayState) addPending(id nativeIDKey) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.used[id]; exists {
		return fmt.Errorf("host reused JSON-RPC request ID %v", id)
	}
	s.used[id] = struct{}{}
	s.pending[id] = struct{}{}
	return nil
}

func (s *relayState) resolve(id nativeIDKey) { s.retirePending(id) }

func (s *relayState) hasPending() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.pending) != 0
}

func (s *relayState) retirePending(id nativeIDKey) {
	s.mu.Lock()
	if _, exists := s.pending[id]; exists {
		delete(s.pending, id)
		s.notifyLocked()
	}
	s.mu.Unlock()
}

func (s *relayState) notifyLocked() {
	close(s.changed)
	s.changed = make(chan struct{})
}
