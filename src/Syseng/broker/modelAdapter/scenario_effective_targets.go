package modeladapter

// A succession may retain the base feature identity after a selected action redefines it.
func (m *scenarioAPIModel) effectiveStartTargets(usages []apiReference) map[string]struct{} {
	targets := make(map[string]struct{})
	for _, usage := range usages {
		for id := usage.ID; id != ""; {
			if _, seen := targets[id]; seen {
				break
			}
			action, exists := m.byID[id]
			if !exists {
				break
			}
			targets[id] = struct{}{}
			id = action.Redefines.ID
		}
	}
	return targets
}
