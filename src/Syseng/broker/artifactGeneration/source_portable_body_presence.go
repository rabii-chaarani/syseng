package artifactgeneration

func sourcePortableHasBody(unit *sourcePortableUnit) bool {
	for _, declaration := range unit.evidence.Declarations {
		if declaration.Body != nil {
			return true
		}
	}
	return false
}
