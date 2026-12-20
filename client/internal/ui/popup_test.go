package ui

import (
	"testing"

	"github.com/XargonWan/reStella-View/client/internal/update"
)

func TestFirstLinesStripsMarkdownAndKeepsN(t *testing.T) {
	got := firstLines("## What's new\n\n- one\n* two\n> three\nfour\nfive", 4)
	if got != "What's new  one  two  three" {
		t.Fatalf("%q", got)
	}
	if firstLines("", 3) != "" {
		t.Fatal("empty notes")
	}
}

func TestUpdatePopupOnlyForAnAutomaticCheckInTheMenu(t *testing.T) {
	g := &Game{}
	if g.updatePopupActive() {
		t.Fatal("nothing to show")
	}
	g.upd = &update.Info{Tag: "v9", Newer: true}
	g.updPopup = true
	if !g.updatePopupActive() {
		t.Fatal("an update found by the automatic check asks")
	}
	g.mode = modeRunning
	if g.updatePopupActive() {
		t.Fatal("never over a running game")
	}
	g.mode = modeMenu
	g.busy = "downloading v9"
	if g.updatePopupActive() {
		t.Fatal("not while downloading")
	}
	g.busy = ""
	g.dismissUpdatePopup()
	if g.updatePopupActive() {
		t.Fatal("Later closes it for this launch")
	}
	g.updPopup = true
	g.upd.Newer = false
	if g.updatePopupActive() {
		t.Fatal("no popup without a newer release")
	}
}

func TestUpdateNowDoesNothingWhileBusy(t *testing.T) {
	g := &Game{busy: "downloading v9"}
	g.upd = &update.Info{Tag: "v9", Newer: true}
	g.updateNow() // must neither start a second download nor a check
	if g.busy != "downloading v9" {
		t.Fatalf("busy changed: %q", g.busy)
	}
}
