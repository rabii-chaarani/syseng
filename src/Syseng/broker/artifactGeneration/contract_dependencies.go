package artifactgeneration

// Interfaces have no bodies, so executable dependency propagation cannot
// see their edges. Walk backwards from unusable suppliers once per client.
func recordContractDependencies(plan *sourcePortablePlan) {
	clients := make(map[string][]*sourcePortableUnit)
	var pending []string
	for _, u := range plan.units {
		if !u.complete {
			u.blocked = true
			pending = append(pending, u.evidence.QualifiedName)
			continue
		}
		for _, name := range u.declarations[0].evidence.RequiredDefinitions {
			if sourcePortableResolvedType(name) {
				continue
			}
			clients[name] = append(clients[name], u)
			if plan.symbols[name] == nil {
				pending = append(pending, name)
			}
		}
	}
	propagateContractGaps(clients, pending)
}

func propagateContractGaps(clients map[string][]*sourcePortableUnit, pending []string) {
	for len(pending) > 0 {
		name := pending[0]
		pending = pending[1:]
		for _, u := range clients[name] {
			if !u.blocked {
				pending = append(pending, u.evidence.QualifiedName)
			}
			sourcePortableBlockUnit(u, "unresolved required definition: "+name)
		}
		delete(clients, name)
	}
}
