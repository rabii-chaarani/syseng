package modeladapter

import "errors"

func (p *sourceGenerationProjector) inputPinValue(pinID string, facts *sourceGenerationFacts) (string, error) {
	pin, err := p.factElement(pinID, facts)
	if err != nil {
		return "", err
	}
	id, err := p.featureValue(pin)
	if err != nil {
		return "", err
	}
	if id == "" {
		return "", errors.New("input pin has no owned FeatureValue")
	}
	return id, nil
}

func (p *sourceGenerationProjector) invocationPinArgument(pin, declared apiReference, facts *sourceGenerationFacts) (apiElement, error) {
	id, err := p.inputPinValue(pin.ID, facts)
	if err != nil {
		return apiElement{}, err
	}
	argument, err := p.factElement(id, facts)
	if err != nil {
		return apiElement{}, err
	}
	if id != declared.ID || argument.Owner.ID != pin.ID {
		return apiElement{}, errors.New("argument does not match the owned input-pin value")
	}
	return argument, nil
}
