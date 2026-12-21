package modeladapter

import "strings"

func reservedScaffoldName(name string) bool {
	deviceName := strings.ToUpper(strings.SplitN(name, ".", 2)[0])
	switch deviceName {
	case "CON", "PRN", "AUX", "NUL":
		return true
	default:
		return numberedWindowsDevice(deviceName, "COM") || numberedWindowsDevice(deviceName, "LPT")
	}
}

func numberedWindowsDevice(name, prefix string) bool {
	return len(name) == len(prefix)+1 && strings.HasPrefix(name, prefix) && name[len(prefix)] >= '1' && name[len(prefix)] <= '9'
}
