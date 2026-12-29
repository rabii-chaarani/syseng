//go:build darwin && arm64

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/rabii-chaarani/syseng/tests/Syseng/broker/managed/verifyinternal"
	_ "modernc.org/sqlite"
)

var launchedPIDs = regexp.MustCompile("launched (\\d+) (\\d+) (\\d+)")
var codeDirectoryHash = regexp.MustCompile("(?m)^CDHash=([0-9a-f]{40})$")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	compileOnly := flag.Bool("compile-only", false, "build the overlaid broker test binary without registering GUI services")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "unexpected arguments:", strings.Join(flag.Args(), " "))
		os.Exit(2)
	}
	if err := run(ctx, *compileOnly); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, compileOnly bool) error {
	defer verifyinternal.PrivateUmask()()
	gitPath := os.Getenv("SYSENG_TEST_PROJECT_GIT")
	if gitPath == "" {
		return fmt.Errorf("SYSENG_TEST_PROJECT_GIT is required")
	}
	if err := verifyinternal.RequireDarwinARM64(); err != nil {
		return err
	}
	gitDir, err := verifyinternal.ResolveGitDir(gitPath)
	if err != nil {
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
	scratch, err := os.MkdirTemp("/private/tmp", "syseng-managed-mach-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	binary, err := buildTestBinary(ctx, root, managed, scratch)
	if err != nil {
		return err
	}
	if compileOnly {
		fmt.Printf("compiled Mach qualification test binary in %s\n", scratch)
		return nil
	}
	for _, mode := range []string{"duplicate", "", "instance", "code", "mac"} {
		directory, err := os.MkdirTemp(scratch, "qualification-")
		if err != nil {
			return err
		}
		err = exercise(ctx, binary, gitDir, mode, directory)
		removeErr := os.RemoveAll(directory)
		if err != nil {
			return err
		}
		if removeErr != nil {
			return removeErr
		}
	}
	return nil
}

func buildTestBinary(ctx context.Context, root, managed, scratch string) (string, error) {
	overlay := verifyinternal.Overlay(root, managed,
		"initializer", "provision", "launch", "provision_records", "mach")
	manifest := filepath.Join(scratch, "test.json")
	if err := verifyinternal.WriteOverlay(manifest, overlay); err != nil {
		return "", err
	}
	binary := filepath.Join(scratch, "test")
	args := []string{"test", "-race", "-mod=readonly", "-overlay", manifest,
		"-c", "-o", binary, "./src/Syseng/broker"}
	command := exec.CommandContext(ctx, "go", args...)
	command.Dir = root
	command.Env = verifyinternal.Environment(os.Environ(), map[string]string{
		"SYSENG_TEST_PROJECT_GIT": os.Getenv("SYSENG_TEST_PROJECT_GIT"),
		"TMPDIR":                  "/private/tmp",
	})
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("compile overlaid Mach tests: %w\n%s", err, output)
	}
	return binary, nil
}

func exercise(ctx context.Context, binary, gitDir, mode, directory string) (result error) {
	label, err := randomLabel()
	if err != nil {
		return err
	}
	domain := "gui/" + strconv.Itoa(os.Geteuid())
	target := domain + "/" + label
	for _, store := range []string{"records", "journal", "control"} {
		if err := os.Mkdir(filepath.Join(directory, store), 0o700); err != nil {
			return err
		}
	}
	logPath := filepath.Join(directory, "out")
	plistPath := filepath.Join(directory, "job.plist")
	hashes := make([]string, 0, 3)
	for _, name := range []string{"broker", "role0", "role1"} {
		hash, err := signed(ctx, binary, filepath.Join(directory, name), label+"."+name)
		if err != nil {
			return err
		}
		hashes = append(hashes, hash)
	}
	if len(unique(hashes)) != 3 {
		return fmt.Errorf("role pins were not distinct")
	}
	fmt.Printf("%s %s %v\n", label, modeOrDual(mode), hashes)
	environment := map[string]string{
		"MACH_ROOT": directory, "LABEL": label,
		"BROKER_HASH": hashes[0], "HASHrole0": hashes[1], "HASHrole1": hashes[2],
		"NEGATIVE": mode, "SYSENG_TEST_PROJECT_GIT": gitDir, "TMPDIR": "/private/tmp",
	}
	job := map[string]any{
		"Label": label, "RunAtLoad": true, "KeepAlive": false, "Umask": 0o077,
		"ProgramArguments": []any{filepath.Join(directory, "broker"), "-test.run=^TestMachBroker$",
			"-test.v", "-test.timeout=40s"},
		"EnvironmentVariables": environment,
		"StandardOutPath":      logPath, "StandardErrorPath": logPath,
		"MachServices": map[string]any{label + ".role0": true, label + ".role1": true},
	}
	if err := writePlist(plistPath, job); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !serviceAbsentContext(ctx, target) {
		return fmt.Errorf("preexisting service or unknown launchd state: %s", target)
	}
	var pids []string
	defer func() {
		if data, err := os.ReadFile(logPath); err == nil {
			fmt.Print(string(data))
		}
		cleanupCtx, cancel := newCleanupContext()
		defer cancel()
		var cleanupErr error
		if !serviceAbsentContext(cleanupCtx, target) {
			_, err := runOutputContext(cleanupCtx, 10*time.Second, "/bin/launchctl", "bootout", target)
			cleanupErr = errors.Join(cleanupErr, err)
		}
		confirmed := false
		for attempt := 0; attempt < 60; attempt++ {
			if serviceAbsentContext(cleanupCtx, target) && processesAbsent(cleanupCtx, pids) {
				fmt.Println("verified teardown", target)
				confirmed = true
				break
			}
			if cleanupCtx.Err() != nil {
				break
			}
			timer := time.NewTimer(100 * time.Millisecond)
			select {
			case <-cleanupCtx.Done():
				timer.Stop()
			case <-timer.C:
			}
		}
		if !confirmed {
			cleanupErr = errors.Join(cleanupErr, fmt.Errorf("unconfirmed teardown %s", target))
		}
		result = combineCleanupErrors(result, cleanupErr, nil)
	}()
	if _, err := runOutputContext(ctx, 10*time.Second, "/bin/launchctl", "bootstrap", domain, plistPath); err != nil {
		return err
	}

	var data string
	for range 430 {
		if err := ctx.Err(); err != nil {
			return err
		}
		if bytes, err := os.ReadFile(logPath); err == nil {
			data = string(bytes)
		}
		if match := launchedPIDs.FindStringSubmatch(data); match != nil && len(pids) == 0 {
			pids = match[1:]
			if len(unique(pids)) != 3 {
				return fmt.Errorf("launch reported duplicate role process IDs")
			}
			printed, err := runOutputContext(ctx, 3*time.Second, "/bin/launchctl", "print", target)
			if err != nil || !strings.Contains(printed, "pid = "+pids[0]+"\n") {
				return fmt.Errorf("launch PID was not confirmed: %v", err)
			}
			expectedPaths := []string{
				filepath.Join(directory, "broker"),
				filepath.Join(directory, "role0"),
				filepath.Join(directory, "role1"),
			}
			for index, pid := range pids {
				if err := requireProcess(ctx, pid, pids[0], expectedPaths[index], index > 0); err != nil {
					return err
				}
			}
			if err := os.WriteFile(filepath.Join(directory, "checked"), nil, 0o600); err != nil {
				return err
			}
		}
		if strings.Contains(data, "\nPASS\n") || strings.Contains(data, "FAIL") {
			break
		}
		timer := time.NewTimer(100 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	if len(pids) == 0 || !strings.Contains(data, "\nPASS\n") {
		return fmt.Errorf("Mach job failed")
	}
	if mode != "" && mode != "duplicate" {
		if !strings.Contains(data, "terminal refusal "+mode) {
			return fmt.Errorf("negative Mach case %s did not refuse before provisioning", mode)
		}
		if err := requireMissing(filepath.Join(directory, "records", "state.sqlite")); err != nil {
			return fmt.Errorf("negative Mach case %s: %w", mode, err)
		}
		return nil
	}
	control := "replay and loss refused"
	if mode == "duplicate" {
		control = "terminal duplicate refusal"
	}
	if !strings.Contains(data, "gateway denied closed") || !strings.Contains(data, control) {
		return fmt.Errorf("Mach denial controls missing: %s", control)
	}
	return inspectStores(directory)
}

func signed(ctx context.Context, binary, destination, identifier string) (string, error) {
	data, err := os.ReadFile(binary)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(destination, data, 0o700); err != nil {
		return "", err
	}
	if err := os.Chmod(destination, 0o700); err != nil {
		return "", err
	}
	if _, err := runOutputContext(ctx, 30*time.Second, "/usr/bin/codesign", "--force", "--sign", "-",
		"--timestamp=none", "-i", identifier, destination); err != nil {
		return "", err
	}
	if _, err := runOutputContext(ctx, 30*time.Second, "/usr/bin/codesign", "--verify", "--strict", destination); err != nil {
		return "", err
	}
	details, err := runOutputContext(ctx, 30*time.Second, "/usr/bin/codesign", "-dvvv", destination)
	if err != nil {
		return "", err
	}
	match := codeDirectoryHash.FindStringSubmatch(details)
	if len(match) != 2 {
		return "", fmt.Errorf("codesign returned no CDHash for %s", destination)
	}
	return match[1], nil
}

type storeCheck struct {
	store  string
	query  string
	expect int
}

func inspectStores(directory string) error {
	checks := []storeCheck{
		{"journal", "select count(*)=1 and count(retained)=0 from first_needs", 1},
		{"control", "select count(*)=1 and count(spent)=0 and count(receipt)=0 from activation", 1},
		{"records", "select count(*) from project_records where record_type in " +
			"('design','design-version','uc01-draft-stage-schedule','uc01-first-settlement','uc01-first-consumed')", 0},
	}
	for _, check := range checks {
		path := filepath.Join(directory, check.store, "state.sqlite")
		database, err := sql.Open("sqlite", readOnlySQLiteURL(path))
		if err != nil {
			return err
		}
		database.SetMaxOpenConns(1)
		var got int
		err = database.QueryRow(check.query).Scan(&got)
		closeErr := database.Close()
		if err != nil {
			return fmt.Errorf("read %s store: %w", check.store, err)
		}
		if closeErr != nil {
			return closeErr
		}
		if got != check.expect {
			return fmt.Errorf("%s readback = %d, want %d", check.store, got, check.expect)
		}
	}
	fmt.Println("independent read verified no reservation, spend or Design")
	return nil
}

func readOnlySQLiteURL(path string) string {
	return "file://" + filepath.ToSlash(path) + "?mode=ro"
}

func writePlist(path string, value any) error {
	var output bytes.Buffer
	output.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	output.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" ")
	output.WriteString("\"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	output.WriteString("<plist version=\"1.0\">\n")
	if err := writePlistValue(&output, value); err != nil {
		return err
	}
	output.WriteString("\n</plist>\n")
	return os.WriteFile(path, output.Bytes(), 0o600)
}

func writePlistValue(output *bytes.Buffer, value any) error {
	switch value := value.(type) {
	case string:
		output.WriteString("<string>")
		if err := xml.EscapeText(output, []byte(value)); err != nil {
			return err
		}
		output.WriteString("</string>")
	case bool:
		if value {
			output.WriteString("<true/>")
		} else {
			output.WriteString("<false/>")
		}
	case int:
		output.WriteString("<integer>" + strconv.Itoa(value) + "</integer>")
	case []any:
		output.WriteString("<array>")
		for _, item := range value {
			if err := writePlistValue(output, item); err != nil {
				return err
			}
		}
		output.WriteString("</array>")
	case map[string]any:
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		output.WriteString("<dict>")
		for _, key := range keys {
			output.WriteString("<key>")
			if err := xml.EscapeText(output, []byte(key)); err != nil {
				return err
			}
			output.WriteString("</key>")
			if err := writePlistValue(output, value[key]); err != nil {
				return err
			}
		}
		output.WriteString("</dict>")
	case map[string]string:
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		output.WriteString("<dict>")
		for _, key := range keys {
			output.WriteString("<key>")
			if err := xml.EscapeText(output, []byte(key)); err != nil {
				return err
			}
			output.WriteString("</key><string>")
			if err := xml.EscapeText(output, []byte(value[key])); err != nil {
				return err
			}
			output.WriteString("</string>")
		}
		output.WriteString("</dict>")
	default:
		return fmt.Errorf("unsupported plist value %T", value)
	}
	return nil
}

func serviceAbsentContext(ctx context.Context, target string) bool {
	if ctx.Err() != nil {
		return false
	}
	output, err := runOutputContext(ctx, 3*time.Second, "/bin/launchctl", "print", target)
	if ctx.Err() != nil {
		return false
	}
	exitCode := 0
	if err != nil {
		var processError *exec.ExitError
		if errors.As(err, &processError) {
			exitCode = processError.ExitCode()
		} else {
			return false
		}
	}
	return serviceAbsentResult(exitCode, output)
}

func serviceAbsentResult(exitCode int, output string) bool {
	return exitCode != 0 && strings.Contains(output, "Could not find service")
}

func requireProcess(ctx context.Context, pid, brokerPID, expectedPath string, checkParent bool) error {
	output, err := runOutputContext(ctx, 3*time.Second, "/bin/ps", "-p", pid, "-o", "uid=,ppid=,comm=")
	if err != nil {
		return err
	}
	uidText, parent, path, ok := splitProcessIdentity(output)
	if !ok {
		return fmt.Errorf("cannot inspect PID %s", pid)
	}
	uid, err := strconv.Atoi(uidText)
	if err != nil || uid != os.Geteuid() {
		return fmt.Errorf("PID %s has unexpected effective UID", pid)
	}
	if checkParent && parent != brokerPID {
		return fmt.Errorf("role PID %s parent=%s, want %s", pid, parent, brokerPID)
	}
	if path != expectedPath {
		return fmt.Errorf("PID %s path=%s, want %s", pid, path, expectedPath)
	}
	return nil
}

func splitProcessIdentity(output string) (uid, parent, command string, ok bool) {
	text := strings.TrimSpace(output)
	first := strings.IndexFunc(text, unicode.IsSpace)
	if first < 0 {
		return "", "", "", false
	}
	uid = text[:first]
	text = strings.TrimLeftFunc(text[first:], unicode.IsSpace)
	second := strings.IndexFunc(text, unicode.IsSpace)
	if second < 0 {
		return "", "", "", false
	}
	parent = text[:second]
	command = strings.TrimLeftFunc(text[second:], unicode.IsSpace)
	return uid, parent, command, command != ""
}

func newCleanupContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 20*time.Second)
}

func combineCleanupErrors(prior, bootout, unconfirmed error) error {
	return errors.Join(prior, bootout, unconfirmed)
}

func processesAbsent(ctx context.Context, pids []string) bool {
	for _, pid := range pids {
		if ctx.Err() != nil {
			return false
		}
		command := exec.CommandContext(ctx, "/bin/ps", "-p", pid)
		if err := command.Run(); err == nil {
			return false
		} else {
			var processError *exec.ExitError
			if !errors.As(err, &processError) || processError.ExitCode() != 1 {
				return false
			}
		}
	}
	return true
}

func randomLabel() (string, error) {
	var random [10]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	return "local.syseng.q" + hex.EncodeToString(random[:]), nil
}

func modeOrDual(mode string) string {
	if mode == "" {
		return "dual"
	}
	return mode
}

func unique(values []string) map[string]bool {
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		seen[value] = true
	}
	return seen
}

func requireMissing(path string) error {
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("cannot confirm absence of %s: %w", path, err)
	}
	return fmt.Errorf("unexpected file exists: %s", path)
}

func runOutputContext(parent context.Context, timeout time.Duration, executable string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	command := exec.CommandContext(ctx, executable, args...)
	output, err := command.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("%s: %w: %s", executable, err, strings.TrimSpace(string(output)))
	}
	return string(output), nil
}
