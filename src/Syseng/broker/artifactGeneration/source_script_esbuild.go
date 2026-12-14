package artifactgeneration

import (
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

func sourceScriptTransform(source, sourcefile string) (string, string) {
	result := api.Transform(source, api.TransformOptions{
		Loader: api.LoaderTS, Format: api.FormatESModule, Target: api.ES2022, Sourcefile: sourcefile,
	})
	if len(result.Errors) == 0 {
		return string(result.Code), ""
	}
	diagnostics := make([]string, 0, len(result.Errors))
	for _, diagnostic := range result.Errors {
		diagnostics = append(diagnostics, diagnostic.Text)
	}
	return "", strings.Join(diagnostics, "; ")
}
