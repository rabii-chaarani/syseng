package modeladapter

import facts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"

func scaffoldLayoutFailure(err error) facts.ScaffoldSubmission {
	return facts.ScaffoldSubmission{LayoutDiagnostic: stringPointer(err.Error())}
}
