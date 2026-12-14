package firstneeds

import "encoding/json"

func (s InstallSpec) Bytes() []byte {
	data, _ := json.Marshal(s)
	return append([]byte("syseng/first-needs/install/v1\x00"), data...)
}

func (c Challenge) Bytes() []byte {
	data, _ := json.Marshal(c)
	return append([]byte("syseng/first-needs/role/v1\x00"), data...)
}
