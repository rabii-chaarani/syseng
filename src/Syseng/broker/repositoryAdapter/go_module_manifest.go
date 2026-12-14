package repositoryAdapter

import (
	"context"
	"errors"
	"path"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

func (reader *ImmutableGitReader) nearestGoManifest(ctx context.Context, scope contracts.EvidenceScope, directory string) (string, []byte, error) {
	for current := directory; ; current = path.Dir(current) {
		manifest, err := reader.ReadFile(ctx, scope, path.Join(current, "go.mod"))
		if err == nil {
			return current, manifest, nil
		}
		if !errors.Is(err, errCommittedGitPathAbsent) || current == "." {
			return "", nil, err
		}
	}
}

func moduleRootEncloses(root, directory string) bool {
	if root == "." {
		return true
	}
	return canonicalGoModuleDirectory(root) && (root == directory || strings.HasPrefix(directory, root+"/"))
}
