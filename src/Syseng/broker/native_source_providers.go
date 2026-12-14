package broker

import (
	repositoryadapter "github.com/rabii-chaarani/syseng/src/Syseng/broker/repositoryAdapter"
)

type nativeGoProviders struct {
	reader        *repositoryadapter.ImmutableGitReader
	sysml         string
	scratchParent string
	goModule      repositoryadapter.GoModuleTool
}
