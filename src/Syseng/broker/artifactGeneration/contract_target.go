package artifactgeneration

import (
	"errors"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

type contractTarget struct {
	extension string
	validate  func(*sourcePortableUnit)
	render    func(*sourcePortableUnit, *sourcePortableDeclaration, string) (bc.SourceFile, error)
}

var contractTargets = map[string]contractTarget{
	"Go":         {".go", validateGoContract, renderGoContract},
	"Rust":       {".rs", validateRustContract, renderRustContract},
	"TypeScript": {".d.ts", validateScriptContract, renderScriptContract},
	"JavaScript": {".d.mts", validateScriptContract, renderScriptContract},
}

func checkContractUnits(plan *sourcePortablePlan, target contractTarget) error {
	for _, u := range plan.units {
		if u.blocked {
			continue
		}
		if len(u.declarations) != 1 {
			return errors.New("unexpected contract declaration count")
		}
		d := u.declarations[0].evidence
		if d.Body != nil || d.Kind != "CalculationDefinition" || d.QualifiedName != u.evidence.QualifiedName {
			return errors.New("unexpected contract evidence")
		}
		target.validate(u)
		checkContractPath(u, target.extension)
	}
	sourcePortableMarkCollisions(plan, target.extension)
	recordContractDependencies(plan)
	return nil
}
