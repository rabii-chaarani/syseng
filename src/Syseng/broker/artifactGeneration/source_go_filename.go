package artifactgeneration

import (
	"go/build"
	"io"
	"strings"
)

func ordinaryGoFileName(name string) string {
	if strings.HasPrefix(name, "_") {
		name = "generated" + name
	}
	if reservedWindowsName(name) {
		name = "generated_" + name
	}
	filename := name + ".go"
	// No GOOS/GOARCH is selected: recognize ordinary filenames independently
	// of the host's reserved build suffixes, without reading the filesystem.
	context := build.Context{OpenFile: func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("package generated\n")), nil
	}}
	ordinary, err := context.MatchFile("", filename)
	if strings.HasSuffix(name, "_test") || err != nil || !ordinary {
		return name + "_generated.go"
	}
	return filename
}
