//go:build darwin && arm64

package main

import (
	"errors"
	"flag"
	"io"
	"path/filepath"
)

func hostConfigPath(args []string) (string, error) {
	flags := flag.NewFlagSet("host", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	config := flags.String("config", "", "trusted local deployment JSON")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return "", errors.New("usage: syseng host -config <absolute JSON>")
	}
	if !filepath.IsAbs(*config) {
		return "", errors.New("host requires an absolute deployment config path")
	}
	return *config, nil
}
