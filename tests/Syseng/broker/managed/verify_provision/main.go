//go:build darwin && arm64

package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/rabii-chaarani/syseng/tests/Syseng/broker/managed/verifyinternal"
)

var errUsage = errors.New("invalid verify_provision arguments")

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(exitCode(err))
	}
}

func run(arguments []string, stdout, stderr io.Writer) error {
	defer verifyinternal.PrivateUmask()()
	flags := flag.NewFlagSet("verify_provision", flag.ContinueOnError)
	var usage bytes.Buffer
	flags.SetOutput(&usage)
	gitPath := flags.String("git-dir", "", "path to the registered codebaseGraph Git directory")
	race := flags.Bool("race", false, "enable race detection")
	if err := flags.Parse(arguments); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage.WriteTo(stdout)
			return err
		}
		usage.WriteTo(stderr)
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("%w: unexpected arguments %v", errUsage, flags.Args())
	}
	if *gitPath == "" {
		return fmt.Errorf("%w: --git-dir is required", errUsage)
	}
	gitDir, err := verifyinternal.ResolveGitDir(*gitPath)
	if err != nil {
		return err
	}
	if err := verifyinternal.RequireDarwinARM64(); err != nil {
		if errors.Is(err, verifyinternal.ErrTarget) {
			return fmt.Errorf("%w: %v", errUsage, err)
		}
		return err
	}
	if err := verifyinternal.RequirePinnedCommit(gitDir); err != nil {
		return err
	}
	root, err := verifyinternal.Root()
	if err != nil {
		return err
	}
	managed := verifyinternal.ManagedDir(root)
	scratch, err := os.MkdirTemp("/private/tmp", "syseng-managed-provision-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	manifest := filepath.Join(scratch, "overlay.json")
	overlay := verifyinternal.Overlay(root, managed, "initializer", "provision", "launch", "provision_records")
	if err := verifyinternal.WriteOverlay(manifest, overlay); err != nil {
		return err
	}
	command := testCommand(manifest, *race)
	command = append(command, "./src/Syseng/broker", "./src/Syseng/broker/projectRecords")
	process := exec.Command("go", command...)
	process.Dir = root
	process.Env = verifyinternal.Environment(os.Environ(), map[string]string{
		"SYSENG_TEST_PROJECT_GIT": gitDir,
		"TMPDIR":                  "/private/tmp",
	})
	process.Stdout = stdout
	process.Stderr = stderr
	return process.Run()
}

func testCommand(manifest string, race bool) []string {
	command := []string{"test", "-mod=readonly", "-overlay", manifest, "-timeout=180s",
		"-v", "-count=1", "-run", "^Test(Provision|Deployment)"}
	if race {
		command = append(command, "-race")
	}
	return command
}

func exitCode(err error) int {
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, errUsage):
		return 2
	default:
		return 1
	}
}
