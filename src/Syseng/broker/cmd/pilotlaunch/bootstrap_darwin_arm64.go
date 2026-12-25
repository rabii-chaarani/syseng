//go:build syseng_pilot && cgo && darwin && arm64

package main

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

type launchRecord struct {
	BrokerPID     int `json:"brokerPid"`
	ControllerPID int `json:"controllerPid"`
	HostPID       int `json:"hostPid"`
	AdapterPID    int `json:"adapterPid"`
}

func rolePath(role string) string { return filepath.Join(pilotRoot, role) }

func runRole(role string) error {
	switch role {
	case roleBootstrap:
		return runBootstrap()
	case roleController:
		return runController()
	case roleBroker:
		return runBroker()
	case roleHost:
		return runPeer(roleHost)
	case roleAdapter:
		return runPeer(roleAdapter)
	default:
		return errors.New("role refused")
	}
}

func runBootstrap() error {
	if os.Geteuid() != 0 || !safePilotRoot() {
		return refuse(roleBootstrap, "layout")
	}
	if _, err := installedProcess(roleBootstrap, 0, 0, os.Getpid()); err != nil {
		return refuse(roleBootstrap, "identity")
	}
	var limit syscall.Rlimit
	if syscall.Setrlimit(syscall.RLIMIT_CORE, &limit) != nil {
		return refuse(roleBootstrap, "limits")
	}
	brokerPipe, err := socketPair()
	if err != nil {
		return refuse(roleBootstrap, "pipes")
	}
	adapterPipe, err := socketPair()
	if err != nil {
		closePair(brokerPipe)
		return refuse(roleBootstrap, "pipes")
	}
	hostPipe, err := socketPair()
	if err != nil {
		closePair(brokerPipe)
		closePair(adapterPipe)
		return refuse(roleBootstrap, "pipes")
	}
	defer closePair(brokerPipe)
	defer closePair(adapterPipe)
	defer closePair(hostPipe)

	controller, err := startRole(roleController, 462, 462, brokerPipe[0], adapterPipe[0], hostPipe[0])
	if err != nil {
		return refuse(roleBootstrap, "controller-launch")
	}
	_ = brokerPipe[0].Close()
	_ = adapterPipe[0].Close()
	_ = hostPipe[0].Close()
	host, err := startRole(roleHost, 501, 20, hostPipe[1])
	if err != nil {
		_ = controller.Process.Signal(syscall.SIGTERM)
		return refuse(roleBootstrap, "host-launch")
	}
	_ = hostPipe[1].Close()
	adapter, err := startRole(roleAdapter, 501, 20, adapterPipe[1])
	if err != nil {
		_ = controller.Process.Signal(syscall.SIGTERM)
		_ = host.Process.Signal(syscall.SIGTERM)
		return refuse(roleBootstrap, "adapter-launch")
	}
	_ = adapterPipe[1].Close()
	record := launchRecord{BrokerPID: os.Getpid(), ControllerPID: controller.Process.Pid, HostPID: host.Process.Pid, AdapterPID: adapter.Process.Pid}
	if err := json.NewEncoder(brokerPipe[1]).Encode(record); err != nil {
		_ = controller.Process.Signal(syscall.SIGTERM)
		_ = host.Process.Signal(syscall.SIGTERM)
		_ = adapter.Process.Signal(syscall.SIGTERM)
		return refuse(roleBootstrap, "handoff")
	}
	fd := int(brokerPipe[1].Fd())
	if fd != 3 {
		if err := syscall.Dup2(fd, 3); err != nil {
			return refuse(roleBootstrap, "exec-descriptor")
		}
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_FCNTL, 3, syscall.F_SETFD, 0); errno != 0 {
		return refuse(roleBootstrap, "exec-descriptor")
	}
	if err := syscall.Setgroups([]int{}); err != nil {
		return refuse(roleBootstrap, "drop-groups")
	}
	if err := syscall.Setgid(461); err != nil {
		return refuse(roleBootstrap, "drop-gid")
	}
	if err := syscall.Setuid(461); err != nil {
		return refuse(roleBootstrap, "drop-uid")
	}
	broker := rolePath(roleBroker)
	if err := syscall.Exec(broker, []string{broker}, []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}); err != nil {
		return refuse(roleBootstrap, "broker-exec")
	}
	return nil
}

func startRole(role string, uid, gid uint32, files ...*os.File) (*exec.Cmd, error) {
	path := rolePath(role)
	command := exec.Command(path)
	command.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
	command.ExtraFiles = files
	command.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uid, Gid: gid, Groups: []uint32{}}}
	command.Stderr = os.Stderr
	if role == roleController {
		command.Stdout = os.Stdout
	}
	if err := command.Start(); err != nil {
		return nil, refuse(roleBootstrap, "child-start")
	}
	return command, nil
}

func socketPair() ([2]*os.File, error) {
	var pair [2]*os.File
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		return pair, err
	}
	syscall.CloseOnExec(fds[0])
	syscall.CloseOnExec(fds[1])
	pair[0] = os.NewFile(uintptr(fds[0]), "pilot-pipe")
	pair[1] = os.NewFile(uintptr(fds[1]), "pilot-pipe")
	if pair[0] == nil || pair[1] == nil {
		closePair(pair)
		return [2]*os.File{}, errors.New("bootstrap refused")
	}
	return pair, nil
}

func closePair(pair [2]*os.File) {
	for _, file := range pair {
		if file != nil {
			_ = file.Close()
		}
	}
}

func safePilotRoot() bool {
	info, err := os.Lstat(pilotRoot)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm() != 0755 {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != 0 || stat.Gid != 0 {
		return false
	}
	for _, role := range []string{roleBootstrap, roleController, roleBroker, roleHost, roleAdapter} {
		image, err := os.Lstat(rolePath(role))
		if err != nil || !image.Mode().IsRegular() || image.Mode().Perm() != 0555 || image.Mode()&os.ModeSymlink != 0 {
			return false
		}
		imageStat, ok := image.Sys().(*syscall.Stat_t)
		if !ok || imageStat.Uid != 0 || imageStat.Gid != 0 || imageStat.Nlink != 1 {
			return false
		}
	}
	return true
}
