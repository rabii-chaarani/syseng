//go:build syseng_enrollment

package enrollment

// Closed records local descriptor closure. Independent installer observations
// are still required for acceptance of the cohort.
func (c *Controller) Closed(role Role) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !role.peer() || !c.valid() || c.grants[role].state != confirmed {
		return ErrRefused
	}
	c.grants[role].state = closed
	return nil
}
func (c *Controller) Ready() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.valid() {
		return false
	}
	for _, g := range c.grants[Broker:] {
		if g.state != closed {
			return false
		}
	}
	return true
}
