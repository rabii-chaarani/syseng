package main

import (
	"fmt"
	"io"
)

// Keep the `project` stdin route separate from file generation so Python imports need no model snapshot.
// All errors return to main, which emits one stable prefix and a non-zero process status.
// execute routes the legacy JSON projector or the public generator command.
func execute(args []string, input io.Reader, output io.Writer) error {
	if len(args) > 0 && args[0] == "project" {
		return executeProject(input, output)
	}
	options, err := parseCommandOptions(args)
	if err != nil {
		return err
	}
	if options.help {
		_, err := fmt.Fprintln(output, commandUsage)
		return err
	}
	return executePlan(options, output)
}
