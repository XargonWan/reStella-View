package ui

import (
	"testing"
	"time"

	"github.com/XargonWan/reStella-View/client/internal/station"
)

func TestRunningClickRoutesTownButton(t *testing.T) {
	now := time.Date(2026, 12, 22, 20, 0, 0, 0, time.UTC)
	g := &Game{mode: modeRunning}
	tb := g.townBtn()
	if r := g.resetBtn(); tb.x+tb.w > r.x {
		t.Fatalf("the Town button %+v overlaps Reset %+v", tb, r)
	}
	if !g.townBtnShown() {
		t.Fatal("a standalone game shows the Town button")
	}
	if g.clickRunning(int(tb.x)+2, int(tb.y)+2, now) {
		t.Fatal("Town is not Menu: it must not ask the caller to leave (it already left)")
	}
	if g.mode != modeMenu {
		t.Fatal("Town must stop the standalone game (the button was not wired to any click)")
	}
	if !g.resetArmed.IsZero() {
		t.Fatal("Town must not arm Reset")
	}

	g = &Game{mode: modeRunning}
	g.playing.town = true
	if g.townBtnShown() {
		t.Fatal("the BS-X town itself has no Town button")
	}
	if g.clickRunning(int(tb.x)+2, int(tb.y)+2, now) || g.mode != modeRunning {
		t.Fatal("in the town, a press where the Town button would be does nothing")
	}
}

func TestStandaloneLabelSaysTownWhenBridgeActive(t *testing.T) {
	if got := standaloneLabel(true); got != "In town or tap" {
		t.Fatalf("Extended on: %q", got)
	}
	if got := standaloneLabel(false); got != "Standalone only" {
		t.Fatalf("Extended off: %q", got)
	}
}

func TestCardCheckIsReusedWithinTTL(t *testing.T) {
	g := &Game{}
	m := station.Manifest{ID: "x", LoadMode: "placeholder"}
	now := time.Date(2026, 12, 22, 20, 0, 0, 0, time.UTC)
	g.cardCheck(m, now)
	at := g.cardChecks["x"].at
	g.cardCheck(m, now.Add(time.Second))
	if g.cardChecks["x"].at != at {
		t.Fatal("a second draw within the TTL must reuse the result, not stat the files again")
	}
	g.cardCheck(m, now.Add(cardCheckTTL))
	if g.cardChecks["x"].at == at {
		t.Fatal("after the TTL the status is checked again")
	}
}
