package modeladapter

type resolvedScenario struct {
	identity string
	action   apiElement
}

func (m *scenarioAPIModel) scenarioProjectionError(key string) error {
	if err := m.projectionByQName[key]; err != nil {
		return err
	}
	if len(m.scenariosByQName[key]) > 0 {
		return nil
	}
	return m.projectionByName[key]
}

func (m *scenarioAPIModel) resolveScenario(key string) (resolvedScenario, bool, bool) {
	if key == "" {
		return resolvedScenario{}, false, false
	}
	if matches := m.scenariosByQName[key]; len(matches) > 0 {
		return uniqueScenario(matches)
	}
	return uniqueScenario(m.scenariosByName[key])
}

func uniqueScenario(matches []resolvedScenario) (resolvedScenario, bool, bool) {
	if len(matches) == 1 {
		return matches[0], true, false
	}
	return resolvedScenario{}, false, len(matches) > 1
}
