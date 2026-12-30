package cli

import "strings"

func Greeting(name string) string {
	return "Hello " + strings.TrimSpace(name)
}

func Preview() string {
	return Greeting("Alice")
}
