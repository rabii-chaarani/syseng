package artifactgeneration

func sourceGoMarkImportCycles(plan *sourceGoPlan) {
	graph := sourceGoImportGraph(plan)
	for _, unit := range sourceGoActiveUnits(plan) {
		sourceGoMarkUnitImportCycles(unit, graph)
	}
}

func sourceGoMarkUnitImportCycles(unit *sourceGoUnit, graph map[string][]string) {
	for _, declaration := range unit.declarations {
		if declaration.bodyReady && sourceGoBodyParticipatesInCycle(declaration, graph) {
			sourceGoBlockBody(declaration)
			unit.missing = append(unit.missing, "Go package import cycle")
		}
	}
}

func sourceGoBodyParticipatesInCycle(declaration *sourceGoDeclaration, graph map[string][]string) bool {
	directory := declaration.unit.directory
	for _, target := range declaration.refs {
		if target.unit.directory != directory && sourceGoReachable(target.unit.directory, directory, graph, make(map[string]bool)) {
			return true
		}
	}
	return false
}
