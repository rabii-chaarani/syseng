package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

func simulate(root, name string) ([]byte, int, error) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, 0, err
	}
	defer reader.Close()
	defer writer.Close()
	cmd := exec.Command(tool, "-no-record-cache", "Decoy.sysml", "Entry.sysml", "Logic.sysml")
	cmd.Dir = root
	cmd.Stdout, cmd.Stderr = writer, writer
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, 0, err
	}
	defer stdin.Close()
	if err = cmd.Start(); err != nil {
		return nil, 0, err
	}
	writer.Close()
	done := make(chan struct{})
	var waitErr error
	go func() { waitErr = cmd.Wait(); close(done) }()
	defer func() {
		select {
		case <-done:
		default:
			cmd.Process.Kill()
			<-done
		}
	}()
	var raw bytes.Buffer
	for _, step := range []struct{ command, token string }{
		{"", "SysML v2 REPL"}, {"%trace on", "trace: on"}, {"%action " + name, `Started action executor for "` + name + `"`}, {"%continue", "token 1@beginFixture"},
	} {
		start := raw.Len()
		if step.command != "" {
			if _, err := fmt.Fprintln(stdin, step.command); err != nil {
				return raw.Bytes(), 0, err
			}
		}
		if err := reader.SetReadDeadline(time.Now().Add(8 * time.Second)); err != nil {
			return raw.Bytes(), 0, err
		}
		var data [4096]byte
		for !bytes.Contains(raw.Bytes()[start:], []byte(step.token)) {
			n, err := reader.Read(data[:])
			raw.Write(data[:n])
			if err != nil {
				return raw.Bytes(), 0, fmt.Errorf("missing %q: %w", step.token, err)
			}
		}
		select {
		case <-done:
			return raw.Bytes(), 0, fmt.Errorf("worker no longer live")
		default:
		}
		if step.command == "%action "+name && bytes.Contains(raw.Bytes(), []byte("token 1@beginFixture")) {
			return raw.Bytes(), 0, fmt.Errorf("entry before continue")
		}
	}
	if _, err = io.WriteString(stdin, "%exit\n"); err != nil {
		return raw.Bytes(), 0, err
	}
	stdin.Close()
	deadline := time.Now().Add(8 * time.Second)
	if err = reader.SetReadDeadline(deadline); err != nil {
		return raw.Bytes(), 0, err
	}
	if _, err = raw.ReadFrom(reader); err != nil {
		return raw.Bytes(), 0, err
	}
	select {
	case <-done:
		return raw.Bytes(), cmd.Process.Pid, waitErr
	case <-time.After(time.Until(deadline)):
		return raw.Bytes(), 0, fmt.Errorf("simulator exit timed out")
	}
}
