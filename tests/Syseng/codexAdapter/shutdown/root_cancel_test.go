package shutdown_test

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	workflowcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	codexadapter "github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

const (
	protocolVersion = "2025-11-25"
	toolName        = "syseng_generate_source"
	childModeEnv    = "SYSENG_MCP_ROOT_CANCEL_CHILD"
)

func TestMain(m *testing.M) {
	if os.Getenv(childModeEnv) == "1" {
		if err := serveRootCancelChild(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func serveRootCancelChild() error {
	lifetime, cancelLifetime := context.WithCancel(context.Background())
	defer cancelLifetime()

	peerCanceled := make(chan struct{})
	dispatch := func(ctx context.Context, call contracts.AgentCall) (contracts.WorkflowReply, error) {
		request, ok := call.(contracts.GenerateSource)
		if !ok || request.Model.SnapshotKey != "root-cancel" {
			return nil, fmt.Errorf("unexpected typed call %#v", call)
		}
		fmt.Fprintln(os.Stderr, "responder entered")
		fmt.Fprintln(os.Stderr, "server root cancellation requested")
		cancelLifetime()
		<-ctx.Done()
		fmt.Fprintln(os.Stderr, "responder observed cancellation")
		close(peerCanceled)
		language := "Go"
		return contracts.SourceGenerationReply{
			Files:                   modelvalue.List[workflowcontracts.SourceFile]{{Path: "late.go", Contents: "package late\n"}},
			ReplyLanguage:           &language,
			ReturnedFiles:           modelvalue.List[string]{"late.go"},
			RemainingImplementation: modelvalue.List[string]{},
			AffectedParts:           modelvalue.List[string]{"UC05"},
			UnresolvedDependencies:  modelvalue.List[string]{},
			Blockers:                modelvalue.List[string]{},
		}, nil
	}
	serveErr := codexadapter.ServeSourceGenerationMCP(lifetime, true, dispatch)
	select {
	case <-peerCanceled:
		return nil
	case <-time.After(3 * time.Second):
		return fmt.Errorf("server stopped before canceling the active responder: %v", serveErr)
	}
}

type recorder struct {
	mu   sync.Mutex
	data bytes.Buffer
}

func (r *recorder) Write(data []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.data.Write(data)
}

func (r *recorder) Bytes() []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return bytes.Clone(r.data.Bytes())
}

type pipeWriter struct {
	io.Writer
	io.Closer
}

type closeOnce struct {
	closer io.Closer
	once   sync.Once
	err    error
}

func (c *closeOnce) Close() error {
	c.once.Do(func() { c.err = c.closer.Close() })
	return c.err
}

type callOutcome struct {
	result *mcp.CallToolResult
	err    error
}

func TestNativeMCPRootCancellationCancelsInvocationBeforeProcessExit(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	var cmd *exec.Cmd
	var session *mcp.ClientSession
	t.Cleanup(func() {
		cancel()
		if session != nil {
			_ = session.Close()
		}
		if cmd != nil && cmd.Process != nil && cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	cmd = exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), childModeEnv+"=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	events := make(chan string, 8)
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			events <- scanner.Text()
		}
		close(events)
	}()
	received := &recorder{}
	transport := &mcp.IOTransport{
		Reader: io.NopCloser(io.TeeReader(stdout, received)),
		Writer: pipeWriter{Writer: stdin, Closer: &closeOnce{closer: stdin}},
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "codexAdapter", Version: "1"}, nil)
	session, err = client.Connect(ctx, transport, &mcp.ClientSessionOptions{ProtocolVersion: protocolVersion})
	if err != nil {
		t.Fatalf("connect to native endpoint: %v", err)
	}
	listed, err := session.ListTools(ctx, nil)
	if err != nil || len(listed.Tools) != 1 || listed.Tools[0].Name != toolName {
		t.Fatalf("tools/list = %#v, error = %v", listed, err)
	}

	request := contracts.GenerateSource{
		Model:          contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: "root-cancel"},
		TargetLanguage: "Go",
	}
	callDone := make(chan callOutcome, 1)
	go func() {
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: toolName, Arguments: request})
		callDone <- callOutcome{result: result, err: err}
	}()
	waitEvent(t, ctx, events, "responder entered")
	waitEvent(t, ctx, events, "server root cancellation requested")
	cancelWait, stopWaiting := context.WithTimeout(context.Background(), 4*time.Second)
	defer stopWaiting()
	waitEvent(t, cancelWait, events, "responder observed cancellation")

	// Keep stdin open through session EOF and process Wait; root cancellation must stop stdio itself.
	if err := session.Wait(); err != nil {
		t.Fatalf("wait for MCP session EOF: %v", err)
	}
	if ctx.Err() != nil {
		t.Fatalf("client request context was canceled: %v", ctx.Err())
	}
	var outcome callOutcome
	select {
	case outcome = <-callDone:
	case <-ctx.Done():
		t.Fatal("tool call did not return after session EOF")
	}
	if outcome.err == nil && (outcome.result == nil || !outcome.result.IsError || outcome.result.StructuredContent != nil) {
		t.Fatalf("root-canceled call returned a late structured result: %#v", outcome.result)
	}
	if bytes.Contains(received.Bytes(), []byte("late.go")) {
		t.Fatalf("late generated file crossed the native wire: %s", received.Bytes())
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("root-canceled endpoint process: %v", err)
	}
}

func waitEvent(t *testing.T, ctx context.Context, events <-chan string, want string) {
	t.Helper()
	select {
	case got := <-events:
		if got != want {
			t.Fatalf("child event = %q, want %q", got, want)
		}
		t.Logf("child event: %s", got)
	case <-ctx.Done():
		t.Fatalf("timed out waiting for child event %q", want)
	}
}
