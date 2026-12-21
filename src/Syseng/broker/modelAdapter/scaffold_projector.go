package modeladapter

type scaffoldProjector struct {
	byID      map[string]apiElement
	libraryID map[string]struct{}
}
