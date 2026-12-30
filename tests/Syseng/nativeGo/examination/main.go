//go:build darwin && arm64

// Command verify_codex_examination validates the UC14 tools across a clean local Codex restart.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"syscall"
)

const (
	examineTool  = "syseng_examine_codebase"
	validateTool = "syseng_validate_drafts"
	description  = "Exercise the deployed UC14 tools through a clean local Codex session."
)

type cliArguments struct {
	codex, binary, config, gitDir, scope, commit string
}

const usageText = "usage: verify_codex_examination.py [-h] --codex CODEX --binary BINARY --config\n                                   CONFIG --git-dir GIT_DIR --scope SCOPE\n                                   --commit COMMIT"

const helpText = usageText + "\n\n" + description + "\n\noptional arguments:\n  -h, --help         show this help message and exit\n  --codex CODEX\n  --binary BINARY\n  --config CONFIG\n  --git-dir GIT_DIR\n  --scope SCOPE\n  --commit COMMIT\n"

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(argv []string, stdout, stderr io.Writer) int {
	oldMask := syscall.Umask(0o077)
	defer syscall.Umask(oldMask)
	args, help, err := parseArguments(argv)
	if err != nil {
		fmt.Fprintln(stderr, usageText)
		fmt.Fprintf(stderr, "verify_codex_examination.py: error: %s\n", err)
		return 2
	}
	if help {
		io.WriteString(stdout, helpText)
		return 0
	}
	if err := verify(args, stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func parseArguments(argv []string) (cliArguments, bool, error) {
	values := map[string]string{}
	for index := 0; index < len(argv); index++ {
		argument := argv[index]
		if argument == "-h" || argument == "--help" {
			return cliArguments{}, true, nil
		}
		name := ""
		for _, candidate := range []string{"--codex", "--binary", "--config", "--git-dir", "--scope", "--commit"} {
			if argument == candidate || strings.HasPrefix(argument, candidate+"=") {
				name = candidate
				break
			}
		}
		if name == "" {
			return cliArguments{}, false, fmt.Errorf("unrecognized arguments: %s", argument)
		}
		value := ""
		if strings.HasPrefix(argument, name+"=") {
			value = strings.TrimPrefix(argument, name+"=")
		} else {
			if index+1 >= len(argv) || strings.HasPrefix(argv[index+1], "--") {
				return cliArguments{}, false, fmt.Errorf("argument %s: expected one argument", name)
			}
			index++
			value = argv[index]
		}
		values[name] = value
	}
	missing := []string{}
	for _, name := range []string{"--codex", "--binary", "--config", "--git-dir", "--scope", "--commit"} {
		if _, ok := values[name]; !ok {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return cliArguments{}, false, fmt.Errorf("the following arguments are required: %s", strings.Join(missing, ", "))
	}
	return cliArguments{
		codex: values["--codex"], binary: values["--binary"], config: values["--config"],
		gitDir: values["--git-dir"], scope: values["--scope"], commit: values["--commit"],
	}, false, nil
}

func verify(args cliArguments, stdout io.Writer) error {
	home, err := os.MkdirTemp("/private/tmp", "syseng-examination-")
	if err != nil {
		return fmt.Errorf("create temporary Codex home: %w", err)
	}
	defer os.RemoveAll(home)
	if err := writeCodexConfig(home, args); err != nil {
		return err
	}
	identity, err := examineSession(args, home, stdout)
	if err != nil {
		return err
	}
	return validateSession(args, home, identity, stdout)
}

func examineSession(args cliArguments, home string, stdout io.Writer) (string, error) {
	var identity string
	err := withSession(args, home, func(server *appServer) error {
		thread, err := discover(server, home, stdout)
		if err != nil {
			return err
		}
		call := func(id int, tool string, arguments map[string]any) (map[string]any, error) {
			return server.callTool(thread, id, tool, arguments)
		}
		request := func(pin, scope string) map[string]any {
			return map[string]any{"repository": map[string]any{"snapshotKey": pin}, "scope": scope}
		}
		for _, check := range []struct {
			id    int
			pin   string
			scope string
		}{{4, "missing", args.scope}, {5, args.commit, "outside"}} {
			rejected, err := call(check.id, examineTool, request(check.pin, check.scope))
			if err != nil {
				return err
			}
			if !truthy(rejected["clarification"]) || nonempty(rejected["examinationId"]) {
				return fmt.Errorf("examination rejection was not preserved: %v", rejected)
			}
		}
		exam, err := call(6, examineTool, request(args.commit, args.scope))
		if err != nil {
			return err
		}
		if stringValue(exam["snapshotId"]) != args.commit || stringValue(exam["scope"]) != args.scope ||
			len(anySlice(exam["citedEvidence"])) == 0 || len(anySlice(exam["gaps"])) == 0 {
			return fmt.Errorf("valid examination reply is incomplete: %v", exam)
		}
		citations := anySlice(exam["citedEvidence"])
		for _, value := range citations {
			citation, ok := value.(string)
			if !ok {
				return fmt.Errorf("invalid cited evidence value %T", value)
			}
			if err := verifyCitation(args.gitDir, args.commit, args.scope, citation); err != nil {
				return err
			}
		}
		identity = stringValue(exam["examinationId"])
		if identity == "" {
			return errors.New("valid examination reply omitted examinationId")
		}
		fmt.Fprintf(stdout, "Scoped Git citations verified %d\n", len(citations))
		return nil
	})
	return identity, err
}

func validateSession(args cliArguments, home, identity string, stdout io.Writer) error {
	return withSession(args, home, func(server *appServer) error {
		thread, err := discover(server, home, stdout)
		if err != nil {
			return err
		}
		drafts := []string{"package Pilot { part p : MissingPilotType; }", "package Pilot { part def Command; }"}
		drafts = append(drafts, drafts[1])
		missing, err := server.callTool(thread, 4, validateTool, map[string]any{"examinationId": "missing", "drafts": drafts})
		if err != nil {
			return err
		}
		receipts, ok := missing["receipts"].([]any)
		if !ok || len(receipts) != 0 || !truthy(missing["clarification"]) {
			return fmt.Errorf("missing examination was not rejected: %v", missing)
		}
		result, err := server.callTool(thread, 5, validateTool, map[string]any{"examinationId": identity, "drafts": drafts})
		if err != nil {
			return err
		}
		rows := anySlice(result["receipts"])
		if len(rows) != len(drafts) {
			return fmt.Errorf("got %d receipts for %d drafts", len(rows), len(drafts))
		}
		statuses := []string{"failed", "passed", "passed"}
		for index, value := range rows {
			row, ok := value.(map[string]any)
			if !ok || row["contents"] != drafts[index] || row["status"] != statuses[index] {
				return fmt.Errorf("invalid receipt %d: %v", index, value)
			}
		}
		if len(anySlice(rows[0].(map[string]any)["findings"])) == 0 {
			return errors.New("failed draft has no findings")
		}
		fmt.Fprintf(stdout, "After Codex restart %s\n", pythonStringList(statuses))
		return nil
	})
}

func discover(server *appServer, home string, stdout io.Writer) (string, error) {
	thread, err := startThread(server, home)
	if err != nil {
		return "", err
	}
	tools, foundServer, err := availableTools(server, thread)
	if err != nil {
		return "", err
	}
	if !foundServer {
		return "", errors.New("SysEng did not start")
	}
	fmt.Fprintf(stdout, "Codex discovered %s\n", pythonStringList(tools))
	if !contains(tools, examineTool) || !contains(tools, validateTool) {
		return "", errors.New("missing UC14 tools")
	}
	return thread, nil
}

func startThread(server *appServer, home string) (string, error) {
	if _, err := server.exchange("initialize", map[string]any{
		"clientInfo":   map[string]any{"name": "syseng-pilot", "version": "1.0"},
		"capabilities": map[string]any{"experimentalApi": true},
	}, 1); err != nil {
		return "", err
	}
	if err := server.notify("initialized", map[string]any{}); err != nil {
		return "", err
	}
	result, err := server.exchange("thread/start", map[string]any{
		"cwd": home, "ephemeral": true, "approvalPolicy": "never", "sandbox": "read-only",
	}, 2)
	if err != nil {
		return "", err
	}
	thread, ok := result["thread"].(map[string]any)
	if !ok || stringValue(thread["id"]) == "" {
		return "", errors.New("Codex did not return a thread id")
	}
	return stringValue(thread["id"]), nil
}

func availableTools(server *appServer, thread string) ([]string, bool, error) {
	result, err := server.exchange("mcpServerStatus/list", map[string]any{"threadId": thread}, 3)
	if err != nil {
		return nil, false, err
	}
	data, ok := result["data"]
	if !ok {
		return nil, false, errors.New("Codex returned no MCP server status data")
	}
	servers, ok := data.([]any)
	if !ok {
		return nil, false, errors.New("Codex returned invalid MCP server status data")
	}
	for _, value := range servers {
		item, ok := value.(map[string]any)
		if !ok || item["name"] != "syseng" {
			continue
		}
		var tools []string
		switch available := item["tools"].(type) {
		case map[string]any:
			for name := range available {
				tools = append(tools, name)
			}
		case []any:
			for _, tool := range available {
				if name, ok := tool.(string); ok {
					tools = append(tools, name)
				}
			}
		default:
			return nil, true, errors.New("Codex returned invalid SysEng tool status")
		}
		slices.Sort(tools)
		return tools, true, nil
	}
	return nil, false, nil
}

func anySlice(value any) []any {
	items, _ := value.([]any)
	return items
}

func stringValue(value any) string {
	result, _ := value.(string)
	return result
}

func nonempty(value any) bool {
	if value == nil {
		return false
	}
	if text, ok := value.(string); ok {
		return text != ""
	}
	return true
}

func truthy(value any) bool {
	switch value := value.(type) {
	case nil:
		return false
	case float64:
		return value != 0
	case bool:
		return value
	case string:
		return value != ""
	case []any:
		return len(value) > 0
	case map[string]any:
		return len(value) > 0
	default:
		return true
	}
}

func contains(items []string, value string) bool {
	for _, item := range items {
		if item == value {
			return true
		}
	}
	return false
}

func pythonStringList(items []string) string {
	quoted := make([]string, len(items))
	for index, item := range items {
		quoted[index] = "'" + strings.ReplaceAll(item, "'", "\\'") + "'"
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}
