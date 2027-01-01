package countdown

import "testing"

func TestExpiryOnce(t *testing.T) {
	timer := Timer(2)
	for tick, want := range []bool{false, true, false} {
		if got := timer.Tick(); got != want {
			t.Fatalf("tick %d returned %t, want %t", tick+1, got, want)
		}
	}
	if timer != 0 {
		t.Fatalf("timer continued below zero: %d", timer)
	}
}
