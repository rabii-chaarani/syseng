// Legacy task commands accept a positional ID along with string-valued
// flags. Skip each flag's value while looking for the ID. This preserves
// exact evidence strings even when they resemble task names or flags.
// FlagSet validates the remaining options once the position is removed.
// The explicit option terminator lets users supply a literal task ID.
// The caller can safely continue using the supplied argument slice.
package main

import (
	"flag"
	"fmt"
	"strings"
)

func takeTask(command string, args []string) (string, []string, error) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-h":
			return "", nil, flag.ErrHelp
		case arg == "--" && i+2 == len(args):
			return args[i+1], args[:i], nil
		case !strings.HasPrefix(arg, "-"):
			return arg, append(append([]string{}, args[:i]...), args[i+1:]...), nil
		case !strings.Contains(arg, "="):
			i++
		}
	}
	return "", nil, fmt.Errorf("%s requires a task ID", command)
}
