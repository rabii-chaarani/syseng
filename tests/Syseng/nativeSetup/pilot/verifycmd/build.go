//go:build unix

package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const plistText = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n" +
	"<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n" +
	"<plist version=\"1.0\">\n" +
	"<dict>\n" +
	"\t<key>KeepAlive</key>\n" +
	"\t<false/>\n" +
	"\t<key>Label</key>\n" +
	"\t<string>local.syseng.codebasegraph.pilot</string>\n" +
	"\t<key>MachServices</key>\n" +
	"\t<dict>\n" +
	"\t\t<key>local.syseng.codebasegraph.pilot.adapter</key>\n" +
	"\t\t<true/>\n" +
	"\t\t<key>local.syseng.codebasegraph.pilot.host</key>\n" +
	"\t\t<true/>\n" +
	"\t</dict>\n" +
	"\t<key>ProgramArguments</key>\n" +
	"\t<array>\n" +
	"\t\t<string>/private/var/db/syseng-codebasegraph-pilot/bootstrap</string>\n" +
	"\t</array>\n" +
	"\t<key>RunAtLoad</key>\n" +
	"\t<true/>\n" +
	"\t<key>StandardErrorPath</key>\n" +
	"\t<string>/private/var/db/syseng-codebasegraph-pilot/errors.log</string>\n" +
	"\t<key>StandardOutPath</key>\n" +
	"\t<string>/private/var/db/syseng-codebasegraph-pilot/run.log</string>\n" +
	"\t<key>Umask</key>\n" +
	"\t<integer>63</integer>\n" +
	"\t<key>WorkingDirectory</key>\n" +
	"\t<string>/private/var/empty</string>\n" +
	"</dict>\n" +
	"</plist>\n"

func jobPlist() []byte {
	return []byte(plistText)
}

func buildStage(root, stage string) error {
	if os.Getuid() == 0 || os.Geteuid() == 0 {
		return errors.New("build as the desktop user")
	}
	if !stagePattern(stage) || filepath.Clean(stage) != stage {
		return errors.New("use a private temporary build path")
	}
	if err := os.MkdirAll(filepath.Dir(stage), 0o777); err != nil {
		return err
	}
	if err := os.Mkdir(stage, 0o700); err != nil {
		return err
	}
	env := withCGO(os.Environ())
	pins := make(map[string]string, len(roles)+1)
	for _, role := range roles {
		image := filepath.Join(stage, role)
		flags := "-X main.buildRole=" + role
		command := exec.Command("go", "build", "-trimpath", "-mod=readonly", "-tags", "syseng_pilot", "-ldflags", flags, "-o", image, "./src/Syseng/broker/cmd/pilotlaunch")
		if err := runCommand(root, env, command); err != nil {
			return err
		}
		identity := prefix + "." + role
		if err := runChecked("", nil, "/usr/bin/codesign", "--force", "--sign", "-", "--options", "runtime", "--timestamp=none", "-i", identity, image); err != nil {
			return err
		}
		if err := runChecked("", nil, "/usr/bin/codesign", "--verify", "--strict", "-R", `=identifier "`+identity+`"`, image); err != nil {
			return err
		}
		pin, err := fileDigest(image)
		if err != nil {
			return err
		}
		pins[role] = pin
	}
	if len(uniquePins(pins)) != len(roles) {
		return errors.New("duplicate role artifact")
	}
	plist := filepath.Join(stage, "job.plist")
	if err := os.WriteFile(plist, jobPlist(), 0o600); err != nil {
		return err
	}
	jobDigest, err := fileDigest(plist)
	if err != nil {
		return err
	}
	pins["job.plist"] = jobDigest
	templatePath := filepath.Join(root, filepath.FromSlash(qualifyScript))
	data, err := os.ReadFile(templatePath)
	if err != nil {
		return err
	}
	script := strings.ReplaceAll(string(data), "@stage@", stage)
	for name, pin := range pins {
		script = strings.ReplaceAll(script, "@"+name+"@", pin)
	}
	installer := filepath.Join(stage, "qualify.sh")
	if err := os.WriteFile(installer, []byte(script), 0o600); err != nil {
		return err
	}
	if err := runChecked("", nil, "/bin/sh", "-n", installer); err != nil {
		return err
	}
	command := exec.Command("/bin/sh", installer)
	runErr := command.Run()
	if command.ProcessState == nil || command.ProcessState.ExitCode() != 77 {
		return fmt.Errorf("unprivileged execution must refuse before installation: %v", runErr)
	}
	scriptDigest, err := fileDigest(installer)
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, "Reviewed inputs for independent verification", pythonMap(pins))
	fmt.Fprintln(os.Stdout, "One-shot script SHA-256", scriptDigest)
	return nil
}

func runChecked(directory string, env []string, executable string, args ...string) error {
	command := exec.Command(executable, args...)
	return runCommand(directory, env, command)
}

func withCGO(env []string) []string {
	const setting = "CGO_ENABLED="
	result := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if !strings.HasPrefix(entry, setting) {
			result = append(result, entry)
		}
	}
	return append(result, "CGO_ENABLED=1")
}

func runCommand(directory string, env []string, command *exec.Cmd) error {
	if directory != "" {
		command.Dir = directory
	}
	if env != nil {
		command.Env = env
	}
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	return command.Run()
}

func fileDigest(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return digest(data), nil
}

func digest(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func uniquePins(pins map[string]string) map[string]bool {
	unique := make(map[string]bool, len(pins))
	for _, value := range pins {
		unique[value] = true
	}
	return unique
}

func pythonMap(pins map[string]string) string {
	keys := append([]string{}, roles...)
	keys = append(keys, "job.plist")
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("'%s': '%s'", key, pins[key]))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}
