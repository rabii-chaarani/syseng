//go:build syseng_enrollment

package enrollment

func (c *Controller) distinct(pub [32]byte) bool {
	if pub == [32]byte{} || pub == c.binding.public() {
		return false
	}
	for _, g := range c.grants {
		if g.proof.Public == pub {
			return false
		}
	}
	return true
}
