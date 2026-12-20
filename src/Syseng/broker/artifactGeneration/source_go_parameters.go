package artifactgeneration

import (
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func sourceGoParameters(evidence []brokercontracts.SourceParameter, seen map[string]struct{}) ([]sourceGoParameter, bool) {
	parameters := make([]sourceGoParameter, 0, len(evidence))
	for _, input := range evidence {
		parameter, ok := sourceGoParameterFrom(input)
		if !ok {
			return nil, false
		}
		if _, duplicate := seen[parameter.name]; duplicate {
			return nil, false
		}
		seen[parameter.name] = struct{}{}
		parameters = append(parameters, parameter)
	}
	return parameters, true
}
