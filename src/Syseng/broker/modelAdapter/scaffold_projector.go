package modeladapter

import (
	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type scaffoldProjector struct {
	byID      map[string]apiElement
	libraryID map[string]struct{}
}

func scaffoldComponents(export modelAPIExport) (modelvalue.List[facts.ModelledComponent], error) {
	projector, err := newScaffoldProjector(export)
	if err != nil {
		return nil, err
	}
	roots, err := projector.roots()
	if err != nil {
		return nil, err
	}
	return projector.projectRoots(roots)
}

func (p *scaffoldProjector) projectRoots(roots []apiElement) (modelvalue.List[facts.ModelledComponent], error) {
	components := make(modelvalue.List[facts.ModelledComponent], 0)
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

func scaffoldLayoutFailure(err error) facts.ScaffoldSubmission {
	return facts.ScaffoldSubmission{LayoutDiagnostic: stringPointer(err.Error())}
}
