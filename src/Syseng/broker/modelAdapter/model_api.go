package modeladapter

import "context"

type modelAPIExport struct {
	elements          []apiElement
	libraryReferences []apiElement
}

func (a Adapter) openModelAPI(ctx context.Context, root, entry string) (modelAPIExport, error) {
	sources, err := modelSources(root, entry)
	if err != nil {
		return modelAPIExport{}, err
	}
	return a.openModelAPIWithSources(ctx, root, sources)
}

func (a Adapter) openModelAPIWithSources(ctx context.Context, root string, sources []string) (modelAPIExport, error) {
	sysml, err := a.pinnedSysML()
	if err != nil {
		return modelAPIExport{}, err
	}
	if err := validateModelAPI(ctx, root, sysml, sources); err != nil {
		return modelAPIExport{}, err
	}
	return exportModelAPI(ctx, root, sysml, sources)
}
