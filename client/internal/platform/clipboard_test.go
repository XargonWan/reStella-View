package platform

import (
	"reflect"
	"testing"
)

func TestClipboardCommands(t *testing.T) {
	first := func(cmds [][]string) []string {
		var names []string
		for _, c := range cmds {
			names = append(names, c[0])
		}
		return names
	}
	if got := first(clipboardCommands("linux", true)); !reflect.DeepEqual(got, []string{"wl-paste", "xclip", "xsel"}) {
		t.Fatalf("linux wayland: %v", got)
	}
	if got := first(clipboardCommands("linux", false)); !reflect.DeepEqual(got, []string{"xclip", "xsel"}) {
		t.Fatalf("linux x11: %v", got)
	}
	if got := clipboardCommands("linux", true)[0]; !reflect.DeepEqual(got, []string{"wl-paste", "--no-newline"}) {
		t.Fatalf("wl-paste args: %v", got)
	}
	if got := clipboardCommands("windows", false); len(got) != 1 || got[0][0] != "powershell" || got[0][len(got[0])-1] != "Get-Clipboard -Raw" {
		t.Fatalf("windows: %v", got)
	}
	if got := clipboardCommands("darwin", false); !reflect.DeepEqual(got, [][]string{{"pbpaste"}}) {
		t.Fatalf("darwin: %v", got)
	}
	if got := clipboardCommands("android", false); got != nil {
		t.Fatalf("android uses the Java bridge, got %v", got)
	}
}
