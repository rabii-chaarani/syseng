package modeladapter

import (
	"fmt"

	facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func (p *scaffoldProjector) appendComponent(usage apiElement, owners modelvalue.List[string], active map[string]struct{}, result *modelvalue.List[facts.ModelledComponent]) error {
	if _, found := active[usage.ID]; found {
		return fmt.Errorf("recursive PartUsage containment at %q is indeterminate", usage.QualifiedName)
	}
	if err := validateScaffoldUsage(usage); err != nil {
		return err
	}
	*result = append(*result, facts.ModelledComponent{
		ComponentName:    usage.Name,
		OwningComponents: append(modelvalue.List[string](nil), owners...),
	})
	active[usage.ID] = struct{}{}
	defer delete(active, usage.ID)
	children, err := p.children(usage)
	if err != nil {
		return err
	}
	return p.appendChildren(children, append(append(modelvalue.List[string](nil), owners...), usage.Name), active, result)
}

func (p *scaffoldProjector) appendChildren(children []apiElement, owners modelvalue.List[string], active map[string]struct{}, result *modelvalue.List[facts.ModelledComponent]) error {
	for _, child := range children {
		if err := p.appendComponent(child, owners, active, result); err != nil {
			return err
		}
	}
	return nil
}
