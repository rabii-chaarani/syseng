//go:build darwin && arm64

// This process acknowledges termination without the test runner's exit delay.
package main

import (
	"os"
	"os/signal"
	"strconv"
	"syscall"
)

func main() {
	ready := os.Args[1]
	pid := []byte(strconv.Itoa(os.Getpid()))
	terminate := make(chan os.Signal, 1)
	signal.Notify(terminate, syscall.SIGTERM)
	if err := os.WriteFile(ready, pid, 0600); err != nil {
		panic(err)
	}
	<-terminate
	if err := os.WriteFile(ready+".received", pid, 0600); err != nil {
		panic(err)
	}
}
