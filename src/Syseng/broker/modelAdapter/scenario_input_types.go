package modeladapter

import "fmt"

var scenarioInputParsers = map[string]func(string) (any, error){
	"ScalarValues::String":  func(value string) (any, error) { return value, nil },
	"ScalarValues::Integer": parseScenarioInteger,
	"ScalarValues::Boolean": parseScenarioBoolean,
	"ScalarValues::Real":    parseScenarioReal,
}

func parseScenarioInputValue(typeName, value string) (any, error) {
	parser, ok := scenarioInputParsers[typeName]
	if !ok {
		return nil, fmt.Errorf("uses unsupported type %s", typeName)
	}
	return parser(value)
}
