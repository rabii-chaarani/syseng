package modeladapter

func qualifiedDependencySuppliers(suppliers []apiReference, byID map[string]apiElement) ([]string, bool) {
	if len(suppliers) == 0 {
		return nil, false
	}
	names := make([]string, 0, len(suppliers))
	for _, supplier := range suppliers {
		if supplier.ID == "" {
			return nil, false
		}
		element, ok := byID[supplier.ID]
		if !ok || element.QualifiedName == "" {
			return nil, false
		}
		names = append(names, element.QualifiedName)
	}
	return names, true
}
