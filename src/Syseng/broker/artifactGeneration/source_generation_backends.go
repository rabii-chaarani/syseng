package artifactgeneration

import (
	"context"

	agcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type sourceEmitter func([]brokercontracts.SourceGenerationUnit) ([]agcontracts.PartEvidence, *agcontracts.SourceEmission, error)

func (session *sourceEvidenceSession) sourceBackend(ctx context.Context, language string) sourceEmitter {
	switch language {
	case "Go":
		return func(units []brokercontracts.SourceGenerationUnit) ([]agcontracts.PartEvidence, *agcontracts.SourceEmission, error) {
			return emitGoSources(units, func(directory string) (sourceGoModuleIdentity, error) {
				return session.readModule(ctx, directory)
			})
		}
	case "Rust":
		return emitRustSources
	case "TypeScript", "JavaScript":
		return func(units []brokercontracts.SourceGenerationUnit) ([]agcontracts.PartEvidence, *agcontracts.SourceEmission, error) {
			return emitScriptSources(units, language)
		}
	default:
		return nil
	}
}
