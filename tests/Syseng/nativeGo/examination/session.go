//go:build darwin && arm64

package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unicode/utf8"
)

const rpcTimeout = 90 * time.Second

type appServer struct {
	command   *exec.Cmd
	stdin     io.WriteCloser
	log       *os.File
	responses chan rpcRead
	done      chan struct{}
}

type rpcResponse struct {
	ID       json.RawMessage `json:"id"`
	Result   json.RawMessage `json:"result"`
	Error    json.RawMessage `json:"error"`
	HasError bool
}

type rpcRead struct {
	response rpcResponse
	err      error
}

func writeCodexConfig(home string, args cliArguments) error {
	command, err := json.Marshal(args.binary)
	if err != nil {
		return err
	}
	serverArgs, err := json.Marshal([]string{"host", "-config", args.config})
	if err != nil {
		return err
	}
	config := "[mcp_servers.syseng]\n" +
		"command=" + string(command) + "\n" +
		"args=" + string(serverArgs) + "\n" +
		"startup_timeout_sec=60\n" +
		"tool_timeout_sec=90\n" +
		"[mcp_servers.syseng.env]\n" +
		"SYSENG_ENABLE_NATIVE_DESIGN=\"1\"\n" +
		"SYSENG_ENABLE_MACOS_WORKER=\"1\"\n" +
		"SYSENG_ENABLE_REVIEW_EVIDENCE=\"1\"\n" +
		"SYSENG_ENABLE_NATIVE_UC14=\"1\"\n"
	return os.WriteFile(filepath.Join(home, "config.toml"), []byte(config), 0o600)
}

func withSession(args cliArguments, home string, run func(*appServer) error) (result error) {
	server, err := startAppServer(args.codex, home)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, server.close()) }()
	return run(server)
}

func startAppServer(codex, home string) (*appServer, error) {
	path := os.Getenv("PATH")
	if path == "" {
		return nil, errors.New("PATH is required to start Codex")
	}
	log, err := os.OpenFile(filepath.Join(home, "client.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	command := exec.Command(codex, "app-server", "--listen", "stdio://")
	command.Dir = home
	command.Env = []string{"PATH=" + path, "HOME=" + home, "CODEX_HOME=" + home, "TMPDIR=/private/tmp"}
	command.Stderr = log
	stdin, err := command.StdinPipe()
	if err != nil {
		log.Close()
		return nil, err
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		stdin.Close()
		log.Close()
		return nil, err
	}
	if err := command.Start(); err != nil {
		stdin.Close()
		log.Close()
		return nil, err
	}
	server := &appServer{command: command, stdin: stdin, log: log, responses: make(chan rpcRead, 32), done: make(chan struct{})}
	go server.readResponses(stdout)
	return server, nil
}

func (server *appServer) readResponses(stdout io.Reader) {
	defer close(server.responses)
	reader := bufio.NewReader(stdout)
	for {
		line, err := reader.ReadBytes('\n')
		if errors.Is(err, io.EOF) && len(line) == 0 {
			return
		}
		var frame map[string]json.RawMessage
		if err == nil || errors.Is(err, io.EOF) {
			err = json.Unmarshal(line, &frame)
		}
		if err == nil && (frame == nil || !utf8.Valid(line)) {
			err = errors.New("invalid JSONL response")
		}
		response := rpcResponse{ID: frame["id"], Result: frame["result"], Error: frame["error"]}
		_, response.HasError = frame["error"]
		select {
		case server.responses <- rpcRead{response: response, err: err}:
		case <-server.done:
			return
		}
		if err != nil {
			return
		}
	}
}

func (server *appServer) notify(method string, params any) error {
	_, err := server.exchange(method, params, 0)
	return err
}

func (server *appServer) exchange(method string, params any, id int) (map[string]any, error) {
	frame := map[string]any{"method": method, "params": params}
	if id != 0 {
		frame["id"] = id
	}
	data, err := json.Marshal(frame)
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	_, err = server.stdin.Write(data)
	if err != nil {
		return nil, fmt.Errorf("Codex closed during %s: %w", method, err)
	}
	if id == 0 {
		return nil, nil
	}
	timer := time.NewTimer(rpcTimeout)
	defer timer.Stop()
	for {
		select {
		case read, ok := <-server.responses:
			if !ok || read.err != nil {
				if !ok || errors.Is(read.err, io.EOF) {
					return nil, fmt.Errorf("Codex closed during %s", method)
				}
				return nil, fmt.Errorf("Codex response during %s: %w", method, read.err)
			}
			responseID, err := responseNumber(read.response.ID)
			if err != nil || responseID != id {
				continue
			}
			if read.response.HasError {
				var detail any
				_ = json.Unmarshal(read.response.Error, &detail)
				return nil, fmt.Errorf("Codex %s error: %v", method, detail)
			}
			var result map[string]any
			if err := json.Unmarshal(read.response.Result, &result); err != nil {
				return nil, fmt.Errorf("invalid Codex %s result: %w", method, err)
			}
			return result, nil
		case <-timer.C:
			return nil, fmt.Errorf("Codex %s timed out after %s", method, rpcTimeout)
		}
	}
}

func responseNumber(raw json.RawMessage) (int, error) {
	var number int
	if err := json.Unmarshal(raw, &number); err != nil {
		return 0, err
	}
	return number, nil
}

func (server *appServer) callTool(thread string, id int, tool string, arguments map[string]any) (map[string]any, error) {
	result, err := server.exchange("mcpServer/tool/call", map[string]any{
		"threadId": thread, "server": "syseng", "tool": tool, "arguments": arguments,
	}, id)
	if err != nil {
		return nil, err
	}
	if truthy(result["isError"]) {
		return nil, fmt.Errorf("Codex tool %s returned an error: %v", tool, result)
	}
	structured, ok := result["structuredContent"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("Codex tool %s returned no structured content", tool)
	}
	return structured, nil
}

func (server *appServer) close() error {
	close(server.done)
	_ = server.stdin.Close()
	defer server.log.Close()
	done := make(chan error, 1)
	go func() { done <- server.command.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		_ = server.command.Process.Signal(syscall.SIGTERM)
	}
	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		_ = server.command.Process.Kill()
		return errors.Join(errors.New("Codex app-server failed to shut down"), <-done)
	}
}
