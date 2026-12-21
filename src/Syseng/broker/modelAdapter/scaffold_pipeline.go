package modeladapter

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func scaffoldComponents(export modelAPIExport) (modelvalue.List[contracts.ModelledComponent], error) {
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
