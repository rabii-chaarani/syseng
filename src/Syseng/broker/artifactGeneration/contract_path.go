package artifactgeneration

import (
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
