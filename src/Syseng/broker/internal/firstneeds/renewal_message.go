package firstneeds

import "encoding/json"

// Sign both immutable manifest digests in order. The expected spend is
// part of the signed message even when the installer expects no spend.
func (r Renewal) Bytes() []byte {
	body, _ := json.Marshal([3]string{Digest(r.Prior.Bytes()), Digest(r.Next.Bytes()), r.Receipt})
	return append([]byte("syseng/first-needs/renew/v1\x00"), body...)
}
