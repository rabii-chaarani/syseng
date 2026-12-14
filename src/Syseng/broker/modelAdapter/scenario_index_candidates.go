package modeladapter

func (m *scenarioAPIModel) indexScenarios() {
	for _, element := range m.elements {
		scenario, ok, err := m.scenarioForElement(element)
		if err != nil {
			for _, shortName := range scenarioShortNames(element) {
				m.projectionByName[shortName] = err
			}
			if element.QualifiedName != "" {
				m.projectionByQName[element.QualifiedName] = err
			}
			continue
		}
		if !ok {
			continue
		}
		m.scenariosByQName[scenario.identity] = append(m.scenariosByQName[scenario.identity], scenario)
		for _, shortName := range scenarioShortNames(element) {
			m.scenariosByName[shortName] = append(m.scenariosByName[shortName], scenario)
		}
	}
}
