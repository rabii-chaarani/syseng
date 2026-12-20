package main

func scopeHash(s snapshot, group string) string {
	group = canonicalComponent(group)
	prefixes := map[string]string{"LocalBroker": "src/Syseng/broker/", "OperationGateway": "src/Syseng/broker/gateway/", "Syseng": "src/Syseng/", "PlanGenerator": "planning/"}
	scoped := map[string]string{}
	for path, sha := range s.Files {
		if matchesScope(path, group, prefixes[group]) {
			scoped[path] = sha
		}
	}
	return hashValue(scoped)
}
