//go:build syseng_enrollment && cgo

package main

func barrier(routes [4]route) error {
	var requests [4]hello
	for i := brokerRole; i <= dispatchRole; i++ {
		r := routes[i]
		if r.role != i || r.roster != routes[brokerRole].roster {
			return errRefused
		}
		for _, prev := range routes[brokerRole:i] {
			if prev.name == r.name {
				return errRefused
			}
		}
		h, err := r.verify()
		if err != nil {
			return err
		}
		requests[i] = h
	}
	if err := broadcast(routes, requests, 2); err != nil {
		return err
	}
	if err := confirmRoutes(routes, requests); err != nil {
		return err
	}
	return broadcast(routes, requests, 4)
}
