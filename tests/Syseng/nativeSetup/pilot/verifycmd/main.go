//go:build unix

// Command verify inspects and optionally builds a one-shot macOS system transport rehearsal.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
)

const (
	prefix        = "local.syseng.codebasegraph.pilot"
	description   = "Build and inspect a one-shot, no-grant macOS system transport rehearsal."
	usageLine     = "usage: verify.py [-h] [--build BUILD]"
	qualifyScript = "src/Syseng/nativeSetup/pilot/qualify.sh"
)

var roles = []string{"bootstrap", "controller", "broker", "host", "adapter"}
var privateStagePath = regexp.MustCompile(`^/private/tmp/[A-Za-z0-9_./-]+$`)

type options struct {
	help      bool
	buildPath string
	hasBuild  bool
}

func main() {
	syscall.Umask(0o077)
	root := repositoryRoot()
	code := command(os.Args[1:], root, filepath.Join(root, filepath.FromSlash(qualifyScript)), os.Stdout, os.Stderr, func(stage string) error {
		return buildStage(root, stage)
	})
	os.Exit(code)
}

func command(args []string, root, template string, stdout, stderr io.Writer, build func(string) error) int {
	parsed, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, usageLine)
		fmt.Fprintf(stderr, "verify.py: error: %s\n", err)
		return 2
	}
	if parsed.help {
		io.WriteString(stdout, helpText())
		return 0
	}
	if err := inspectTemplate(template); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if !parsed.hasBuild {
		return 0
	}
	stage, err := resolvePath(parsed.buildPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if build == nil {
		build = func(path string) error { return buildStage(root, path) }
	}
	if err := build(stage); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func parseArgs(args []string) (options, error) {
	var parsed options
	for index := 0; index < len(args); index++ {
		argument := args[index]
		switch {
		case argument == "-h" || argument == "--help":
			parsed.help = true
			return parsed, nil
		case argument == "--build":
			if index+1 >= len(args) || strings.HasPrefix(args[index+1], "-") {
				return options{}, errors.New("argument --build: expected one argument")
			}
			index++
			parsed.buildPath, parsed.hasBuild = args[index], true
		case strings.HasPrefix(argument, "--build="):
			parsed.buildPath, parsed.hasBuild = strings.TrimPrefix(argument, "--build="), true
		default:
			return options{}, fmt.Errorf("unrecognized arguments: %s", argument)
		}
	}
	return parsed, nil
}

func helpText() string {
	return usageLine + "\n\n" + description + "\n\noptional arguments:\n  -h, --help     show this help message and exit\n  --build BUILD\n"
}

func inspectTemplate(template string) error {
	info, err := os.Stat(template)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("No reviewed system rehearsal installer")
	}
	command := exec.Command("/bin/sh", "-n", template)
	if err := command.Run(); err != nil {
		if exit, ok := err.(interface{ ExitCode() int }); ok {
			return fmt.Errorf("Command '['/bin/sh', '-n', '%s']' returned non-zero exit status %d.", template, exit.ExitCode())
		}
		return fmt.Errorf("Command '['/bin/sh', '-n', '%s']' failed: %w", template, err)
	}
	text, err := os.ReadFile(template)
	if err != nil {
		return err
	}
	source := string(text)
	for _, name := range append(append([]string{}, roles...), "job.plist") {
		if strings.Count(source, "@"+name+"@") != 1 {
			return errors.New("missing or duplicate input pin for " + name)
		}
	}
	if strings.Count(source, "@stage@") != 1 {
		return errors.New("installer must name one staging directory")
	}
	if !strings.Contains(source, "SYSENG_PILOT_VERIFIED") || !strings.Contains(source, "bootout") {
		return errors.New("missing verification or teardown")
	}
	return nil
}

func resolvePath(path string) (string, error) {
	absolute := path
	if !filepath.IsAbs(absolute) {
		workingDirectory, err := os.Getwd()
		if err != nil {
			return "", err
		}
		workingDirectory, err = filepath.EvalSymlinks(workingDirectory)
		if err != nil {
			return "", err
		}
		absolute = workingDirectory + string(os.PathSeparator) + absolute
	}
	volume := filepath.VolumeName(absolute)
	root := volume + string(os.PathSeparator)
	current := root
	components := strings.Split(strings.TrimLeft(strings.TrimPrefix(absolute, volume), string(os.PathSeparator)), string(os.PathSeparator))
	for _, component := range components {
		switch component {
		case "", ".":
			continue
		case "..":
			current = filepath.Dir(current)
			if current == "." || current == "" {
				current = root
			}
			continue
		}
		candidate := filepath.Join(current, component)
		resolved, err := filepath.EvalSymlinks(candidate)
		if err == nil {
			current = resolved
			continue
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		if info, statErr := os.Lstat(candidate); statErr == nil && info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("cannot resolve dangling symbolic link %s", candidate)
		} else if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
			return "", statErr
		}
		current = candidate
	}
	return filepath.Clean(current), nil
}

func repositoryRoot() string {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}
	return filepath.Clean(filepath.Join(filepath.Dir(source), "../../../../../"))
}

func stagePattern(path string) bool {
	return privateStagePath.MatchString(path)
}
