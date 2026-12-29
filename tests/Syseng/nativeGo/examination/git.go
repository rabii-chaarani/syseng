//go:build darwin && arm64

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const gitExecutable = "/opt/homebrew/bin/git"

func verifyCitation(gitDir, commit, scope, citation string) error {
	reference, claim, ok := strings.Cut(citation, " ")
	if !ok {
		return fmt.Errorf("invalid citation %q", citation)
	}
	parts := strings.Split(reference, ":")
	if len(parts) != 3 {
		return fmt.Errorf("invalid citation reference %q", reference)
	}
	pin, path, lineText := parts[0], parts[1], parts[2]
	if pin != commit || !strings.HasPrefix(path, scope+"/") {
		return fmt.Errorf("citation outside selected snapshot or scope: %s", citation)
	}
	lineNumber, err := strconv.Atoi(lineText)
	if err != nil || lineNumber < 1 {
		return fmt.Errorf("invalid citation line in %s", reference)
	}
	command := exec.Command(gitExecutable, "--no-replace-objects", "--no-lazy-fetch", "--git-dir", gitDir, "show", pin+":"+path)
	command.Env = gitEnvironment()
	body, err := command.Output()
	if err != nil {
		return fmt.Errorf("Git could not resolve citation %s: %w", reference, err)
	}
	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n"), "\n")
	if lineNumber > len(lines) {
		return fmt.Errorf("citation line %d is outside %s", lineNumber, reference)
	}
	words := strings.Fields(claim)
	if len(words) == 0 || !bytes.Contains([]byte(lines[lineNumber-1]), []byte(words[len(words)-1])) {
		return fmt.Errorf("citation claim does not match %s", reference)
	}
	return nil
}

func gitEnvironment() []string {
	path := os.Getenv("PATH")
	return []string{
		"PATH=" + path,
		"HOME=/private/tmp",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_TERMINAL_PROMPT=0",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_OPTIONAL_LOCKS=0",
		"LC_ALL=C",
	}
}
