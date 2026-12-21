package modeladapter

func matchingDependencyClients(clients []apiReference, targetIDs map[string]struct{}, byID map[string]apiElement) (bool, bool) {
	if len(clients) == 0 {
		return false, false
	}
	relevant := false
	for _, client := range clients {
		if client.ID == "" {
			return false, false
		}
		if _, ok := byID[client.ID]; !ok {
			return false, false
		}
		if _, ok := targetIDs[client.ID]; ok {
			relevant = true
		}
	}
	return relevant, true
}
