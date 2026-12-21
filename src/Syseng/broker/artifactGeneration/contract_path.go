package artifactgeneration

import (
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/artifactpath"
)

func checkContractPath(unit *sourcePortableUnit, extension string) {
	for _, segment := range strings.Split(unit.outputPath(extension), "/") {
		if len(segment) > artifactpath.MaxSegmentBytes {
			sourcePortableBlockUnit(unit, "overlong contract path component: "+unit.evidence.QualifiedName)
			return
		}
	}
}

// A diagnostic-only record can identify a file or an action. It has no
// candidate output path, so namespace and filename checks do not apply.
func contractLayout(input bc.SourceGenerationUnit) *sourcePortableUnit {
	if len(input.Declarations) > 0 {
		return sourcePortableLayoutUnit(input)
	}
	missing := append([]string{}, input.Gaps...)
	missing = append(missing, input.UnresolvedDependencies...)
	return &sourcePortableUnit{evidence: input, blocked: true, missing: missing}
}
