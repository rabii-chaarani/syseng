// Preserve positional order when parsing interspersed options. A valid
// invocation identifies the architecture, scaffold and new output path.
// Help can be requested before resolving those files or compiling any
// model inputs.
package main

import (
	"fmt"
	"strings"
)

const commandUsage = "Usage: tdd-plan [--root PATH] [--sysml PATH] [--component-subtasks] [--task-subtasks] ARCHITECTURE.json SCAFFOLD.json TDD.json"

// The Python wrapper accepts flags between positional paths via argparse's intermix parser.
// Keep both `--name value` and `--name=value`; scripts use both forms.
// Bare executable names stay on PATH; Python resolves explicit relative paths before changing cwd.
// Reject unknown flags so a mistyped acceptance option cannot silently change plan scope.
// Positionals are retained in encounter order even when flags interrupt them.
// `--root` is optional because direct calls discover the current checkout from cwd.
// The wrapper passes an absolute root for launches made from another working directory.
// Component task splitting remains off unless the caller names the flag explicitly.
// Task subtasks are recorded against each scheduled task when the caller opts in.
// Paths beginning with `-` should be passed as absolute paths so they cannot be read as options.
type commandOptions struct {
	root, sysml              string
	components, taskSubtasks bool
	paths                    []string
	help                     bool
}

// parseCommandOptions accepts flags anywhere, matching the argparse launcher.
// This intentionally handles only the small public flag surface, keeping usage errors explicit.
// Repeated value flags use their final value, like the existing argparse launcher.
func parseCommandOptions(args []string) (commandOptions, error) {
	options := commandOptions{sysml: "sysml"}
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "--component-subtasks":
			options.components = true
		case argument == "--task-subtasks":
			options.taskSubtasks = true
		case argument == "--help" || argument == "-h":
			options.help = true
		case argument == "--root" || argument == "--sysml":
			if index+1 == len(args) {
				return options, fmt.Errorf("%s needs a value", argument)
			}
			index++
			if argument == "--root" {
				options.root = args[index]
			} else {
				options.sysml = args[index]
			}
		case strings.HasPrefix(argument, "--root="):
			options.root = strings.TrimPrefix(argument, "--root=")
		case strings.HasPrefix(argument, "--sysml="):
			options.sysml = strings.TrimPrefix(argument, "--sysml=")
		case strings.HasPrefix(argument, "-"):
			return options, fmt.Errorf("unknown option %s", argument)
		default:
			options.paths = append(options.paths, argument)
		}
	}
	return options, nil
}
