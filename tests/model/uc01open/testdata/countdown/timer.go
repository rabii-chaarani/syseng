package countdown

type Timer uint

// Tick returns true once on expiry.
func (t *Timer) Tick() bool {
	if *t == 0 {
		return false
	}
	*t--
	return *t == 0
}
