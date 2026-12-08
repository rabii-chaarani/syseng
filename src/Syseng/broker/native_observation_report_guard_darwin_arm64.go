//go:build darwin && arm64

package broker

func (write *codexObservationWrite) canceledAttempt() bool {
	return write != nil && write.active != nil && !write.active()
}
