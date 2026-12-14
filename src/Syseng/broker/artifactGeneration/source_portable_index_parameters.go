package artifactgeneration

import brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func sourcePortableParameters(evidence []brokercontracts.SourceParameter, seen map[string]struct{}) ([]sourcePortableParameter, bool) {
	parameters := make([]sourcePortableParameter, 0, len(evidence))
	for _, input := range evidence {
		if !sourcePortableResolvedType(input.TypeIdentity) || !sourcePortableIdentifier(input.Name) || input.Lower != 1 || input.Upper == nil || *input.Upper != 1 {
			return nil, false
		}
		if _, duplicate := seen[input.Name]; duplicate {
			return nil, false
		}
		seen[input.Name] = struct{}{}
		parameters = append(parameters, sourcePortableParameter{name: input.Name, typeIdentity: input.TypeIdentity})
	}
	return parameters, true
}
