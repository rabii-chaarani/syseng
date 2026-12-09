package artifactgeneration

func sourcePortableCollision(prefix string, claims []sourcePortablePathClaim) string {
	if len(claims) < 2 {
		return ""
	}
	module := false
	for _, claim := range claims {
		if claim.spelling != claims[0].spelling {
			return "case-folded portable path prefix collision: " + prefix
		}
		module = module || claim.module
	}
	if module {
		return "portable output or module path collision: " + prefix
	}
	return ""
}
