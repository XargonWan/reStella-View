package platform

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCommandsPreferTheDesktopsOwnTool(t *testing.T) {
	r := Request{Kind: PickFolder, Title: "Pick it"}
	name := func(goos, desktop string) []string {
		var n []string
		for _, c := range commandsFor(goos, desktop, r) {
			n = append(n, filepath.Base(c.Path))
		}
		return n
	}
	if got := name("linux", "KDE"); strings.Join(got, ",") != "kdialog,zenity" {
		t.Fatal(got)
	}
	if got := name("linux", "GNOME"); strings.Join(got, ",") != "zenity,kdialog" {
		t.Fatal(got)
	}
	if got := name("linux", ""); got[0] != "zenity" {
		t.Fatal(got)
	}
	if got := name("windows", ""); len(got) != 1 || !strings.HasPrefix(got[0], "powershell") {
		t.Fatal(got)
	}
	if got := name("darwin", ""); got[0] != "osascript" {
		t.Fatal(got)
	}
}

func TestFileFiltersAndStartFolderReachTheTool(t *testing.T) {
	r := Request{Kind: PickFile, Title: "BIOS", Start: "/home/me/system", Exts: []string{".bin", ".sfc"}}
	z := strings.Join(zenityCmd(r).Args, " ")
	for _, want := range []string{"--title=BIOS", "*.bin", "*.BIN", "*.sfc", "All files", "--filename=/home/me/system/"} {
		if !strings.Contains(z, want) {
			t.Errorf("zenity lacks %q: %s", want, z)
		}
	}
	if strings.Contains(z, "--directory") {
		t.Error("a file chooser is not a directory chooser")
	}
	k := strings.Join(kdialogCmd(r).Args, " ")
	if !strings.Contains(k, "--getopenfilename /home/me/system") || !strings.Contains(k, "*.bin") {
		t.Errorf("kdialog: %s", k)
	}
	if !strings.Contains(strings.Join(zenityCmd(Request{Kind: PickFolder, Title: "x"}).Args, " "), "--directory") {
		t.Error("a folder chooser needs --directory")
	}
	if !strings.Contains(strings.Join(kdialogCmd(Request{Kind: PickFolder, Title: "x"}).Args, " "), "--getexistingdirectory") {
		t.Error("kdialog folder")
	}
}

func TestTitlesCannotBreakOutOfTheScripts(t *testing.T) {
	evil := "x'; Remove-Item -Recurse C:\\ ; '"
	ps := windowsCmd(Request{Kind: PickFolder, Title: evil, Start: evil}).Args
	script := ps[len(ps)-1]
	if strings.Contains(script, "x'; Remove") {
		t.Fatalf("an unescaped quote ends the string: %s", script)
	}
	if !strings.Contains(script, "x''; Remove-Item") {
		t.Fatalf("quotes must be doubled: %s", script)
	}
	osa := strings.Join(darwinCmd(Request{Title: `a" & (do shell script "x") & "`}).Args, " ")
	if strings.Contains(osa, `a" & (do`) {
		t.Fatalf("osascript string escaped: %s", osa)
	}
}

// fakeTool puts a script named like a chooser first in PATH.
func fakeTool(t *testing.T, name, body string) {
	if runtime.GOOS == "windows" {
		t.Skip("shell script stand-ins are for Unix")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("XDG_CURRENT_DESKTOP", "")
}

func pickSync(t *testing.T, r Request) (string, error, bool) {
	type res struct {
		p   string
		err error
	}
	ch := make(chan res, 1)
	handled := Pick(r, func(p string, err error) { ch <- res{p, err} })
	if !handled {
		return "", nil, false
	}
	select {
	case x := <-ch:
		return x.p, x.err, true
	case <-time.After(5 * time.Second):
		t.Fatal("the callback never came")
	}
	return "", nil, true
}

func TestPickReturnsTheChosenPathWithoutBlockingTheCaller(t *testing.T) {
	fakeTool(t, "zenity", "sleep 0.2; echo '/roms/my games'")
	start := time.Now()
	ch := make(chan string, 1)
	Pick(Request{Kind: PickFolder, Title: "t"}, func(p string, _ error) { ch <- p })
	if time.Since(start) > 150*time.Millisecond {
		t.Fatal("Pick must return at once; the dialog is somebody else's window")
	}
	if p := <-ch; p != "/roms/my games" {
		t.Fatalf("%q", p)
	}
}

func TestClosingTheDialogIsCancelledNotAnError(t *testing.T) {
	fakeTool(t, "zenity", "exit 1")
	if _, err, ok := pickSync(t, Request{Kind: PickFile, Title: "t"}); !ok || !errors.Is(err, ErrCancelled) {
		t.Fatalf("%v %v", ok, err)
	}
	fakeTool(t, "zenity", "exit 0")
	if _, err, _ := pickSync(t, Request{Kind: PickFile, Title: "t"}); !errors.Is(err, ErrCancelled) {
		t.Fatalf("an empty answer is a cancel: %v", err)
	}
}

func TestABrokenToolFallsToTheNextOne(t *testing.T) {
	fakeTool(t, "zenity", "exit 127")
	dir := filepath.Dir(mustLook(t, "zenity"))
	_ = os.WriteFile(filepath.Join(dir, "kdialog"), []byte("#!/bin/sh\necho /from/kdialog\n"), 0o755)
	p, err, ok := pickSync(t, Request{Kind: PickFolder, Title: "t"})
	if !ok || err != nil || p != "/from/kdialog" {
		t.Fatalf("%q %v %v", p, err, ok)
	}
}

func mustLook(t *testing.T, n string) string {
	p, err := lookIn(os.Getenv("PATH"), n)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func lookIn(dir, n string) (string, error) {
	p := filepath.Join(dir, n)
	_, err := os.Stat(p)
	return p, err
}

func TestNoChooserOnThisSystemMeansNotHandled(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		t.Skip()
	}
	t.Setenv("PATH", t.TempDir())
	if _, _, ok := pickSync(t, Request{Kind: PickFolder, Title: "t"}); ok {
		t.Fatal("with no zenity or kdialog the caller must use its own chooser")
	}
}

func TestAndroidDeliveryGoesToTheWaitingCallbackOnce(t *testing.T) {
	// The Android path does not depend on GOOS here: drive the delivery half directly.
	var got []string
	pendMu.Lock()
	pending = func(p string, err error) {
		if err != nil {
			got = append(got, "err:"+err.Error())
			return
		}
		got = append(got, p)
	}
	pendMu.Unlock()
	DeliverPick("/storage/emulated/0/Roms", "")
	DeliverPick("/second", "") // nobody is waiting any more
	if len(got) != 1 || got[0] != "/storage/emulated/0/Roms" {
		t.Fatalf("%v", got)
	}
	pendMu.Lock()
	pending = func(p string, err error) {
		got = append(got, "cancel:"+map[bool]string{true: "yes", false: "no"}[errors.Is(err, ErrCancelled)])
	}
	pendMu.Unlock()
	DeliverPick("", "")
	pendMu.Lock()
	pending = func(p string, err error) { got = append(got, "msg:"+err.Error()) }
	pendMu.Unlock()
	DeliverPick("", "cannot read that folder")
	if strings.Join(got[1:], "|") != "cancel:yes|msg:cannot read that folder" {
		t.Fatalf("%v", got)
	}
}
