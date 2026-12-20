//go:build syseng_enrollment

package enrollment

func (c *Controller) Spent(role Role) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return role.peer() && c.grants[role].state >= consumed
}
func (c *Controller) Retire() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.binding.retire()
}
