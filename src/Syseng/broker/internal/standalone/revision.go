package standalone

import bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"

type Revision struct {
	ID, Parent, Stage, Fingerprint, Status, Offer, Reviewer string
	Files                                                   []bc.SourceFile
	Inputs                                                  []string
	Findings                                                []string
}

func Stages() []string {
	return []string{"Needs", "Use cases", "Requirements and verification planning", "Behaviour, architecture and interfaces", "Completed verification cases", "Final validation"}
}
