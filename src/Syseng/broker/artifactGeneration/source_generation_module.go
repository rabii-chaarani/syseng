package artifactgeneration

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (session *sourceEvidenceSession) readModule(ctx context.Context, directory string) (sourceGoModuleIdentity, error) {
	selection := session.selection
	if session.repositoryScope != selection.Scope || session.port.RepositoryRequest == nil || session.port.RepositoryEvidence == nil {
		return sourceGoModuleIdentity{}, errors.New("UC05 repository evidence is not bound to the selected project snapshot")
	}
	exchange, err := session.nextExchange()
	if err != nil {
		return sourceGoModuleIdentity{}, err
	}
	submitted, submittedDirectory := exchange, directory
	call := &brokercontracts.RepositoryEvidenceCall{
		UseCaseId: "UC05", Scope: selection.Scope, Exchange: &submitted,
		RelatedModel: &selection, GoPackageDirectory: &submittedDirectory,
	}
	if err := sendArtifactValue(ctx, session.port.RepositoryRequest, call, "UC05 repository request"); err != nil {
		return sourceGoModuleIdentity{}, err
	}
	observed, err := receiveSourceValue(ctx, session.port.RepositoryEvidence, "repository evidence")
	if err != nil {
		return sourceGoModuleIdentity{}, err
	}
	observation, err := boundModuleFacts(session.selection, exchange, directory, observed)
	if err != nil {
		return sourceGoModuleIdentity{}, err
	}
	return sourceGoModuleIdentityFor(observation), nil
}
