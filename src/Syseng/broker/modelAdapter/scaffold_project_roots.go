package modeladapter

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func (p *scaffoldProjector) projectRoots(roots []apiElement) (modelvalue.List[contracts.ModelledComponent], error) {
	components := make(modelvalue.List[contracts.ModelledComponent], 0)
	for _, root := range roots {
		if err := p.appendComponent(root, nil, make(map[string]struct{}), &components); err != nil {
			return nil, err
		}
	}
	if err := validateScaffoldPaths(components); err != nil {
		return nil, err
	}
	sortScaffoldComponents(components)
	return components, nil
}
