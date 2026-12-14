package agentHostProfile

import (
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

func decodeEffectOutcomes(values []*string) (modelvalue.List[string], error) {
	if values == nil {
		return nil, errors.New("host observation report has no effect outcomes array")
	}
	outcomes := make(modelvalue.List[string], len(values))
	for index, value := range values {
		if value == nil {
			return nil, errors.New("host observation effect outcomes cannot contain null")
		}
		outcomes[index] = *value
	}
	return outcomes, nil
}
