// The command can use the scaffold from an approved checkout while an
// operator chooses the output destination. Report the final absolute
// path only after the exclusive writer closes the generated file.
// That message identifies the exact artifact available for handoff.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// The workspace root selects model files; positional paths remain those supplied by the caller.
// Inputs are read as bytes because their recorded SHA-256 values identify the exact file contents.
// The output path is opened only after model pinning and OpenSysML validation succeed.
// The writer uses exclusive creation, so a repeated run cannot replace a reviewed plan.
// A failure before that point leaves both an existing plan and its evidence untouched.
// Direct CLI relative paths use the caller's cwd; Python resolves them before changing cwd.
// `--root` selects model inputs only, so plan paths remain worktree-local.
// Derive the optional scoped work from the scheduled, model-pinned parent records.
// executePlan leaves output unopened until model pinning and OpenSysML both succeed.
func executePlan(options commandOptions, output io.Writer) error {
	root, err := commandRoot(options.root)
	if err != nil {
		return err
	}
	if len(options.paths) != 3 {
		return fmt.Errorf("expected architecture, scaffold and output paths; %s", commandUsage)
	}
	baseData, err := os.ReadFile(options.paths[0])
	if err != nil {
		return err
	}
	scaffoldData, err := os.ReadFile(options.paths[1])
	if err != nil {
		return err
	}
	plan, err := generate(root, options.sysml, baseData, scaffoldData, options.components)
	if err != nil {
		return err
	}
	if err := plan.addTaskSubtasks(options.taskSubtasks); err != nil {
		return err
	}
	if err := writeNewPlan(options.paths[2], plan); err != nil {
		return err
	}
	absolute, _ := filepath.Abs(options.paths[2])
	_, err = fmt.Fprintf(output, "OpenSysML ordered %d tasks in %d batches.\n%s\n", len(plan.Tasks), len(plan.ParallelBatches), absolute)
	return err
}
