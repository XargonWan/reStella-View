package ui

import (
	"testing"
	"time"
)

func TestResetNeedsASecondPressToConfirm(t *testing.T) {
	g := &Game{}
	t0 := time.Date(2026, 12, 20, 20, 0, 0, 0, time.UTC)
	if g.resetPress(t0) {
		t.Fatal("one press only arms it")
	}
	if !g.resetPress(t0.Add(2 * time.Second)) {
		t.Fatal("the second press within the window restarts")
	}
	if g.resetPress(t0.Add(2*time.Second + time.Millisecond)) {
		t.Fatal("after a restart it is disarmed again")
	}
	if g.resetPress(t0.Add(10 * time.Second)) {
		t.Fatal("an old first press has expired: this one only arms")
	}
	if !g.resetPress(t0.Add(11 * time.Second)) {
		t.Fatal("and the next confirms")
	}
}

func TestResetButtonDoesNotCoverTheMenuButtonInAnyLayout(t *testing.T) {
	g := &Game{}
	for _, c := range []bool{false, true} {
		compact = c
		r, m := g.resetBtn(), g.menuBtn()
		if r.x+r.w > m.x || r.w <= 0 || r.x < 0 {
			t.Errorf("compact=%v: reset %+v overlaps or leaves the screen next to menu %+v", c, r, m)
		}
		if r.contains(int(m.x)+1, int(m.y)+1) || m.contains(int(r.x)+1, int(r.y)+1) {
			t.Errorf("compact=%v: the buttons overlap", c)
		}
	}
	compact = false
}
