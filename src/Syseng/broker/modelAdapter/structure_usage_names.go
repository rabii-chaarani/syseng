package modeladapter

func appendEffectiveUsageName(usage apiElement, parts, ports *[]string) bool {
	if usage.Type != "PartUsage" && usage.Type != "PortUsage" {
		return true
	}
	if usage.Name == "" {
		return false
	}
	if usage.Type == "PartUsage" {
		*parts = append(*parts, usage.Name)
		return true
	}
	*ports = append(*ports, usage.Name)
	return true
}
