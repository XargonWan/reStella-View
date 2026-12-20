package platform

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
)

// Kind says what the user is asked to choose.
type Kind int

const (
	PickFolder Kind = iota
	PickFile
)

// Request is one question put to the operating system's own chooser.
type Request struct {
	Kind  Kind
	Title string
	Start string   // folder the dialog opens in ("" = the system's choice)
	Exts  []string // PickFile only, with the dot: ".bin". Empty = any file.
}

// ErrCancelled is what a closed dialog reports; callers treat it as "nothing happened".
var ErrCancelled = errors.New("cancelled")

// StartPick is set by the Android shell: it opens the system picker (Storage Access Framework) and returns "" when the
// dialog is up, or an error text. The answer comes later through DeliverPick.
var StartPick func(kind Kind, title string, exts []string) string

var (
	pendMu  sync.Mutex
	pending func(path string, err error)
)

// DeliverPick is called by the Android shell when the user has chosen (path) or backed out (path == "", msg may be "").
func DeliverPick(path, msg string) {
	pendMu.Lock()
	cb := pending
	pending = nil
	pendMu.Unlock()
	if cb == nil {
		return
	}
	switch {
	case path != "":
		cb(path, nil)
	case msg != "":
		cb("", errors.New(msg))
	default:
		cb("", ErrCancelled)
	}
}

// Pick opens the operating system's file or folder chooser. It never blocks the caller: cb is called exactly once, from
// another goroutine, with the chosen path or an error (ErrCancelled when the dialog was closed). The result is false
// when this system has no native chooser; the caller then uses its own.
func Pick(r Request, cb func(path string, err error)) bool {
	if runtime.GOOS == "android" {
		if StartPick == nil {
			return false
		}
		pendMu.Lock()
		if pending != nil {
			pendMu.Unlock()
			return true // one dialog at a time: the second tap is ignored, the first is still on screen
		}
		pending = cb
		pendMu.Unlock()
		if msg := StartPick(r.Kind, r.Title, r.Exts); msg != "" {
			pendMu.Lock()
			pending = nil
			pendMu.Unlock()
			go cb("", errors.New(msg))
		}
		return true
	}
	cmds := commandsFor(runtime.GOOS, os.Getenv("XDG_CURRENT_DESKTOP"), r)
	var usable []*exec.Cmd
	for _, c := range cmds {
		if _, err := exec.LookPath(c.Path); err == nil || strings.Contains(c.Path, string(os.PathSeparator)) && fileOK(c.Path) {
			usable = append(usable, c)
		}
	}
	if len(usable) == 0 {
		return false
	}
	go func() { cb(runFirst(usable)) }()
	return true
}

func fileOK(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }

// runFirst runs the first command that starts. Exit status 1 is the dialog being closed, not a failure.
func runFirst(cmds []*exec.Cmd) (string, error) {
	var last error = errors.New("no file chooser could be started")
	for _, c := range cmds {
		out, err := c.Output()
		if err == nil {
			if p := strings.TrimRight(strings.TrimSpace(string(out)), "\r\n"); p != "" {
				return p, nil
			}
			return "", ErrCancelled
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 {
			return "", ErrCancelled
		}
		last = err
	}
	return "", last
}

// commandsFor builds the chooser commands for a system, best first. Nothing is run here (a test reads the result).
func commandsFor(goos, desktop string, r Request) []*exec.Cmd {
	switch goos {
	case "windows":
		return []*exec.Cmd{windowsCmd(r)}
	case "darwin":
		return []*exec.Cmd{darwinCmd(r)}
	}
	kde := strings.Contains(strings.ToUpper(desktop), "KDE")
	z, k := zenityCmd(r), kdialogCmd(r)
	if kde {
		return []*exec.Cmd{k, z}
	}
	return []*exec.Cmd{z, k}
}

func zenityCmd(r Request) *exec.Cmd {
	args := []string{"--file-selection", "--title=" + r.Title}
	if r.Kind == PickFolder {
		args = append(args, "--directory")
	} else if len(r.Exts) > 0 {
		pat := make([]string, 0, len(r.Exts)*2)
		for _, e := range r.Exts {
			pat = append(pat, "*"+e, "*"+strings.ToUpper(e))
		}
		args = append(args, "--file-filter=Supported files | "+strings.Join(pat, " "), "--file-filter=All files | *")
	}
	if r.Start != "" {
		args = append(args, "--filename="+strings.TrimRight(r.Start, "/")+"/")
	}
	return exec.Command("zenity", args...)
}

func kdialogCmd(r Request) *exec.Cmd {
	start := r.Start
	if start == "" {
		start = "."
	}
	if r.Kind == PickFolder {
		return exec.Command("kdialog", "--title", r.Title, "--getexistingdirectory", start)
	}
	filter := "*|All files"
	if len(r.Exts) > 0 {
		var pat []string
		for _, e := range r.Exts {
			pat = append(pat, "*"+e, "*"+strings.ToUpper(e))
		}
		filter = strings.Join(pat, " ") + "|Supported files\n*|All files"
	}
	return exec.Command("kdialog", "--title", r.Title, "--getopenfilename", start, filter)
}

func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func windowsCmd(r Request) *exec.Cmd {
	var script string
	if r.Kind == PickFolder {
		script = "Add-Type -AssemblyName System.Windows.Forms; $d = New-Object System.Windows.Forms.FolderBrowserDialog; " +
			"$d.Description = " + psQuote(r.Title) + "; $d.ShowNewFolderButton = $false; "
		if r.Start != "" {
			script += "$d.SelectedPath = " + psQuote(r.Start) + "; "
		}
		script += "if ($d.ShowDialog() -eq 'OK') { [Console]::Out.Write($d.SelectedPath) } else { exit 1 }"
	} else {
		script = "Add-Type -AssemblyName System.Windows.Forms; $d = New-Object System.Windows.Forms.OpenFileDialog; " +
			"$d.Title = " + psQuote(r.Title) + "; "
		if len(r.Exts) > 0 {
			var pat []string
			for _, e := range r.Exts {
				pat = append(pat, "*"+e)
			}
			script += "$d.Filter = " + psQuote("Supported files|"+strings.Join(pat, ";")+"|All files|*.*") + "; "
		}
		if r.Start != "" {
			script += "$d.InitialDirectory = " + psQuote(r.Start) + "; "
		}
		script += "if ($d.ShowDialog() -eq 'OK') { [Console]::Out.Write($d.FileName) } else { exit 1 }"
	}
	return exec.Command("powershell", "-NoProfile", "-NonInteractive", "-STA", "-WindowStyle", "Hidden", "-Command", script)
}

func darwinCmd(r Request) *exec.Cmd {
	q := func(s string) string { return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) }
	what := "file"
	if r.Kind == PickFolder {
		what = "folder"
	}
	return exec.Command("osascript", "-e", `POSIX path of (choose `+what+` with prompt "`+q(r.Title)+`")`)
}
