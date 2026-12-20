package discovery

func caseBehaviorIDs(parents []Task) map[string]string {
	ids := make(map[string]string)
	for _, parent := range parents {
		for _, caseID := range parent.Cases {
			ids[caseID] = behaviorID(caseID)
		}
	}
	return ids
}
