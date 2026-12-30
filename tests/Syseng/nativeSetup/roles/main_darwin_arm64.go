// Command roles builds the two readiness probes in an existing private directory.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: roles PRIVATE_DIRECTORY")
		os.Exit(2)
	}
	id, err := build(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Bound to foreground audit session", id)
}

func session() (string, error) {
	output, err := exec.Command("/bin/launchctl", "print", "gui/501").Output()
	if err != nil {
		return "", err
	}
	matches := regexp.MustCompile(`(?m)^\s*asid = ([0-9]+)$`).FindAllStringSubmatch(string(output), -1)
	var console syscall.Stat_t
	if err := syscall.Stat("/dev/console", &console); err != nil {
		return "", err
	}
	if len(matches) != 1 || !strings.Contains(string(output), "session = Aqua") || console.Uid != 501 || os.Getuid() != 501 {
		return "", fmt.Errorf("No unique active GUI login for UID 501")
	}
	return matches[0][1], nil
}

func build(dest string) (string, error) {
	old := syscall.Umask(0077)
	defer syscall.Umask(old)
	dest, err := filepath.Abs(dest)
	if err != nil {
		return "", err
	}
	dest, err = filepath.EvalSymlinks(dest)
	if err != nil {
		return "", err
	}
	var info syscall.Stat_t
	if err := syscall.Stat(dest, &info); err != nil {
		return "", err
	}
	entries, err := os.ReadDir(dest)
	if err != nil {
		return "", err
	}
	if int(info.Uid) != os.Getuid() || info.Mode&0077 != 0 || len(entries) != 0 {
		return "", fmt.Errorf("Require an empty, private build directory")
	}
	id, err := session()
	if err != nil {
		return "", err
	}
	work, err := os.MkdirTemp(dest, "build-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	data, err := os.ReadFile("tests/Syseng/nativeSetup/login_role.go.txt")
	if err != nil {
		return "", err
	}
	source := filepath.Join(work, "main.go")
	if err := os.WriteFile(source, data, 0600); err != nil {
		return "", err
	}
	for _, role := range []string{"host", "dispatch"} {
		app := filepath.Join(work, role)
		link := "-X main.role=" + role + " -X main.auditSession=" + id
		cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", link, "-o", app, source)
		cmd.Env = append(os.Environ(), "CGO_ENABLED=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("build %s: %w %s", role, err, out)
		}
		sign := exec.Command("/usr/bin/codesign", "--force", "--sign", "-", "--options", "runtime", "--timestamp=none", "-i", "local.syseng."+role+"-407", app)
		if out, err := sign.CombinedOutput(); err != nil {
			return "", fmt.Errorf("sign %s: %w %s", role, err, out)
		}
		if err := os.Link(app, filepath.Join(dest, role)); err != nil {
			return "", err
		}
	}
	return id, nil
}
