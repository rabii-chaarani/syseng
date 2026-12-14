package modeladapter

func (m *scenarioAPIModel) prepareInputs(scenario apiElement, supplied []string) ([]preparedScenarioInput, string, error) {
	specs, err := m.inputSpecs(scenario)
	if err != nil {
		return nil, "", err
	}
	inputs, values, err := collectScenarioInputs(specs, supplied)
	if err != nil {
		return nil, "", err
	}
	for _, spec := range specs {
		count := len(values[spec.name])
		if count < spec.minimum && (count != 0 || !spec.hasDefault) {
			return nil, spec.name, nil
		}
	}
	return inputs, "", nil
}
