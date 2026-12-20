//go:build syseng_enrollment && cgo

package main

import (
	"encoding/binary"
)

func broadcast(routes [4]route, requests [4]hello, direction byte) error {
	for _, r := range routes[brokerRole:] {
		if !r.valid() {
			return errRefused
		}
	}
	for _, r := range routes[brokerRole:] {
		if binary.Write(r.conn, binary.BigEndian, response(requests[r.role], direction)) != nil {
			return errRefused
		}
	}
	return nil
}
func confirmRoutes(routes [4]route, requests [4]hello) error {
	for _, r := range routes[brokerRole:] {
		var done [32]byte
		if binary.Read(r.conn, binary.BigEndian, &done) != nil || done != response(requests[r.role], 3) {
			return errRefused
		}
	}
	return nil
}
