package app

import (
	"testing"
)

func TestLastBootRow(t *testing.T) {
	u := NewUI(Options{})
	st := DemoState()
	u.SetState(st)
	if r := rowByLabel(t, u, "Last boot"); r.value != "Core v0.2.1, started Sep 24 at 20:41" ||
		r.sub != "" || len(r.actions) != 0 {
		t.Errorf("demo Last boot row = %+v", r)
	}

	st.Device.Boot, st.Device.BootStale = "Has not started the new firmware yet", true
	u.SetState(st)
	if r := rowByLabel(t, u, "Last boot"); r.sub == "" || len(r.actions) != 0 {
		t.Errorf("stale Last boot row = %+v", r)
	}

	st.Device.Boot = ""
	u.SetState(st)
	for _, r := range u.ipodRows() {
		if r.label == "Last boot" {
			t.Errorf("a Last boot row with nothing to say: %+v", r)
		}
	}
}
