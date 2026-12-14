package repositoryAdapter

func containsModelInputPath(sources []modelInputSource, path string) bool {
	for _, source := range sources {
		if source.path == path {
			return true
		}
	}
	return false
}
