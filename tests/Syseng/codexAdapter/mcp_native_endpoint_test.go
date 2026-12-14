package codexAdapter_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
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
	nativeMCPProtocol = "2025-11-25"
	nativeMCPTool     = "syseng_generate_source"
	nativeMCPChildEnv = "SYSENG_MCP_NATIVE_CHILD"
)

func TestMain(m *testing.M) {
	if mode := os.Getenv(nativeMCPChildEnv); mode != "" {
		if err := serveNativeChild(mode); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func serveNativeChild(mode string) error {
	enabled := mode != "disabled"
	aLate := make(chan struct{})
	responder := func(ctx context.Context, call contracts.AgentCall) (contracts.WorkflowReply, error) {
		request, ok := call.(contracts.GenerateSource)
		if !ok {
			return nil, fmt.Errorf("request type %T, want GenerateSource", call)
		}
		if request.Model.ModelEntry != "model/system_model.sysml" || request.TargetLanguage != "Go" {
			return nil, fmt.Errorf("unexpected typed request: %#v", request)
		}
		key := request.Model.SnapshotKey
		fmt.Fprintf(os.Stderr, "%s entered peer\n", key)
		switch key {
		case "A":
			<-ctx.Done()
			fmt.Fprintln(os.Stderr, "A peer observed cancellation")
			close(aLate)
			fmt.Fprintln(os.Stderr, "A peer attempted late success")
			return nativeReply("A-late"), nil
		case "B":
			<-aLate
			return nativeReply("B"), nil
		case "C":
			return nativeBlocker(), nil
		case "peer-error":
			return nil, errors.New("controlled responder failed")
		case "invalid":
			return nativeReply("SHOULD_NOT_DISPATCH"), nil
		default:
			return nil, fmt.Errorf("unexpected snapshot key %q", key)
		}
	}
	return codexadapter.ServeSourceGenerationMCP(context.Background(), enabled, responder)
}

func nativeReply(key string) contracts.SourceGenerationReply {
	path := key + ".go"
	language := "Go"
	return contracts.SourceGenerationReply{
		Files:                   modelvalue.List[workflowcontracts.SourceFile]{{Path: path, Contents: "package sample\n"}},
		ReplyLanguage:           &language,
		ReturnedFiles:           modelvalue.List[string]{path},
		RemainingImplementation: modelvalue.List[string]{},
		AffectedParts:           modelvalue.List[string]{"UC05"},
		UnresolvedDependencies:  modelvalue.List[string]{},
		Blockers:                modelvalue.List[string]{},
	}
}

func nativeBlocker() contracts.SourceGenerationReply {
	return contracts.SourceGenerationReply{
		Files:                   modelvalue.List[workflowcontracts.SourceFile]{},
		ReturnedFiles:           modelvalue.List[string]{},
		RemainingImplementation: modelvalue.List[string]{},
		AffectedParts:           modelvalue.List[string]{},
		UnresolvedDependencies:  modelvalue.List[string]{},
		Blockers:                modelvalue.List[string]{"modeled blocker"},
		Incomplete:              true,
	}
}

type nativeRecorder struct {
	mu   sync.Mutex
	data bytes.Buffer
}

func (r *nativeRecorder) Write(data []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.data.Write(data)
}

func (r *nativeRecorder) Bytes() []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	return bytes.Clone(r.data.Bytes())
}

type nativePipeWriter struct {
	io.Writer
	io.Closer
}

type nativeCloseOnce struct {
	closer io.Closer
	once   sync.Once
	err    error
}

func (c *nativeCloseOnce) Close() error {
	c.once.Do(func() { c.err = c.closer.Close() })
	return c.err
}

func startNativeSession(t *testing.T, ctx context.Context, instance, mode string) (*mcp.ClientSession, *exec.Cmd, *nativeRecorder, *nativeRecorder, <-chan string) {
	t.Helper()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), nativeMCPChildEnv+"="+mode)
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
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})

	sent, received := &nativeRecorder{}, &nativeRecorder{}
	events := make(chan string, 16)
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			events <- scanner.Text()
		}
		close(events)
	}()
	transport := &mcp.IOTransport{
		Reader: io.NopCloser(io.TeeReader(stdout, received)),
		Writer: nativePipeWriter{Writer: io.MultiWriter(sent, stdin), Closer: &nativeCloseOnce{closer: stdin}},
	}
	client := mcp.NewClient(&mcp.Implementation{Name: instance, Version: "1"}, nil)
	session, err := client.Connect(ctx, transport, &mcp.ClientSessionOptions{ProtocolVersion: nativeMCPProtocol})
	if err != nil {
		t.Fatalf("connect native %s endpoint: %v", instance, err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session, cmd, sent, received, events
}

func waitNativeEvent(t *testing.T, ctx context.Context, events <-chan string, want string) {
	t.Helper()
	select {
	case got := <-events:
		if got != want {
			t.Fatalf("native peer event = %q, want %q", got, want)
		}
	case <-ctx.Done():
		t.Fatalf("timed out waiting for native peer event %q", want)
	}
}

func nativeArgs(key string) contracts.GenerateSource {
	return contracts.GenerateSource{
		Model:          contracts.ModelSelection{ModelEntry: "model/system_model.sysml", SnapshotKey: key},
		TargetLanguage: "Go",
	}
}

func assertNativeReply(t *testing.T, got *mcp.CallToolResult, want contracts.SourceGenerationReply) {
	t.Helper()
	if got == nil || got.IsError {
		t.Fatalf("native tool result = %#v, want typed success", got)
	}
	structured, err := json.Marshal(got.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var typed contracts.SourceGenerationReply
	if err := json.Unmarshal(structured, &typed); err != nil {
		t.Fatalf("decode structured content: %v", err)
	}
	if !reflect.DeepEqual(typed, want) {
		t.Fatalf("structured content = %#v, want %#v", typed, want)
	}
	wantText, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Content) != 1 {
		t.Fatalf("content count = %d, want 1", len(got.Content))
	}
	text, ok := got.Content[0].(*mcp.TextContent)
	if !ok || text.Text != string(wantText) {
		t.Fatalf("text content = %#v, want %s", got.Content[0], wantText)
	}
}

func TestNativeMCPSourceGenerationEndpoint(t *testing.T) {
	for _, instance := range []string{"codexAdapter", "claudeCodeAdapter"} {
		t.Run(instance, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			session, cmd, sent, received, events := startNativeSession(t, ctx, instance, "enabled")
			if got := session.InitializeResult().ProtocolVersion; got != nativeMCPProtocol {
				t.Fatalf("negotiated protocol = %q, want %q", got, nativeMCPProtocol)
			}
			listed, err := session.ListTools(ctx, nil)
			if err != nil || len(listed.Tools) != 1 || listed.Tools[0].Name != nativeMCPTool {
				t.Fatalf("tools/list = %#v, error = %v", listed, err)
			}
			schema, err := json.Marshal(listed.Tools[0].InputSchema)
			if err != nil || !bytes.Contains(schema, []byte(`"targetLanguage"`)) || !bytes.Contains(schema, []byte(`"additionalProperties":false`)) {
				t.Fatalf("tool schema = %s, error = %v, missing the modeled caller-owned fields", schema, err)
			}
			if result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "syseng_unknown", Arguments: json.RawMessage(`{}`)}); err == nil || result != nil {
				t.Fatalf("unknown tool call = %#v, error = %v, want SDK protocol error", result, err)
			}

			for name, raw := range map[string]string{
				"duplicate field": `{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"invalid"},"targetLanguage":"Go","targetLanguage":"Rust"}`,
				"case alias":      `{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"invalid"},"TargetLanguage":"Go"}`,
				"identity input":  `{"model":{"modelEntry":"model/system_model.sysml","snapshotKey":"invalid"},"targetLanguage":"Go","attempt":{"caller":{"principalId":"forged"}}}`,
			} {
				result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: nativeMCPTool, Arguments: json.RawMessage(raw)})
				if err == nil && (result == nil || !result.IsError || result.StructuredContent != nil) {
					t.Errorf("%s: result = %#v, error = %v, want a content-free tool error", name, result, err)
				}
			}

			aCtx, cancelA := context.WithCancel(ctx)
			defer cancelA()
			aResult := make(chan struct {
				result *mcp.CallToolResult
				err    error
			}, 1)
			go func() {
				result, err := session.CallTool(aCtx, &mcp.CallToolParams{Name: nativeMCPTool, Arguments: nativeArgs("A")})
				aResult <- struct {
					result *mcp.CallToolResult
					err    error
				}{result, err}
			}()
			waitNativeEvent(t, ctx, events, "A entered peer")

			bResult := make(chan struct {
				result *mcp.CallToolResult
				err    error
			}, 1)
			go func() {
				result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: nativeMCPTool, Arguments: nativeArgs("B")})
				bResult <- struct {
					result *mcp.CallToolResult
					err    error
				}{result, err}
			}()
			waitNativeEvent(t, ctx, events, "B entered peer")
			cancelA()
			if result := <-aResult; !errors.Is(result.err, context.Canceled) || result.result != nil {
				t.Fatalf("canceled call result = %#v, want context.Canceled and no result", result)
			}
			waitNativeEvent(t, ctx, events, "A peer observed cancellation")
			waitNativeEvent(t, ctx, events, "A peer attempted late success")
			if result := <-bResult; result.err != nil {
				t.Fatalf("overlapping B call: %v", result.err)
			} else {
				assertNativeReply(t, result.result, nativeReply("B"))
			}

			cResult, err := session.CallTool(ctx, &mcp.CallToolParams{Name: nativeMCPTool, Arguments: nativeArgs("C")})
			if err != nil || cResult == nil || cResult.IsError {
				t.Fatalf("later C call = %#v, error = %v", cResult, err)
			}
			wantBlocker := nativeBlocker()
			var blocker contracts.SourceGenerationReply
			data, err := json.Marshal(cResult.StructuredContent)
			if err != nil || json.Unmarshal(data, &blocker) != nil || !reflect.DeepEqual(blocker, wantBlocker) {
				t.Fatalf("modeled blocker structured content = %s, error = %v", data, err)
			}
			wantText, _ := json.Marshal(wantBlocker)
			if len(cResult.Content) != 1 {
				t.Fatalf("modeled blocker content = %#v, want one text block", cResult.Content)
			}
			blockerText, ok := cResult.Content[0].(*mcp.TextContent)
			if !ok || blockerText.Text != string(wantText) {
				t.Fatalf("modeled blocker text = %#v, want %s", cResult.Content, wantText)
			}
			waitNativeEvent(t, ctx, events, "C entered peer")
			peerFailure, err := session.CallTool(ctx, &mcp.CallToolParams{Name: nativeMCPTool, Arguments: nativeArgs("peer-error")})
			if err != nil || peerFailure == nil || !peerFailure.IsError || peerFailure.StructuredContent != nil || len(peerFailure.Content) != 1 {
				t.Fatalf("peer failure = %#v, error = %v, want content-only tool error", peerFailure, err)
			}
			if text, ok := peerFailure.Content[0].(*mcp.TextContent); !ok || text.Text != "controlled responder failed" {
				t.Fatalf("peer failure content = %#v", peerFailure.Content)
			}
			waitNativeEvent(t, ctx, events, "peer-error entered peer")

			if bytes.Contains(received.Bytes(), []byte("A-late.go")) || bytes.Contains(received.Bytes(), []byte("SHOULD_NOT_DISPATCH.go")) {
				t.Fatalf("late or rejected files crossed the MCP wire: %s", received.Bytes())
			}
			if err := session.Close(); err != nil {
				t.Fatal(err)
			}
			if err := session.Wait(); err != nil {
				t.Fatal(err)
			}
			if err := cmd.Wait(); err != nil {
				t.Fatalf("native endpoint child: %v", err)
			}
			sentFrames := nativeFrames(t, sent.Bytes())
			receivedFrames := nativeFrames(t, received.Bytes())
			initialize := nativeRequest(t, sentFrames, "initialize", "")
			if !bytes.Contains(initialize.Params, []byte(`"protocolVersion":"2025-11-25"`)) {
				t.Fatalf("initialize parameters = %s", initialize.Params)
			}
			if response := nativeResponse(receivedFrames, initialize.ID); !bytes.Contains(response, []byte(`"protocolVersion":"2025-11-25"`)) {
				t.Fatalf("initialize response = %s", response)
			}
			_ = nativeRequest(t, sentFrames, "tools/list", "")
			for _, key := range []string{"B", "C"} {
				request := nativeRequest(t, sentFrames, "tools/call", key)
				if len(nativeResponse(receivedFrames, request.ID)) == 0 {
					t.Fatalf("missing raw response for %s request %s", key, request.ID)
				}
			}
			aRequest := nativeRequest(t, sentFrames, "tools/call", "A")
			cancelNotice := nativeRequest(t, sentFrames, "notifications/cancelled", "")
			var notice struct {
				RequestID json.RawMessage `json:"requestId"`
			}
			if err := json.Unmarshal(cancelNotice.Params, &notice); err != nil || !bytes.Equal(notice.RequestID, aRequest.ID) {
				t.Fatalf("cancellation request id = %s, want A id %s, error = %v", notice.RequestID, aRequest.ID, err)
			}
			if late := nativeResponse(receivedFrames, aRequest.ID); len(late) > 0 && (bytes.Contains(late, []byte("A-late")) || bytes.Contains(late, []byte("A-late.go"))) {
				t.Fatalf("late A response crossed the native wire: %s", late)
			}
		})
	}
}

func TestNativeMCPSourceGenerationDisabled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	session, cmd, _, _, _ := startNativeSession(t, ctx, "codexAdapter", "disabled")
	listed, err := session.ListTools(ctx, nil)
	if err != nil || len(listed.Tools) != 0 {
		t.Fatalf("disabled tools/list = %#v, error = %v", listed, err)
	}
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: nativeMCPTool, Arguments: nativeArgs("A")})
	if err == nil || result != nil {
		t.Fatalf("disabled tool call = %#v, error = %v, want SDK protocol error", result, err)
	}
	_ = session.Close()
	if err := session.Wait(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("disabled endpoint child: %v", err)
	}
}

type nativeWireFrame struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
}

func nativeFrames(t *testing.T, data []byte) []nativeWireFrame {
	t.Helper()
	var frames []nativeWireFrame
	for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var frame nativeWireFrame
		if err := json.Unmarshal(line, &frame); err != nil {
			t.Fatalf("decode native frame %q: %v", line, err)
		}
		frames = append(frames, frame)
	}
	return frames
}

func nativeRequest(t *testing.T, frames []nativeWireFrame, method, key string) nativeWireFrame {
	t.Helper()
	for _, frame := range frames {
		if frame.Method == method && (key == "" || bytes.Contains(frame.Params, []byte(`"snapshotKey":"`+key+`"`))) {
			return frame
		}
	}
	t.Fatalf("missing %s request for %q in %#v", method, key, frames)
	return nativeWireFrame{}
}

func nativeResponse(frames []nativeWireFrame, id json.RawMessage) json.RawMessage {
	for _, frame := range frames {
		if bytes.Equal(frame.ID, id) {
			return frame.Result
		}
	}
	return nil
}
