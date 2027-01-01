//go:build darwin && arm64 && cgo

package engineerCli

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

const StandaloneReviewerChildMode = "standalone-design-review-child"

type standaloneReviewPayload struct {
	Workspace   *workspaceRequest `json:"workspace,omitempty"`
	Nonce       string            `json:"nonce"`
	Project     string            `json:"project"`
	Stage       string            `json:"stage"`
	Revision    string            `json:"revision"`
	Fingerprint string            `json:"fingerprint"`
	Files       []bc.SourceFile   `json:"files"`
}

type standaloneReviewRequest struct {
	Payload          standaloneReviewPayload `json:"payload"`
	Digest           string                  `json:"digest"`
	ExecutableDigest string                  `json:"executableDigest"`
}

type standaloneReviewHello struct {
	PID int `json:"pid"`
}

type standaloneReviewAck struct {
	Nonce  string `json:"nonce"`
	Digest string `json:"digest"`
}

type standaloneReviewResponse struct {
	Nonce    string `json:"nonce"`
	Digest   string `json:"digest"`
	Decision string `json:"decision"`
	Failure  string `json:"failure,omitempty"`
}

// ReviewStandalone presents one exact design revision to the signed native reviewer child.
func ReviewStandalone(ctx context.Context, project, stage, revision, fingerprint string, files []bc.SourceFile) (string, error) {
	return signedReview(ctx, standaloneReviewPayload{Project: project, Stage: stage, Revision: revision, Fingerprint: fingerprint, Files: append([]bc.SourceFile(nil), files...)})
}

func signedReview(ctx context.Context, payload standaloneReviewPayload) (string, error) {
	if ctx == nil {
		return "", errors.New("standalone review requires a context")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !standaloneDesignEnabled() {
		return "", errors.New("standalone design review is disabled")
	}
	if err := standaloneValidateFields(payload); err != nil {
		return "", err
	}

	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("create standalone review nonce: %w", err)
	}
	payload.Nonce = hex.EncodeToString(nonce)
	digest, err := standaloneReviewDigest(payload)
	if err != nil {
		return "", err
	}
	executable, err := standaloneExecutable()
	if err != nil {
		return "", err
	}
	if !standaloneNativeSignedSelf() || !standaloneNativeSignedPath(executable) || !standaloneNativeSignedPID(os.Getpid(), executable) || !standaloneNativeConsoleSession() {
		return "", errors.New("standalone review requires a valid signed executable")
	}
	executableDigest, err := standaloneFileDigest(executable)
	if err != nil {
		return "", err
	}

	parent, child, err := standaloneSocketPair()
	if err != nil {
		return "", err
	}
	defer parent.Close()
	command := exec.CommandContext(ctx, executable, StandaloneReviewerChildMode)
	command.ExtraFiles = []*os.File{child}
	if err := command.Start(); err != nil {
		_ = child.Close()
		return "", fmt.Errorf("start standalone review child: %w", err)
	}
	_ = child.Close()
	waited := false
	defer func() {
		if waited {
			return
		}
		if command.Process != nil {
			_ = command.Process.Kill()
		}
		_ = command.Wait()
	}()
	stop := context.AfterFunc(ctx, func() { _ = parent.Close() })
	defer stop()

	hello := standaloneReviewHello{}
	if err := standaloneReadFrame(parent, &hello); err != nil {
		return "", fmt.Errorf("authenticate standalone review child: %w", err)
	}
	if hello.PID != command.Process.Pid || standaloneNativePeerPID(parent) != command.Process.Pid || !standaloneNativeSignedPID(command.Process.Pid, executable) {
		return "", errors.New("standalone review child identity did not match the launched process")
	}
	request := standaloneReviewRequest{Payload: payload, Digest: digest, ExecutableDigest: executableDigest}
	if err := standaloneWriteFrame(parent, request); err != nil {
		return "", fmt.Errorf("send standalone review: %w", err)
	}

	response := standaloneReviewResponse{}
	readErr := standaloneReadFrame(parent, &response)
	peerPID := standaloneNativePeerPID(parent)
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if readErr != nil {
		return "", fmt.Errorf("read standalone review result: %w", readErr)
	}
	if peerPID != command.Process.Pid {
		return "", errors.New("standalone review child disconnected before acknowledgement")
	}
	if response.Nonce != payload.Nonce || response.Digest != digest {
		return "", errors.New("standalone review result did not match the presented revision")
	}
	if response.Failure != "" && response.Failure != "authentication" {
		return "", errors.New("standalone review returned an invalid failure")
	}
	if payload.Workspace != nil {
		if response.Decision != "" && response.Decision != "authorized" {
			return "", errors.New("unexpected workspace response")
		}
	} else {
		switch response.Decision {
		case "confirmed":
			if payload.Stage != "Final validation" {
				return "", errors.New("unexpected final confirmation")
			}
		case "", "approved", "withheld":
		default:
			return "", errors.New("standalone review returned an invalid decision")
		}
	}
	if err := standaloneWriteFrame(parent, standaloneReviewAck{Nonce: payload.Nonce, Digest: digest}); err != nil {
		return "", fmt.Errorf("acknowledge standalone review result: %w", err)
	}
	waitErr := command.Wait()
	waited = true
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if waitErr != nil {
		return "", errors.New("standalone review child exited without a trusted result")
	}
	if response.Failure != "" {
		return "", errors.New("standalone review authentication failed")
	}
	return response.Decision, nil
}

// RunStandaloneReviewerChild is the hidden zero-argument entry used only by its launched parent.
func RunStandaloneReviewerChild() error {
	if !standaloneDesignEnabled() {
		return errors.New("standalone design review is disabled")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	file := os.NewFile(3, "syseng-standalone-review")
	if file == nil {
		return errors.New("standalone review channel is unavailable")
	}
	channel, err := net.FileConn(file)
	_ = file.Close()
	if err != nil {
		return fmt.Errorf("open standalone review channel: %w", err)
	}
	defer channel.Close()
	parentPID := os.Getppid()
	if parentPID <= 1 || standaloneNativePeerPID(channel) != parentPID {
		return errors.New("standalone reviewer must be launched by its live parent")
	}
	executable, err := standaloneExecutable()
	if err != nil {
		return err
	}
	if !standaloneNativeSignedSelf() || !standaloneNativeSignedPath(executable) || !standaloneNativeSignedPID(os.Getpid(), executable) || !standaloneNativeSignedPID(parentPID, executable) || !standaloneNativeConsoleSession() {
		return errors.New("standalone reviewer executable signature is invalid")
	}
	actualExecutableDigest, err := standaloneFileDigest(executable)
	if err != nil {
		return err
	}
	if err := standaloneWriteFrame(channel, standaloneReviewHello{PID: os.Getpid()}); err != nil {
		return fmt.Errorf("authenticate standalone review parent: %w", err)
	}
	request := standaloneReviewRequest{}
	if err := standaloneReadFrame(channel, &request); err != nil {
		return fmt.Errorf("read standalone review request: %w", err)
	}
	if os.Getppid() != parentPID || standaloneNativePeerPID(channel) != parentPID {
		return errors.New("standalone review parent identity changed")
	}
	if request.ExecutableDigest != actualExecutableDigest {
		return errors.New("standalone reviewer executable did not match its parent pin")
	}
	if err := standaloneValidatePayload(request.Payload); err != nil {
		return err
	}
	digest, err := standaloneReviewDigest(request.Payload)
	if err != nil {
		return err
	}
	if request.Digest != digest {
		return errors.New("standalone review digest did not match its payload")
	}
	if !standaloneNativeConnectionOpen(channel) {
		return errors.New("standalone review parent disconnected before presentation")
	}
	mode := 0
	switch request.Payload.Stage {
	case "Standalone scenario agreement":
		mode = 1
	case "Final validation":
		mode = 2
	}
	if request.Payload.Workspace != nil {
		mode = 3
		if request.Payload.Workspace.Change != nil {
			mode = 4
		}
	}
	status := standaloneNativePrompt(standaloneReviewPresentation(request.Payload, digest), channel, mode)
	if !standaloneNativeConnectionOpen(channel) || os.Getppid() != parentPID || standaloneNativePeerPID(channel) != parentPID {
		return errors.New("standalone review parent disconnected during presentation")
	}
	response := standaloneReviewResponse{Nonce: request.Payload.Nonce, Digest: digest}
	switch status {
	case 0:
	case 5:
		response.Decision = "authorized"
	case 1:
		response.Decision = "approved"
	case 4:
		response.Decision = "confirmed"
	case 2:
		response.Decision = "withheld"
	case 3:
		response.Failure = "authentication"
	default:
		return errors.New("standalone review interface failed")
	}
	if err := standaloneWriteFrame(channel, response); err != nil {
		return fmt.Errorf("return standalone review result: %w", err)
	}
	if err := channel.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return fmt.Errorf("bound standalone review acknowledgement: %w", err)
	}
	ack := standaloneReviewAck{}
	if err := standaloneReadFrame(channel, &ack); err != nil {
		return fmt.Errorf("read standalone review acknowledgement: %w", err)
	}
	if ack.Nonce != request.Payload.Nonce || ack.Digest != digest || os.Getppid() != parentPID || standaloneNativePeerPID(channel) != parentPID {
		return errors.New("standalone review acknowledgement did not match the live parent")
	}
	return nil
}

func standaloneDesignEnabled() bool {
	return os.Getenv("SYSENG_ENABLE_STANDALONE_DESIGN") == "1" && os.Getenv("SYSENG_ENABLE_NATIVE_DESIGN") == "1"
}

func standaloneValidateInput(project, stage, revision, fingerprint string, files []bc.SourceFile) error {
	return standaloneValidateFields(standaloneReviewPayload{Project: project, Stage: stage, Revision: revision, Fingerprint: fingerprint, Files: files})
}

func standaloneValidatePayload(payload standaloneReviewPayload) error {
	if nonce, err := hex.DecodeString(payload.Nonce); err != nil || len(nonce) != 32 {
		return errors.New("standalone review nonce is invalid")
	}
	return standaloneValidateFields(payload)
}

func standaloneValidateFields(payload standaloneReviewPayload) error {
	if payload.Workspace != nil {
		return validateWorkspaceRequest(payload)
	}
	for name, value := range map[string]string{"project": payload.Project, "stage": payload.Stage, "revision": payload.Revision, "fingerprint": payload.Fingerprint} {
		if strings.TrimSpace(value) == "" || !standaloneValidText(value) {
			return fmt.Errorf("standalone review %s is missing or invalid", name)
		}
	}
	for index, file := range payload.Files {
		if strings.TrimSpace(file.Path) == "" || !standaloneValidText(file.Path) || !standaloneValidText(file.Contents) {
			return fmt.Errorf("standalone review file %d is missing a path or contains invalid text", index+1)
		}
	}
	return nil
}

func standaloneReviewDigest(payload standaloneReviewPayload) (string, error) {
	if !standaloneValidText(payload.Nonce) || !standaloneValidText(payload.Project) || !standaloneValidText(payload.Stage) || !standaloneValidText(payload.Revision) || !standaloneValidText(payload.Fingerprint) {
		return "", errors.New("standalone review payload contains invalid text")
	}
	for _, file := range payload.Files {
		if !standaloneValidText(file.Path) || !standaloneValidText(file.Contents) {
			return "", errors.New("standalone review file contains invalid text")
		}
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode standalone review payload: %w", err)
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

func standaloneValidText(value string) bool {
	return utf8.ValidString(value) && !strings.ContainsRune(value, '\x00')
}

func standaloneReviewPresentation(payload standaloneReviewPayload, digest string) string {
	if payload.Workspace != nil {
		return workspacePresentation(payload, digest)
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Project: %q\nStage: %q\nRevision: %q\nFingerprint: %q\n\nReview digest (SHA-256): %s\n", payload.Project, payload.Stage, payload.Revision, payload.Fingerprint, digest)
	text.WriteString("\nOpenSysML validation passed for this draft and its approved inputs.\n")
	if len(payload.Files) == 0 {
		text.WriteString("\nFiles: (none)\n")
	}
	for index, file := range payload.Files {
		fmt.Fprintf(&text, "\n===== File %d: %q =====\n", index+1, file.Path)
		text.WriteString(file.Contents)
		if !strings.HasSuffix(file.Contents, "\n") {
			text.WriteByte('\n')
		}
	}
	return text.String()
}

func standaloneExecutable() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve standalone reviewer executable: %w", err)
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("resolve standalone reviewer executable path: %w", err)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve standalone reviewer executable path: %w", err)
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return "", errors.New("standalone reviewer executable is unavailable")
	}
	return path, nil
}

func standaloneFileDigest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open standalone reviewer executable: %w", err)
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", fmt.Errorf("pin standalone reviewer executable: %w", err)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func standaloneSocketPair() (net.Conn, *os.File, error) {
	// Only ExtraFiles may transfer a review endpoint to a child process.
	syscall.ForkLock.RLock()
	pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err == nil {
		syscall.CloseOnExec(pair[0])
		syscall.CloseOnExec(pair[1])
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return nil, nil, fmt.Errorf("create standalone review channel: %w", err)
	}
	parentFile := os.NewFile(uintptr(pair[0]), "syseng-standalone-review-parent")
	childFile := os.NewFile(uintptr(pair[1]), "syseng-standalone-review-child")
	parent, err := net.FileConn(parentFile)
	_ = parentFile.Close()
	if err != nil {
		_ = childFile.Close()
		return nil, nil, fmt.Errorf("open standalone review channel: %w", err)
	}
	return parent, childFile, nil
}

func standaloneWriteFrame(writer io.Writer, value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode standalone review message: %w", err)
	}
	frame := make([]byte, 8+len(encoded))
	binary.BigEndian.PutUint64(frame[:8], uint64(len(encoded)))
	copy(frame[8:], encoded)
	for len(frame) > 0 {
		written, err := writer.Write(frame)
		if err != nil {
			return err
		}
		if written == 0 {
			return io.ErrShortWrite
		}
		frame = frame[written:]
	}
	return nil
}

func standaloneReadFrame(reader io.Reader, value any) error {
	var header [8]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return err
	}
	length := binary.BigEndian.Uint64(header[:])
	if length == 0 || length > uint64(int(^uint(0)>>1)) {
		return errors.New("standalone review message length is invalid")
	}
	encoded := make([]byte, int(length))
	if _, err := io.ReadFull(reader, encoded); err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("standalone review message contains trailing data")
	}
	return nil
}
