package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func (p *sourceGenerationProjector) projectBody(definition apiElement, facts *sourceGenerationFacts, gaps []string) (*contracts.SourceExpression, []string) {
	resultID, err := p.declaredResultExpression(definition)
	if err != nil {
		return nil, appendUnique(gaps, err.Error())
	}
	switch len(definition.Output) {
	case 0:
		if resultID != "" {
			gaps = appendUnique(gaps, "declared result expression has no typed output")
		}
		return nil, gaps
	case 1:
		expression, err := p.outputExpression(definition.Output[0], resultID, facts)
		if err != nil {
			return nil, appendUnique(gaps, err.Error())
		}
		return expression, gaps
	default:
		return nil, p.recordMultipleOutputGaps(definition.Output, facts, gaps)
	}
}

func (p *sourceGenerationProjector) recordMultipleOutputGaps(outputs []apiReference, facts *sourceGenerationFacts, gaps []string) []string {
	for _, ref := range outputs {
		if _, err := p.outputExpression(ref, "", facts); err != nil {
			gaps = appendUnique(gaps, err.Error())
		}
	}
	return appendUnique(gaps, "multiple outputs cannot be represented by one source body")
}
