package modeladapter

func (s *scenarioAdapterState) selection(invocation string) (resolvedScenarioModel, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	selection, ok := s.selections[invocation]
	return selection, ok
}

func (s *scenarioAdapterState) storeSelection(invocation string, selection resolvedScenarioModel) (resolvedScenarioModel, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	previous, exists := s.selections[invocation]
	if !exists {
		s.selections[invocation] = selection
	}
	return previous, exists
}
