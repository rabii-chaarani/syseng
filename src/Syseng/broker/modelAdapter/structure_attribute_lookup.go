package modeladapter

func findStructureAttributes(references []apiReference, name string, byID map[string]apiElement) ([]apiElement, bool) {
	attributes := make([]apiElement, 0)
	for _, reference := range references {
		attribute, ok := byID[reference.ID]
		if reference.ID == "" || !ok || attribute.Type != "AttributeUsage" || attribute.Name == "" {
			return nil, false
		}
		if attribute.Name == name {
			attributes = append(attributes, attribute)
		}
	}
	return attributes, true
}
