package realtime

import "testing"

func TestRoomIsolationAndCoalescing(t *testing.T) {
	h := New()
	a, stop := h.Subscribe("a")
	b, stopB := h.Subscribe("b")
	defer stopB()
	for range 100 {
		h.Changed("a")
	}
	if len(a) != 1 || len(b) != 0 {
		t.Fatal("invalid pending events")
	}
	<-a
	stop()
	h.Changed("a")
	if len(a) != 0 {
		t.Fatal("event after unsubscribe")
	}
}
