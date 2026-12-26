//go:build darwin && arm64

package main

import (
	"fmt"
	"os"
)

type adapterBootstrap struct {
	Enabled                               bool
	DesignEnabled                         bool
	ExaminationScope, ExaminationSnapshot string
	DispatchSocket                        string
}

type adapterPipes struct {
	configRead, configWrite        *os.File
	adapterStdin, hostToAdapter    *os.File
	hostFromAdapter, adapterStdout *os.File
}

func newAdapterPipes() (adapterPipes, error) {
	var pipes adapterPipes
	var err error
	pipes.configRead, pipes.configWrite, err = os.Pipe()
	if err != nil {
		return pipes, fmt.Errorf("create adapter bootstrap pipe: %w", err)
	}
	pipes.adapterStdin, pipes.hostToAdapter, err = os.Pipe()
	if err != nil {
		closeAdapterPipes(pipes)
		return pipes, fmt.Errorf("create adapter input pipe: %w", err)
	}
	pipes.hostFromAdapter, pipes.adapterStdout, err = os.Pipe()
	if err != nil {
		closeAdapterPipes(pipes)
		return pipes, fmt.Errorf("create adapter output pipe: %w", err)
	}
	return pipes, nil
}

func closeAdapterChildEnds(pipes adapterPipes) {
	closeFiles(pipes.configRead, pipes.adapterStdin, pipes.adapterStdout)
}

func closeAdapterHostEnds(pipes adapterPipes) {
	closeFiles(pipes.hostToAdapter, pipes.hostFromAdapter)
}

func closeAdapterPipes(pipes adapterPipes) {
	closeFiles(pipes.configRead, pipes.configWrite, pipes.adapterStdin, pipes.hostToAdapter, pipes.hostFromAdapter, pipes.adapterStdout)
}
