package artifactgeneration

import brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

type sourcePortablePlan struct {
	units   []*sourcePortableUnit
	symbols map[string]*sourcePortableDeclaration
}

type sourcePortableUnit struct {
	evidence     brokercontracts.SourceGenerationUnit
	pathSegments []string
	declarations []*sourcePortableDeclaration
	missing      []string
	blocked      bool
	complete     bool
	modelGap     bool
}

type sourcePortableDeclaration struct {
	evidence             brokercontracts.SourceDeclaration
	unit                 *sourcePortableUnit
	name                 string
	inputs               []sourcePortableParameter
	output               *sourcePortableParameter
	body                 *sourcePortableExpression
	refs                 map[string]*sourcePortableDeclaration
	bodyReady            bool
	missingDefinition    bool
	dependencyBlocked    bool
	dependencyIncomplete bool
}

type sourcePortableParameter struct {
	name         string
	typeIdentity string
}

type sourcePortableExpression struct {
	form         brokercontracts.SourceExpressionForm
	typeIdentity string
	value        string
	operands     []*sourcePortableExpression
	local        *sourcePortableParameter
	reference    *sourcePortableDeclaration
}
