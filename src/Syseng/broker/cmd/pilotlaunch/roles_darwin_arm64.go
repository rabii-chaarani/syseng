//go:build syseng_pilot && cgo && darwin && arm64

package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
)

type pilotRoleHello struct {
	Channel bc.UC01ManagedChannel `json:"channel"`
	Public  ed25519.PublicKey     `json:"public"`
}

type pilotBrokerHello struct {
	Public ed25519.PublicKey `json:"public"`
}

type pilotCompletion struct {
	Passed bool `json:"passed"`
}

func runPeer(role string) error {
	channel := bc.UC01ManagedChannelHostObservation
	if role == roleAdapter {
		channel = bc.UC01ManagedChannelAgentDispatch
	} else if role != roleHost {
		return refuse(role, "role")
	}
	conn, err := connectionAt(3)
	if err != nil {
		return refuse(role, "pipe")
	}
	defer conn.Close()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return refuse(role, "key")
	}
	defer clear(private)
	encoder, decoder := pipeCodec(conn)
	if encoder.Encode(pilotRoleHello{Channel: channel, Public: public}) != nil {
		return refuse(role, "enrollment")
	}
	var credential first.PilotRoleCredential
	defer clear(credential.Secret[:])
	if decoder.Decode(&credential) != nil {
		return refuse(role, "enrollment")
	}
	signer, err := first.NewPilotSigner(credential, private, time.Now())
	if err != nil || credential.Channel != channel {
		return refuse(role, "enrollment")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := signer.ServeMach(ctx); err != nil {
		return refuse(role, "probe")
	}
	if encoder.Encode(pilotCompletion{Passed: true}) != nil {
		return refuse(role, "completion")
	}
	return nil
}

func runBroker() error {
	conn, err := connectionAt(3)
	if err != nil {
		return refuse(roleBroker, "pipe")
	}
	defer conn.Close()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return refuse(roleBroker, "key")
	}
	defer clear(private)
	encoder, decoder := pipeCodec(conn)
	if encoder.Encode(pilotBrokerHello{Public: public}) != nil {
		return refuse(roleBroker, "enrollment")
	}
	var credential first.PilotBrokerCredential
	defer clear(credential.Secrets[:])
	if decoder.Decode(&credential) != nil || !fixedProcess(roleBroker, first.PilotBrokerUID, first.PilotBrokerGID, os.Getpid(), credential.Enrollment.Broker) {
		return refuse(roleBroker, "identity")
	}
	broker, err := first.NewPilotBroker(credential, private, time.Now())
	if err != nil {
		return refuse(roleBroker, "enrollment")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return broker.ServeMach(ctx, func() error {
		if encoder.Encode(pilotCompletion{Passed: true}) != nil {
			return refuse(roleBroker, "completion")
		}
		var release pilotCompletion
		if decoder.Decode(&release) != nil || !release.Passed {
			return refuse(roleBroker, "controller-release")
		}
		return nil
	})
}

func runController() error {
	brokerConn, err := connectionAt(3)
	if err != nil {
		return refuse(roleController, "pipe")
	}
	defer brokerConn.Close()
	adapterConn, err := connectionAt(4)
	if err != nil {
		return refuse(roleController, "pipe")
	}
	defer adapterConn.Close()
	hostConn, err := connectionAt(5)
	if err != nil {
		return refuse(roleController, "pipe")
	}
	defer hostConn.Close()
	brokerEncoder, brokerDecoder := pipeCodec(brokerConn)
	adapterEncoder, adapterDecoder := pipeCodec(adapterConn)
	hostEncoder, hostDecoder := pipeCodec(hostConn)
	var launched launchRecord
	if brokerDecoder.Decode(&launched) != nil || launched.ControllerPID != os.Getpid() || launched.BrokerPID < 2 ||
		launched.HostPID < 2 || launched.AdapterPID < 2 || launched.HostPID == launched.AdapterPID {
		return refuse(roleController, "startup-handoff")
	}
	var brokerHello pilotBrokerHello
	var adapterHello, hostHello pilotRoleHello
	if brokerDecoder.Decode(&brokerHello) != nil || adapterDecoder.Decode(&adapterHello) != nil || hostDecoder.Decode(&hostHello) != nil {
		return refuse(roleController, "role-hello")
	}
	if adapterHello.Channel != bc.UC01ManagedChannelAgentDispatch || hostHello.Channel != bc.UC01ManagedChannelHostObservation ||
		len(brokerHello.Public) != ed25519.PublicKeySize || len(adapterHello.Public) != ed25519.PublicKeySize || len(hostHello.Public) != ed25519.PublicKeySize {
		return refuse(roleController, "role-hello")
	}
	controller, err := installedProcess(roleController, first.PilotControllerUID, first.PilotControllerGID, os.Getpid())
	if err != nil {
		return refuse(roleController, "identity")
	}
	broker, err := installedProcess(roleBroker, first.PilotBrokerUID, first.PilotBrokerGID, launched.BrokerPID)
	if err != nil {
		return refuse(roleController, "identity")
	}
	adapter, err := installedProcess(roleAdapter, first.PilotDesktopUID, first.PilotDesktopGID, launched.AdapterPID)
	if err != nil {
		return refuse(roleController, "identity")
	}
	host, err := installedProcess(roleHost, first.PilotDesktopUID, first.PilotDesktopGID, launched.HostPID)
	if err != nil {
		return refuse(roleController, "identity")
	}
	if _, err := os.Lstat(filepath.Join(pilotRoot, "observed")); !errors.Is(err, os.ErrNotExist) {
		return refuse(roleController, "observed-precondition")
	}
	fmt.Printf("SYSENG_PILOT_PIDS %d %d %d %d\n", broker.PID, controller.PID, host.PID, adapter.PID)
	if !waitPilotObserved(12 * time.Second) {
		return refuse(roleController, "observed-timeout")
	}

	rootPublic, rootPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return refuse(roleController, "enrollment")
	}
	defer clear(rootPrivate)
	generation := make([]byte, 32)
	if _, err := rand.Read(generation); err != nil {
		return refuse(roleController, "enrollment")
	}
	now := time.Now()
	adapterService, _ := first.PilotService(bc.UC01ManagedChannelAgentDispatch)
	hostService, _ := first.PilotService(bc.UC01ManagedChannelHostObservation)
	enrollment := first.PilotEnrollment{Generation: fmt.Sprintf("%x", generation), IssuedAt: now.Unix(), ExpiresAt: now.Add(90 * time.Second).Unix(),
		Controller: controller, Broker: broker, BrokerKey: brokerHello.Public,
		Roles: [2]first.PilotRoleEnrollment{
			{Channel: bc.UC01ManagedChannelAgentDispatch, Service: adapterService, Process: adapter, Public: adapterHello.Public},
			{Channel: bc.UC01ManagedChannelHostObservation, Service: hostService, Process: host, Public: hostHello.Public},
		}}
	signature := ed25519.Sign(rootPrivate, enrollment.Bytes())
	clear(rootPrivate)
	var secrets [2][32]byte
	defer clear(secrets[:])
	if _, err := rand.Read(secrets[0][:]); err != nil {
		return refuse(roleController, "enrollment")
	}
	if _, err := rand.Read(secrets[1][:]); err != nil || secrets[0] == secrets[1] {
		return refuse(roleController, "enrollment")
	}
	if brokerEncoder.Encode(first.PilotBrokerCredential{Enrollment: enrollment, Root: rootPublic, Signature: signature, Secrets: secrets}) != nil ||
		adapterEncoder.Encode(first.PilotRoleCredential{Enrollment: enrollment, Root: rootPublic, Signature: signature, Channel: bc.UC01ManagedChannelAgentDispatch, Secret: secrets[0]}) != nil ||
		hostEncoder.Encode(first.PilotRoleCredential{Enrollment: enrollment, Root: rootPublic, Signature: signature, Channel: bc.UC01ManagedChannelHostObservation, Secret: secrets[1]}) != nil {
		clear(secrets[0][:])
		clear(secrets[1][:])
		return refuse(roleController, "enrollment-handoff")
	}
	clear(secrets[0][:])
	clear(secrets[1][:])

	var adapterResult, hostResult, brokerResult pilotCompletion
	if adapterDecoder.Decode(&adapterResult) != nil || hostDecoder.Decode(&hostResult) != nil || brokerDecoder.Decode(&brokerResult) != nil ||
		!adapterResult.Passed || !hostResult.Passed || !brokerResult.Passed {
		return refuse(roleController, "probe-results")
	}
	fmt.Println("SYSENG_PILOT_VERIFIED")
	if brokerEncoder.Encode(pilotCompletion{Passed: true}) != nil {
		return refuse(roleController, "controller-release")
	}
	return nil
}

func installedProcess(role string, uid, gid, pid int) (first.PilotProcess, error) {
	path := rolePath(role)
	file, err := os.Lstat(path)
	if err != nil || !file.Mode().IsRegular() || file.Mode().Perm() != 0555 || file.Mode()&os.ModeSymlink != 0 {
		return first.PilotProcess{}, errors.New("image refused")
	}
	stat, ok := file.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != 0 || stat.Nlink != 1 {
		return first.PilotProcess{}, errors.New("image refused")
	}
	actual, err := first.PilotProcessIdentity(pid, uid, gid)
	if err != nil || actual.Path != path || actual.PID != pid {
		return first.PilotProcess{}, errors.New("identity refused")
	}
	fileHash, err := first.PilotFileCodeHash(path)
	if err != nil || fileHash != actual.CodeHash {
		return first.PilotProcess{}, errors.New("identity refused")
	}
	return actual, nil
}

func fixedProcess(role string, uid, gid, pid int, expected first.PilotProcess) bool {
	actual, err := installedProcess(role, uid, gid, pid)
	return err == nil && actual == expected
}

func connectionAt(fd uintptr) (net.Conn, error) {
	file := os.NewFile(fd, "pilot-handoff")
	if file == nil {
		return nil, errors.New("handoff refused")
	}
	conn, err := net.FileConn(file)
	_ = file.Close()
	if err != nil {
		return nil, errors.New("handoff refused")
	}
	// Cover the startup, independent observation and probe phases with one deadline.
	if err := conn.SetDeadline(time.Now().Add(45 * time.Second)); err != nil {
		conn.Close()
		return nil, errors.New("handoff refused")
	}
	return conn, nil
}

func pipeCodec(conn net.Conn) (*json.Encoder, *json.Decoder) {
	decoder := json.NewDecoder(conn)
	decoder.DisallowUnknownFields()
	return json.NewEncoder(conn), decoder
}

func waitPilotObserved(limit time.Duration) bool {
	path := filepath.Join(pilotRoot, "observed")
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		info, err := os.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			time.Sleep(50 * time.Millisecond)
			continue
		}
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0644 || info.Size() != 0 {
			return false
		}
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok || stat.Uid != 0 || stat.Nlink != 1 {
			return false
		}
		fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW, 0)
		if err != nil {
			return false
		}
		var opened syscall.Stat_t
		err = syscall.Fstat(fd, &opened)
		_ = syscall.Close(fd)
		return err == nil && opened.Dev == stat.Dev && opened.Ino == stat.Ino && opened.Uid == 0 && opened.Nlink == 1 && opened.Size == 0 && opened.Mode&0777 == 0644
	}
	return false
}
