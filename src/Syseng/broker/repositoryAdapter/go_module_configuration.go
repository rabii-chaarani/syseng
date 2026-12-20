package repositoryAdapter

import (
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (reader *ImmutableGitReader) goModuleToolPaths(scope contracts.EvidenceScope, tool GoModuleTool) (string, string, error) {
	if reader == nil {
		return "", "", errors.New("immutable Git reader is unavailable")
	}
	snapshot, registered := reader.scopes[scope]
	if !registered {
		return "", "", errors.New("Git snapshot scope is not registered")
	}
	scratch, err := checkedModuleScratch(tool.ScratchRoot, snapshot.gitDir)
	if err != nil {
		return "", "", err
	}
	executable, err := checkedGoExecutable(tool.Executable, tool.SHA256)
	return executable, scratch, err
}
