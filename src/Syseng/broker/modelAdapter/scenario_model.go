package modeladapter

import "context"

type scenarioAPIModel struct {
	elements          []apiElement
	byID              map[string]apiElement
	typeNames         map[string]string
	scenariosByName   map[string][]resolvedScenario
	scenariosByQName  map[string][]resolvedScenario
	projectionByName  map[string]error
	projectionByQName map[string]error
}

func (a *Adapter) openScenarioModel(ctx context.Context, root, entry string) (*scenarioAPIModel, error) {
	sources, err := modelSources(root, entry)
	if err != nil {
		return nil, err
	}
	export, err := a.openModelAPIWithSources(ctx, root, sources)
	if err != nil {
		return nil, err
	}
	return newScenarioAPIModel(export)
}
