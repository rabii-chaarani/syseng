//go:build syseng_codebasegraph || syseng_pilot

package firstneeds

type PilotProcess struct {
	PID      int    `json:"pid"`
	UID      int    `json:"uid"`
	GID      int    `json:"gid"`
	Lifetime uint64 `json:"lifetime"`
	CodeHash string `json:"codeHash"`
	Path     string `json:"path"`
}
