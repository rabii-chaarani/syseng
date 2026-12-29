// Command managed runs the disposable broker tests from the checkout root.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const broker = "./src/Syseng/broker"
const records = broker + "/projectRecords"

func main() {
	suite := flag.String("suite", "owner", "owner, access, storage, renewal or needs")
	race := flag.Bool("race", false, "enable race detection (always on outside owner)")
	count := flag.Int("count", 1, "test repetitions for owner")
	flag.Parse()
	if *count < 1 {
		fmt.Fprintln(os.Stderr, "count must be positive")
		os.Exit(2)
	}
	if flag.NArg() != 0 || (*suite != "owner" && *count != 1) {
		flag.Usage()
		os.Exit(2)
	}
	platform, err := exec.Command("go", "env", "GOOS", "GOARCH", "CGO_ENABLED").Output()
	if err != nil || string(platform) != "darwin\narm64\n1\n" {
		fmt.Fprintln(os.Stderr, "the native interview requires Darwin arm64 with cgo")
		os.Exit(2)
	}
	if err := run(*suite, *race, *count); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(suite string, race bool, count int) error {
	packages := []string{broker}
	pattern, timeout := "", ""
	files := []string{"initializer", "provision", "launch", "projectRecords/provision_records"}
	switch suite {
	case "owner":
		files = []string{"initializer", "controls"}
		pattern, timeout = "^Test(ManagedFirstUse|FirstNeeds)", "120s"
	case "access":
		files = []string{"projectRecords/installed_paths", "projectRecords/acl_test"}
		packages = []string{records}
		pattern = "^Test(InstalledPaths|ControllerSearchGrant)"
	case "storage":
		files = append(files, "projectRecords/native_storage")
		packages = []string{records}
		pattern = "^TestNativeStoragePaths$"
	case "renewal":
		files = append(files, "renewal", "internal/firstneeds/renewal_fence")
		packages = append(packages, broker+"/internal/firstneeds")
		pattern, timeout = "^TestRenewal", "160s"
	case "needs":
		files = append(files, "renewal", "needs_install", "needs_peers", "needs_write")
		pattern, timeout = "^TestNativeNeeds", "5m"
	default:
		return fmt.Errorf("unknown suite %q", suite)
	}
	if suite != "access" && suite != "owner" {
		syscall.Umask(0077)
	}
	const fixtures = "tests/Syseng/broker/managed/"
	replace := map[string]string{}
	for _, file := range files {
		name := strings.TrimPrefix(filepath.Base(file), "native_")
		replace[filepath.Join(broker, file+"_test.go")] = fixtures + name + ".go.txt"
	}
	if suite == "needs" {
		replace[filepath.Join(records, "needs_fixture.go")] = fixtures + "needs_rules.go.txt"
	}
	dir := "/private/tmp"
	if suite == "owner" {
		dir = ""
	}
	scratch, err := os.MkdirTemp(dir, "managed-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)
	spec := filepath.Join(scratch, "overlay.json")
	data, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		return err
	}
	if err := os.WriteFile(spec, data, 0600); err != nil {
		return err
	}
	args := []string{"test", "-mod=readonly", "-overlay", spec, "-v", "-count", strconv.Itoa(count), "-run", pattern}
	if timeout != "" {
		args = append(args, "-timeout="+timeout)
	}
	if race || suite != "owner" {
		args = append(args, "-race")
	}
	cmd := exec.Command("go", append(args, packages...)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
