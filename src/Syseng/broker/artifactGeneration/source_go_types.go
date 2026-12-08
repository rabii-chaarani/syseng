package artifactgeneration

import (
	"go/ast"
	"go/token"
	"go/types"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type sourceGoPlan struct {
	units   []*sourceGoUnit
	symbols map[string]*sourceGoDeclaration
}

type sourceGoUnit struct {
	evidence     brokercontracts.SourceGenerationUnit
	path         string
	directory    string
	packageName  string
	declarations []*sourceGoDeclaration
	imports      map[string]string
	missing      []string
	blocked      bool
	complete     bool
	modelGap     bool
}

type sourceGoDeclaration struct {
	evidence             brokercontracts.SourceDeclaration
	unit                 *sourceGoUnit
	name                 string
	inputs               []sourceGoParameter
	output               *sourceGoParameter
	body                 ast.Expr
	refs                 map[string]*sourceGoDeclaration
	bodyReady            bool
	missingDefinition    bool
	dependencyBlocked    bool
	dependencyIncomplete bool
}

type sourceGoParameter struct {
	name         string
	typeIdentity string
	goType       string
}

type sourceGoModuleIdentity struct {
	root       string
	module     string
	importPath string
	gap        string
}

type sourceGoExpressionError struct {
	message string
}

func (e sourceGoExpressionError) Error() string { return e.message }

var sourceGoTypes = map[string]string{
	"ScalarValues::Boolean": "bool",
	"ScalarValues::Integer": "int64",
	"ScalarValues::Real":    "float64",
	"ScalarValues::String":  "string",
}

func sourceGoType(identity string) (string, bool) {
	goType, ok := sourceGoTypes[identity]
	return goType, ok
}

func sourceGoIdentifier(value string) bool {
	return value != "_" && token.IsIdentifier(value)
}

// Generated declarations and parameters must preserve the built-in names
// used by generated types, literals and fallback bodies.
func sourceGoSymbol(value string) bool {
	return sourceGoIdentifier(value) && types.Universe.Lookup(value) == nil
}

func sourceGoParameterFrom(evidence brokercontracts.SourceParameter) (sourceGoParameter, bool) {
	goType, ok := sourceGoType(evidence.TypeIdentity)
	if !ok || !sourceGoSymbol(evidence.Name) || !requiredGoScalar(evidence) {
		return sourceGoParameter{}, false
	}
	return sourceGoParameter{name: evidence.Name, typeIdentity: evidence.TypeIdentity, goType: goType}, true
}
