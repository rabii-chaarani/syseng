//go:build syseng_enrollment && cgo

package main

func (r route) accepts(h hello) bool {
	return h.Version == 1 && h.Lane == r.role && h.Address == r.name && h.Context == r.roster && h.Nonce != [32]byte{}
}
