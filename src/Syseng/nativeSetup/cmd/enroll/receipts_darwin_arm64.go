//go:build syseng_enrollment && cgo

package main

import (
	"time"

	e "github.com/rabii-chaarani/syseng/src/Syseng/nativeSetup/enrollment"
)

func exchangeProofs(c *e.Controller, routes [4]route, r launchRoster, until time.Time) error {
	for _, route := range routes[brokerRole:] {
		if err := c.Exchange(route.conn, route.role, until, route.identity); err != nil {
			return err
		}
	}
	for role := brokerRole; role <= dispatchRole; role++ {
		obs, err := c.Observation(role)
		if err != nil {
			return err
		}
		observe(r, role, "controller-consumed-closed", obs)
	}
	return nil
}
