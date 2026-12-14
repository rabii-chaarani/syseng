package mcpRelay_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	hostprofile "github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
)

const protocolVersion = "2025-11-25"

type relayInput struct {
	Value string `json:"value"`
}

type relayOutput struct {
	Value string `json:"value"`
}

type capturedReadCloser struct {
	r     io.Reader
	c     io.Closer
	onEOF chan struct{}
	eof   sync.Once
	mu    sync.Mutex
	b     bytes.Buffer
}

func (c *capturedReadCloser) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if err == io.EOF && n == 0 && c.onEOF != nil {
		c.eof.Do(func() { close(c.onEOF) })
	}
	if n > 0 {
		c.mu.Lock()
		_, _ = c.b.Write(p[:n])
		c.mu.Unlock()
	}
	return n, err
}

func (c *capturedReadCloser) Close() error { return c.c.Close() }

func (c *capturedReadCloser) bytes() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return bytes.Clone(c.b.Bytes())
}

type capturedWriteCloser struct {
	w  io.Writer
	c  io.Closer
	mu sync.Mutex
	b  bytes.Buffer
}

func (c *capturedWriteCloser) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	if n > 0 {
		c.mu.Lock()
		_, _ = c.b.Write(p[:n])
		c.mu.Unlock()
	}
	return n, err
}

func (c *capturedWriteCloser) Close() error { return c.c.Close() }

func (c *capturedWriteCloser) bytes() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return bytes.Clone(c.b.Bytes())
}

func TestMCPRelaySDKNativeFlowAndExactFrames(t *testing.T) {
	for _, profile := range []string{"codex", "claude"} {
		t.Run(profile, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			clientConn, relayHostConn := net.Pipe()
			serverReader, relayAdapterWriter := io.Pipe()
			relayAdapterReader, serverWriter := io.Pipe()
			hostIn := &capturedReadCloser{r: relayHostConn, c: relayHostConn}
			hostOut := &capturedWriteCloser{w: relayHostConn, c: relayHostConn}
			adapterIn := &capturedReadCloser{r: relayAdapterReader, c: relayAdapterReader}
			adapterOut := &capturedWriteCloser{w: relayAdapterWriter, c: relayAdapterWriter}

			relayDone := make(chan error, 1)
			observerEvents := make(chan hostprofile.MCPToolCallObservation, 16)
			holdObserved := make(chan jsonrpc.ID, 1)
			holdCanceled := make(chan jsonrpc.ID, 1)
			lateObserverStarted := make(chan jsonrpc.ID, 1)
			lateObserverFinished := make(chan jsonrpc.ID, 1)
			lateObserverCanceled := make(chan jsonrpc.ID, 1)
			releaseLateObserver := make(chan struct{})
			observerReturned := make(chan struct{}, 16)
			observer := func(callCtx context.Context, call hostprofile.MCPToolCallObservation) error {
				observerEvents <- call
				switch observedValue(call.Frame) {
				case "hold":
					holdObserved <- call.RequestID
					<-callCtx.Done()
					holdCanceled <- call.RequestID
				case "observe-after-response":
					lateObserverStarted <- call.RequestID
					select {
					case <-releaseLateObserver:
						lateObserverFinished <- call.RequestID
					case <-callCtx.Done():
						lateObserverCanceled <- call.RequestID
					}
				}
				observerReturned <- struct{}{}
				return errors.New("controlled observer unavailable")
			}
			go func() {
				relayDone <- hostprofile.RelayMCP(ctx, hostIn, hostOut, adapterIn, adapterOut, observer)
			}()

			serverCtx, cancelServer := context.WithCancel(ctx)
			server := mcp.NewServer(
				&mcp.Implementation{Name: profile + "-fixture", Version: "1"},
				&mcp.ServerOptions{SupportedProtocolVersions: []string{protocolVersion}, Logger: quietLogger()},
			)
			reverseEntered := make(chan string, 2)
			releaseReverse := map[string]chan struct{}{
				"reverse-A": make(chan struct{}),
				"reverse-B": make(chan struct{}),
			}
			sameEntered := make(chan struct{}, 2)
			releaseSame := []chan struct{}{make(chan struct{}), make(chan struct{}), make(chan struct{})}
			var sameNumber atomic.Int32
			holdHandlerEntered := make(chan struct{}, 1)
			holdHandlerCanceled := make(chan struct{}, 1)
			mcp.AddTool[relayInput, relayOutput](server, &mcp.Tool{Name: "echo"},
				func(callCtx context.Context, _ *mcp.CallToolRequest, input relayInput) (*mcp.CallToolResult, relayOutput, error) {
					switch input.Value {
					case "reverse-A", "reverse-B":
						reverseEntered <- input.Value
						select {
						case <-releaseReverse[input.Value]:
							return nil, relayOutput{Value: input.Value}, nil
						case <-callCtx.Done():
							return nil, relayOutput{}, callCtx.Err()
						}
					case "same":
						n := int(sameNumber.Add(1))
						sameEntered <- struct{}{}
						select {
						case <-releaseSame[n]:
							return nil, relayOutput{Value: fmt.Sprintf("same-%d", n)}, nil
						case <-callCtx.Done():
							return nil, relayOutput{}, callCtx.Err()
						}
					case "hold":
						holdHandlerEntered <- struct{}{}
						<-callCtx.Done()
						holdHandlerCanceled <- struct{}{}
						return nil, relayOutput{}, callCtx.Err()
					default:
						return nil, relayOutput{Value: "reply:" + input.Value}, nil
					}
				})
			mcp.AddTool[relayInput, relayOutput](server, &mcp.Tool{Name: "blocker"},
				func(context.Context, *mcp.CallToolRequest, relayInput) (*mcp.CallToolResult, relayOutput, error) {
					return nil, relayOutput{}, errors.New("modeled blocker")
				})

			serverDone := make(chan error, 1)
			go func() {
				serverDone <- server.Run(serverCtx, &mcp.IOTransport{Reader: serverReader, Writer: serverWriter})
			}()
			client := mcp.NewClient(&mcp.Implementation{Name: profile + "-fixture-client", Version: "1"},
				&mcp.ClientOptions{Logger: quietLogger()})
			session, err := client.Connect(ctx, &mcp.IOTransport{Reader: clientConn, Writer: clientConn}, &mcp.ClientSessionOptions{ProtocolVersion: protocolVersion})
			if err != nil {
				cancelServer()
				_ = clientConn.Close()
				_ = serverReader.Close()
				_ = serverWriter.Close()
				t.Fatalf("native SDK initialize: %v", err)
			}
			pairClosed := false
			defer func() {
				if t.Failed() {
					t.Logf("relay host input: %q", hostIn.bytes())
					t.Logf("relay adapter output: %q", adapterOut.bytes())
					t.Logf("relay adapter input: %q", adapterIn.bytes())
					t.Logf("relay host output: %q", hostOut.bytes())
				}
				if pairClosed {
					return
				}
				_ = session.Close()
				_ = clientConn.Close()
				_ = serverReader.Close()
				_ = serverWriter.Close()
				cancelServer()
			}()

			if got := session.InitializeResult().ProtocolVersion; got != protocolVersion {
				t.Fatalf("negotiated protocol = %q, want %q", got, protocolVersion)
			}
			listed, err := session.ListTools(ctx, nil)
			if err != nil {
				t.Fatalf("native SDK tools/list: %v", err)
			}
			listedNames := map[string]bool{}
			for _, tool := range listed.Tools {
				listedNames[tool.Name] = true
			}
			if !listedNames["echo"] || !listedNames["blocker"] {
				t.Fatalf("tools/list = %#v, want echo and blocker", listed.Tools)
			}

			call := func(callCtx context.Context, name, value string) (*mcp.CallToolResult, error) {
				return session.CallTool(callCtx, &mcp.CallToolParams{Name: name, Arguments: relayInput{Value: value}})
			}
			callDone := func(value string) <-chan struct {
				result *mcp.CallToolResult
				err    error
			} {
				ch := make(chan struct {
					result *mcp.CallToolResult
					err    error
				}, 1)
				go func() {
					result, callErr := call(ctx, "echo", value)
					ch <- struct {
						result *mcp.CallToolResult
						err    error
					}{result, callErr}
				}()
				return ch
			}

			reverseA := callDone("reverse-A")
			waitString(t, ctx, reverseEntered, "reverse-A")
			reverseB := callDone("reverse-B")
			waitString(t, ctx, reverseEntered, "reverse-B")
			close(releaseReverse["reverse-B"])
			resultB := receiveCall(t, ctx, reverseB)
			if got := decodedOutput(t, resultB.result); got.Value != "reverse-B" {
				t.Fatalf("reverse-B output = %#v", got)
			}
			close(releaseReverse["reverse-A"])
			resultA := receiveCall(t, ctx, reverseA)
			if got := decodedOutput(t, resultA.result); got.Value != "reverse-A" {
				t.Fatalf("reverse-A output = %#v", got)
			}

			sameA := callDone("same")
			sameB := callDone("same")
			waitSignal(t, ctx, sameEntered)
			waitSignal(t, ctx, sameEntered)
			close(releaseSame[2])
			close(releaseSame[1])
			_ = receiveCall(t, ctx, sameA)
			_ = receiveCall(t, ctx, sameB)

			blocked, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "blocker", Arguments: relayInput{Value: "blocked"}})
			if err != nil || blocked == nil || !blocked.IsError || len(blocked.Content) == 0 {
				t.Fatalf("modeled blocker = %#v, error = %v, want SDK tool-error result", blocked, err)
			}

			badSchema, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "echo", Arguments: map[string]any{"value": 7}})
			if err != nil || badSchema == nil || !badSchema.IsError {
				t.Fatalf("invalid typed arguments = %#v, error = %v, want SDK-owned tool schema error", badSchema, err)
			}
			afterResponse, err := call(ctx, "echo", "observe-after-response")
			if err != nil || afterResponse == nil || decodedOutput(t, afterResponse).Value != "reply:observe-after-response" {
				t.Fatalf("call with pending independent observation = %#v, error = %v", afterResponse, err)
			}
			lateID := waitSignal(t, ctx, lateObserverStarted)
			select {
			case got := <-lateObserverCanceled:
				t.Fatalf("normal response canceled observer %v (ID %v)", got, lateID)
			case <-time.After(20 * time.Millisecond):
			}
			close(releaseLateObserver)
			if got := waitSignal(t, ctx, lateObserverFinished); got != lateID {
				t.Fatalf("late observation completed for ID %v, want %v", got, lateID)
			}

			holdCtx, cancelHold := context.WithCancel(ctx)
			holdResult := make(chan struct {
				result *mcp.CallToolResult
				err    error
			}, 1)
			go func() {
				result, callErr := call(holdCtx, "echo", "hold")
				holdResult <- struct {
					result *mcp.CallToolResult
					err    error
				}{result, callErr}
			}()
			waitSignal(t, ctx, holdHandlerEntered)
			waitSignal(t, ctx, holdObserved)
			independent, err := call(ctx, "echo", "independent")
			if err != nil || independent == nil || decodedOutput(t, independent).Value != "reply:independent" {
				t.Fatalf("independent call while observer held = %#v, error = %v", independent, err)
			}
			cancelHold()
			holdCall := receiveCall(t, ctx, holdResult)
			if !errors.Is(holdCall.err, context.Canceled) || holdCall.result != nil {
				t.Fatalf("held call cancellation = %#v, want context.Canceled", holdCall)
			}
			waitSignal(t, ctx, holdHandlerCanceled)
			waitSignal(t, ctx, holdCanceled)
			var holdID string
			for _, frame := range decodeFrames(t, hostIn.bytes()) {
				if frame.Method == "tools/call" && observedValue(string(frame.raw)) == "hold" {
					holdID = string(frame.ID)
				}
			}
			if holdID == "" {
				t.Fatal("captured no native ID for the canceled call")
			}
			waitForResponseID(t, ctx, adapterIn.bytes, holdID)
			waitForResponseID(t, ctx, hostOut.bytes, holdID)

			relayErr := closeSDKPair(t, session, clientConn, serverReader, serverWriter, cancelServer, relayDone, serverDone)
			if relayErr != nil {
				t.Fatalf("relay shutdown: %v", relayErr)
			}
			pairClosed = true

			hostToAdapter := hostIn.bytes()
			adapterReceived := adapterOut.bytes()
			serverToHost := adapterIn.bytes()
			hostReceived := hostOut.bytes()
			if !bytes.Equal(hostToAdapter, adapterReceived) {
				t.Fatalf("host frames changed in relay\nfrom host: %s\nto SDK: %s", hostToAdapter, adapterReceived)
			}
			if !bytes.Equal(serverToHost, hostReceived) {
				t.Fatalf("server frames changed in relay\nfrom SDK: %s\nto host: %s", serverToHost, hostReceived)
			}
			requests := decodeFrames(t, hostToAdapter)
			responses := decodeFrames(t, serverToHost)
			var reverseIDs = map[string]string{}
			var sameIDs []string
			initializeFound, listFound := false, false
			for _, frame := range requests {
				switch frame.Method {
				case "initialize":
					initializeFound = bytes.Contains(frame.Params, []byte(`"protocolVersion":"2025-11-25"`))
				case "tools/list":
					listFound = true
				case "tools/call":
					value := observedValue(string(frame.raw))
					if value == "reverse-A" || value == "reverse-B" {
						reverseIDs[value] = string(frame.ID)
					}
					if value == "same" {
						sameIDs = append(sameIDs, string(frame.ID))
					}
				}
			}
			if !initializeFound || !listFound {
				t.Fatalf("captured requests lack 2025-11-25 initialize/tools/list: %#v", requests)
			}
			if len(reverseIDs) != 2 || len(sameIDs) != 2 || sameIDs[0] == sameIDs[1] {
				t.Fatalf("captured call IDs: reverse=%v same=%v", reverseIDs, sameIDs)
			}
			positionA, positionB := responsePosition(responses, reverseIDs["reverse-A"]), responsePosition(responses, reverseIDs["reverse-B"])
			if positionB < 0 || positionA < 0 || positionB >= positionA {
				t.Fatalf("overlapping replies were not reversed: A=%d B=%d responses=%#v", positionA, positionB, responses)
			}
			for _, frame := range requests {
				if frame.Method == "tools/call" && !strings.HasSuffix(string(frame.raw), "\n") {
					t.Fatalf("captured frame lost its delimiter: %q", frame.raw)
				}
			}
			for range 9 {
				call := waitSignal(t, ctx, observerEvents)
				if !strings.HasSuffix(call.Frame, "\n") || call.Tool == "" {
					t.Fatalf("observer did not receive complete native call: %#v", call)
				}
				var message struct {
					Method string          `json:"method"`
					ID     json.RawMessage `json:"id"`
				}
				if err := json.Unmarshal([]byte(call.Frame), &message); err != nil || message.Method != "tools/call" || len(message.ID) == 0 {
					t.Fatalf("observer frame = %q, error = %v", call.Frame, err)
				}
				switch raw := call.RequestID.Raw().(type) {
				case string:
					var got string
					if err := json.Unmarshal(message.ID, &got); err != nil || got != raw {
						t.Fatalf("observer string ID = %#v, frame ID = %s", raw, message.ID)
					}
				case int64:
					var got int64
					if err := json.Unmarshal(message.ID, &got); err != nil || got != raw {
						t.Fatalf("observer integer ID = %#v, frame ID = %s", raw, message.ID)
					}
				default:
					t.Fatalf("observer received unsupported ID type %T", raw)
				}
				if !bytes.Contains(hostToAdapter, []byte(call.Frame)) {
					t.Fatalf("observer frame was not the original forwarded frame: %q", call.Frame)
				}
			}
			for range 9 {
				waitSignal(t, ctx, observerReturned)
			}
		})
	}
}

type decodedFrame struct {
	raw    []byte
	ID     json.RawMessage
	Method string
	Params json.RawMessage
}

func decodeFrames(t *testing.T, data []byte) []decodedFrame {
	t.Helper()
	if len(data) == 0 {
		t.Fatal("captured no protocol frames")
	}
	parts := bytes.SplitAfter(data, []byte("\n"))
	var frames []decodedFrame
	for _, part := range parts {
		if len(part) == 0 {
			continue
		}
		if part[len(part)-1] != '\n' {
			t.Fatalf("frame is missing newline delimiter: %q", part)
		}
		var frame decodedFrame
		frame.raw = bytes.Clone(part)
		var message struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(part, &message); err != nil {
			t.Fatalf("decode captured frame %q: %v", part, err)
		}
		frame.ID, frame.Method, frame.Params = message.ID, message.Method, message.Params
		frames = append(frames, frame)
	}
	return frames
}

func observedValue(raw string) string {
	var message struct {
		Params struct {
			Arguments relayInput `json:"arguments"`
		} `json:"params"`
	}
	_ = json.Unmarshal([]byte(raw), &message)
	return message.Params.Arguments.Value
}

func decodedOutput(t *testing.T, result *mcp.CallToolResult) relayOutput {
	t.Helper()
	if result == nil {
		t.Fatal("tool result is nil")
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var out relayOutput
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode structured tool result %s: %v", data, err)
	}
	return out
}

func responsePosition(frames []decodedFrame, id string) int {
	for i, frame := range frames {
		if len(frame.ID) > 0 && string(frame.ID) == id {
			return i
		}
	}
	return -1
}

func waitForResponseID(t *testing.T, ctx context.Context, snapshot func() []byte, id string) {
	t.Helper()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		if hasResponseID(snapshot(), id) {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("response ID %s did not reach both relay sides: %v", id, ctx.Err())
		case <-ticker.C:
		}
	}
}

func hasResponseID(data []byte, id string) bool {
	for _, frame := range bytes.SplitAfter(data, []byte("\n")) {
		if len(frame) == 0 || frame[len(frame)-1] != '\n' {
			continue
		}
		var message struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		if json.Unmarshal(frame, &message) == nil && message.Method == "" && string(message.ID) == id {
			return true
		}
	}
	return false
}

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func waitSignal[T any](t *testing.T, ctx context.Context, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-ctx.Done():
		t.Fatalf("timed out waiting for controlled signal: %v", ctx.Err())
		var zero T
		return zero
	}
}

func waitString(t *testing.T, ctx context.Context, ch <-chan string, want string) {
	t.Helper()
	if got := waitSignal(t, ctx, ch); got != want {
		t.Fatalf("controlled handler entered %q, want %q", got, want)
	}
}

func receiveCall(t *testing.T, ctx context.Context, ch <-chan struct {
	result *mcp.CallToolResult
	err    error
}) struct {
	result *mcp.CallToolResult
	err    error
} {
	t.Helper()
	return waitSignal(t, ctx, ch)
}

func closeSDKPair(t *testing.T, session *mcp.ClientSession, clientConn net.Conn, serverReader io.Closer, serverWriter io.Closer, cancelServer context.CancelFunc, relayDone, serverDone <-chan error) error {
	t.Helper()
	if err := session.Close(); err != nil {
		t.Errorf("close SDK client session: %v", err)
	}
	_ = session.Wait()
	_ = clientConn.Close()
	select {
	case err := <-relayDone:
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
	case <-time.After(4 * time.Second):
		return errors.New("relay did not finish after client EOF")
	}
	_ = serverReader.Close()
	_ = serverWriter.Close()
	cancelServer()
	select {
	case err := <-serverDone:
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, context.Canceled) {
			return fmt.Errorf("SDK server shutdown: %w", err)
		}
	case <-time.After(4 * time.Second):
		return errors.New("SDK server did not finish")
	}
	return nil
}

type rawRelay struct {
	hostWriter    *io.PipeWriter
	hostReader    *bufio.Reader
	adapterWriter *io.PipeWriter
	adapterReader *bufio.Reader
	hostIn        *capturedReadCloser
	hostOut       *capturedWriteCloser
	adapterIn     *capturedReadCloser
	adapterOut    *capturedWriteCloser
	done          chan error
	cancel        context.CancelFunc
	hostInputEOF  chan struct{}
}

func startRawRelay(t *testing.T, observer hostprofile.MCPToolCallObserver) *rawRelay {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	hostRead, hostWriter := io.Pipe()
	hostReader, hostOut := io.Pipe()
	adapterRead, adapterWriter := io.Pipe()
	adapterReader, adapterOut := io.Pipe()
	hostInputEOF := make(chan struct{})
	h := &rawRelay{
		hostWriter: hostWriter, hostReader: bufio.NewReader(hostReader),
		adapterWriter: adapterWriter, adapterReader: bufio.NewReader(adapterReader),
		hostIn:     &capturedReadCloser{r: hostRead, c: hostRead, onEOF: hostInputEOF},
		hostOut:    &capturedWriteCloser{w: hostOut, c: hostOut},
		adapterIn:  &capturedReadCloser{r: adapterRead, c: adapterRead},
		adapterOut: &capturedWriteCloser{w: adapterOut, c: adapterOut},
		done:       make(chan error, 1), cancel: cancel, hostInputEOF: hostInputEOF,
	}
	go func() {
		h.done <- hostprofile.RelayMCP(ctx, h.hostIn, h.hostOut, h.adapterIn, h.adapterOut, observer)
		close(h.done)
	}()
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("raw relay host input: %q", h.hostIn.bytes())
			t.Logf("raw relay adapter output: %q", h.adapterOut.bytes())
			t.Logf("raw relay adapter input: %q", h.adapterIn.bytes())
			t.Logf("raw relay host output: %q", h.hostOut.bytes())
		}
		cancel()
		_ = hostWriter.Close()
		_ = hostReader.Close()
		if adapterWriter != nil {
			_ = adapterWriter.Close()
		}
		_ = adapterReader.Close()
		select {
		case <-h.done:
		case <-time.After(2 * time.Second):
			t.Errorf("raw relay did not stop during cleanup")
		}
	})
	return h
}

func (h *rawRelay) sendHost(frame string) error {
	_, err := io.WriteString(h.hostWriter, frame)
	return err
}
func (h *rawRelay) sendAdapter(frame string) error {
	_, err := io.WriteString(h.adapterWriter, frame)
	return err
}
func (h *rawRelay) readAdapter() (string, error) {
	frame, err := h.adapterReader.ReadString('\n')
	return frame, err
}
func (h *rawRelay) readHost() (string, error) {
	frame, err := h.hostReader.ReadString('\n')
	return frame, err
}
func (h *rawRelay) closeHostInput() error    { return h.hostWriter.Close() }
func (h *rawRelay) closeAdapterInput() error { return h.adapterWriter.Close() }

func TestMCPRelayCancelsExactTypedIDAndDrainsOtherReplyAfterHostEOF(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := make(chan hostprofile.MCPToolCallObservation, 2)
	canceled := make(chan any, 1)
	observer := func(ctx context.Context, call hostprofile.MCPToolCallObservation) error {
		started <- call
		if _, isString := call.RequestID.Raw().(string); isString {
			<-ctx.Done()
			canceled <- call.RequestID.Raw()
		}
		return errors.New("observation is unavailable")
	}
	h := startRawRelay(t, observer)
	stringID := `"9223372036854775807"`
	intID := `9223372036854775807`
	requestString := `{"jsonrpc":"2.0","id":` + stringID + `,"method":"tools/call","params":{"name":"echo","arguments":{"value":"same"}}}` + "\n"
	requestInt := `{"jsonrpc":"2.0","id":` + intID + `,"method":"tools/call","params":{"name":"echo","arguments":{"value":"same"}}}` + "\n"
	for _, request := range []string{requestString, requestInt} {
		if err := h.sendHost(request); err != nil {
			t.Fatal(err)
		}
		if got, err := h.readAdapter(); err != nil || got != request {
			t.Fatalf("forward request = %q, error = %v, want exact %q", got, err, request)
		}
	}
	seenStringID, seenIntID := false, false
	for range 2 {
		observation := waitSignal(t, ctx, started)
		if observation.Tool != "echo" || observedValue(observation.Frame) != "same" {
			t.Fatalf("native observation = %#v, want same-argument echo", observation)
		}
		switch got := observation.RequestID.Raw().(type) {
		case string:
			if got != "9223372036854775807" {
				t.Fatalf("native string ID = %q", got)
			}
			seenStringID = true
		case int64:
			if got != int64(9223372036854775807) {
				t.Fatalf("native integer ID = %d", got)
			}
			seenIntID = true
		default:
			t.Fatalf("native ID type = %T", got)
		}
	}
	if !seenStringID || !seenIntID {
		t.Fatalf("native ID types string=%t int64=%t", seenStringID, seenIntID)
	}
	control := `{"jsonrpc":"2.0","id":44,"method":"ping"}` + "\r\n"
	if err := h.sendHost(control); err != nil {
		t.Fatal(err)
	}
	if got, err := h.readAdapter(); err != nil || got != control {
		t.Fatalf("CRLF control forward = %q, error = %v", got, err)
	}
	controlReply := `{"jsonrpc":"2.0","id":44,"result":{}}` + "\r\n"
	if err := h.sendAdapter(controlReply); err != nil {
		t.Fatal(err)
	}
	if got, err := h.readHost(); err != nil || got != controlReply {
		t.Fatalf("CRLF control response = %q, error = %v", got, err)
	}

	unknownCancel := `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"unknown"}}` + "\n"
	unknownNumericCancel := `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":91,"reason":"not active"}}` + "\n"
	unknownMetaCancel := `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"also-unknown","_meta":{}}}` + "\n"
	for _, frame := range []string{unknownCancel, unknownNumericCancel, unknownMetaCancel} {
		if err := h.sendHost(frame); err != nil {
			t.Fatal(err)
		}
		if got, err := h.readAdapter(); err != nil || got != frame {
			t.Fatalf("cancellation forward = %q, error = %v, want unchanged %q", got, err, frame)
		}
	}
	select {
	case got := <-canceled:
		t.Fatalf("unknown or malformed cancellation canceled observation %v", got)
	case <-time.After(30 * time.Millisecond):
	}

	exactCancel := `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"9223372036854775807"}}` + "\n"
	if err := h.sendHost(exactCancel); err != nil {
		t.Fatal(err)
	}
	if got, err := h.readAdapter(); err != nil || got != exactCancel {
		t.Fatalf("exact cancellation forward = %q, error = %v", got, err)
	}
	if got := waitSignal(t, ctx, canceled); got != "9223372036854775807" {
		t.Fatalf("canceled observation id = %#v", got)
	}

	adapterEOF := make(chan error, 1)
	go func() {
		_, err := h.readAdapter()
		adapterEOF <- err
	}()
	if err := h.closeHostInput(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-h.done:
		t.Fatalf("relay ended before the other pending reply: %v", err)
	case err := <-adapterEOF:
		t.Fatalf("adapter input closed before pending reply: %v", err)
	case <-time.After(30 * time.Millisecond):
	}

	finalReply := `{"jsonrpc":"2.0","id":9223372036854775807,"result":{"status":"done"}}` + "\n"
	if err := h.sendAdapter(finalReply); err != nil {
		t.Fatalf("send final reply after host EOF: %v", err)
	}
	if got, err := h.readHost(); err != nil || got != finalReply {
		t.Fatalf("final pending reply = %q, error = %v, want exact %q", got, err, finalReply)
	}
	if err := h.closeAdapterInput(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-adapterEOF:
		if !errors.Is(err, io.EOF) {
			t.Fatalf("adapter EOF after drain = %v, want EOF", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("adapter writer stayed open after all pending requests settled")
	}
	select {
	case err := <-h.done:
		if err != nil && !errors.Is(err, io.EOF) {
			t.Fatalf("relay after drained EOF: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("relay did not stop after adapter EOF")
	}
	if !bytes.Equal(h.hostIn.bytes(), h.adapterOut.bytes()) {
		t.Fatalf("host-to-adapter stream changed\n%s\n%s", h.hostIn.bytes(), h.adapterOut.bytes())
	}
	if !bytes.Equal(h.adapterIn.bytes(), h.hostOut.bytes()) {
		t.Fatalf("adapter-to-host stream changed\n%s\n%s", h.adapterIn.bytes(), h.hostOut.bytes())
	}
}

func TestMCPRelayRejectsAmbiguousToolCallFramesBeforeObservationOrForward(t *testing.T) {
	for _, tc := range []struct {
		name  string
		frame string
	}{
		{name: "null id", frame: `{"jsonrpc":"2.0","id":null,"method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "fraction", frame: `{"jsonrpc":"2.0","id":1.5,"method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "decimal integer spelling", frame: `{"jsonrpc":"2.0","id":1.0,"method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "exponent integer spelling", frame: `{"jsonrpc":"2.0","id":1e0,"method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "int64 overflow", frame: `{"jsonrpc":"2.0","id":9223372036854775808,"method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "negative zero spelling", frame: `{"jsonrpc":"2.0","id":-0,"method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "unpaired high surrogate ID", frame: `{"jsonrpc":"2.0","id":"\uD800","method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "unpaired low surrogate ID", frame: `{"jsonrpc":"2.0","id":"\uDC00","method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "duplicate id", frame: `{"jsonrpc":"2.0","id":1,"id":2,"method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "missing tool name", frame: `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"arguments":{}}}` + "\n"},
		{name: "non-string tool name", frame: `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":7,"arguments":{}}}` + "\n"},
		{name: "missing request ID", frame: `{"jsonrpc":"2.0","method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "null method", frame: `{"jsonrpc":"2.0","id":1,"method":null,"params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "numeric method", frame: `{"jsonrpc":"2.0","id":1,"method":7,"params":{"name":"echo","arguments":{}}}` + "\n"},
		{name: "malformed JSON", frame: `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{}` + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			observed := make(chan struct{}, 1)
			h := startRawRelay(t, func(context.Context, hostprofile.MCPToolCallObservation) error {
				observed <- struct{}{}
				return nil
			})
			writeErr := h.sendHost(tc.frame)
			if writeErr != nil && !errors.Is(writeErr, io.ErrClosedPipe) {
				t.Fatalf("write malformed candidate: %v", writeErr)
			}
			select {
			case err := <-h.done:
				if err == nil {
					t.Fatal("relay accepted malformed candidate frame")
				}
			case <-time.After(2 * time.Second):
				t.Fatal("relay did not stop after malformed candidate frame")
			}
			if got := h.adapterOut.bytes(); len(got) != 0 {
				t.Fatalf("malformed candidate was forwarded: %q", got)
			}
			select {
			case <-observed:
				t.Fatal("malformed candidate was observed")
			default:
			}
		})
	}
	t.Run("incomplete candidate", func(t *testing.T) {
		observed := make(chan struct{}, 1)
		h := startRawRelay(t, func(context.Context, hostprofile.MCPToolCallObservation) error {
			observed <- struct{}{}
			return nil
		})
		partial := `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"echo"}`
		if _, err := io.WriteString(h.hostWriter, partial); err != nil {
			t.Fatal(err)
		}
		_ = h.closeHostInput()
		select {
		case err := <-h.done:
			if err == nil {
				t.Fatal("relay accepted incomplete candidate frame")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("relay did not stop on incomplete frame")
		}
		if len(h.adapterOut.bytes()) != 0 {
			t.Fatalf("incomplete candidate forwarded: %q", h.adapterOut.bytes())
		}
		select {
		case <-observed:
			t.Fatal("incomplete candidate observed")
		default:
		}
	})
}

func TestMCPRelayRetiresRequestIDsForTheWholeSession(t *testing.T) {
	var observed atomic.Int32
	h := startRawRelay(t, func(context.Context, hostprofile.MCPToolCallObservation) error {
		observed.Add(1)
		return nil
	})
	first := `{"jsonrpc":"2.0","id":"retired","method":"tools/call","params":{"name":"echo","arguments":{"value":"first"}}}` + "\n"
	if err := h.sendHost(first); err != nil {
		t.Fatal(err)
	}
	if got, err := h.readAdapter(); err != nil || got != first {
		t.Fatalf("first request forward = %q, error = %v", got, err)
	}
	response := `{"jsonrpc":"2.0","id":"retired","result":{"ok":true}}` + "\n"
	if err := h.sendAdapter(response); err != nil {
		t.Fatal(err)
	}
	if got, err := h.readHost(); err != nil || got != response {
		t.Fatalf("first response relay = %q, error = %v", got, err)
	}
	duplicate := strings.Replace(first, `"first"`, `"second"`, 1)
	if err := h.sendHost(duplicate); err != nil && !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("write duplicate request: %v", err)
	}
	select {
	case err := <-h.done:
		if err == nil {
			t.Fatal("relay accepted a reused host request ID")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("relay did not reject a reused host request ID")
	}
	if got := h.adapterOut.bytes(); string(got) != first {
		t.Fatalf("reused ID was forwarded: %q, want only first request %q", got, first)
	}
	if got := observed.Load(); got != 1 {
		t.Fatalf("observer calls = %d, want one for retired native ID", got)
	}
}

func TestMCPRelayFullShutdownCancelsAndJoinsObservers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := make(chan hostprofile.MCPToolCallObservation, 1)
	returned := make(chan struct{}, 1)
	h := startRawRelay(t, func(ctx context.Context, call hostprofile.MCPToolCallObservation) error {
		started <- call
		<-ctx.Done()
		returned <- struct{}{}
		return ctx.Err()
	})
	request := `{"jsonrpc":"2.0","id":"shutdown","method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"
	if err := h.sendHost(request); err != nil {
		t.Fatal(err)
	}
	if got, err := h.readAdapter(); err != nil || got != request {
		t.Fatalf("forward request = %q, error = %v", got, err)
	}
	_ = waitSignal(t, ctx, started)
	h.cancel()
	select {
	case err := <-h.done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("full shutdown error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("full shutdown did not return")
	}
	select {
	case <-returned:
	case <-time.After(2 * time.Second):
		t.Fatal("relay returned before its observer callback was joined")
	}
}

func TestMCPRelayAdapterEOFStopsHostPumpAndJoinsObservers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := make(chan struct{}, 1)
	returned := make(chan struct{}, 1)
	h := startRawRelay(t, func(callCtx context.Context, _ hostprofile.MCPToolCallObservation) error {
		started <- struct{}{}
		<-callCtx.Done()
		returned <- struct{}{}
		return callCtx.Err()
	})
	request := `{"jsonrpc":"2.0","id":43,"method":"tools/call","params":{"name":"echo","arguments":{}}}` + "\n"
	if err := h.sendHost(request); err != nil {
		t.Fatal(err)
	}
	if got, err := h.readAdapter(); err != nil || got != request {
		t.Fatalf("forward request = %q, error = %v", got, err)
	}
	waitSignal(t, ctx, started)
	if err := h.closeAdapterInput(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-h.done:
		if err == nil {
			t.Fatal("adapter EOF did not terminate relay")
		}
	case <-ctx.Done():
		t.Fatalf("relay did not terminate on adapter EOF: %v", ctx.Err())
	}
	select {
	case <-returned:
	case <-ctx.Done():
		t.Fatalf("relay returned before observer was joined: %v", ctx.Err())
	}
}

func TestMCPRelayRetiresCanceledRequestIDsForTheWholeSession(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	started := make(chan hostprofile.MCPToolCallObservation, 1)
	canceled := make(chan any, 1)
	var observerCalls atomic.Int32
	h := startRawRelay(t, func(callCtx context.Context, call hostprofile.MCPToolCallObservation) error {
		observerCalls.Add(1)
		started <- call
		<-callCtx.Done()
		canceled <- call.RequestID.Raw()
		return callCtx.Err()
	})
	first := `{"jsonrpc":"2.0","id":42,"method":"tools/call","params":{"name":"echo","arguments":{"value":"first"}}}` + "\n"
	if err := h.sendHost(first); err != nil {
		t.Fatal(err)
	}
	if got, err := h.readAdapter(); err != nil || got != first {
		t.Fatalf("first request forward = %q, error = %v", got, err)
	}
	_ = waitSignal(t, ctx, started)
	cancelFrame := `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":42}}` + "\n"
	if err := h.sendHost(cancelFrame); err != nil {
		t.Fatal(err)
	}
	if got, err := h.readAdapter(); err != nil || got != cancelFrame {
		t.Fatalf("cancel notification forward = %q, error = %v", got, err)
	}
	if got := waitSignal(t, ctx, canceled); got != int64(42) {
		t.Fatalf("canceled native ID = %#v, want int64(42)", got)
	}
	duplicate := strings.Replace(first, `"first"`, `"second"`, 1)
	if err := h.sendHost(duplicate); err != nil && !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("write reused canceled ID: %v", err)
	}
	select {
	case err := <-h.done:
		if err == nil {
			t.Fatal("relay accepted a canceled request ID reused in the same session")
		}
	case <-ctx.Done():
		t.Fatalf("relay did not reject reused canceled ID: %v", ctx.Err())
	}
	if got, want := h.adapterOut.bytes(), []byte(first+cancelFrame); !bytes.Equal(got, want) {
		t.Fatalf("reused canceled ID was forwarded: %q, want %q", got, want)
	}
	if got := observerCalls.Load(); got != 1 {
		t.Fatalf("observer calls = %d, want one before canceled ID retirement", got)
	}
}
