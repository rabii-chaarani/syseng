package modeladapter

import "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

func hasProjectedBody(unit *contracts.SourceGenerationUnit) bool {
	if unit == nil {
		return false
	}
	for _, declaration := range unit.Declarations {
		if declaration.Body != nil {
			return true
		}
	}
	return false
}
