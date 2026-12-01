package picker

import (
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/nik-makarov/cdd/internal/settings"
	"github.com/nik-makarov/cdd/internal/termtext"
	"golang.org/x/term"
)

// Select runs the terminal browser. Cancelling returns an empty path.
func Select(start string, hidden bool, recentFile string, stderr io.Writer) (string, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", wrapError("resolve starting dir", err)
	}
	m, err := newBrowser(abs, hidden)
	if err != nil {
		return "", err
	}
	if origin, err := os.Getwd(); err == nil {
		m.origin = origin
	}
	// Command substitution redirects stdout, but normally leaves stdin and
	// stderr connected to the terminal. Fall back to /dev/tty when necessary.
	input, output := os.Stdin, os.Stderr
	if !term.IsTerminal(int(input.Fd())) || !term.IsTerminal(int(output.Fd())) {
		tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
		if err != nil {
			return "", wrapError("an interactive terminal is required", err)
		}
		defer tty.Close()
		input, output = tty, tty
	}
	m.restoreViewPreference(settings.Path("last-view"))
	m.recent.paths, err = settings.ReadRecent(recentFile)
	if err != nil {
		io.WriteString(stderr, "cdd: could not load recent places: "+termtext.Display(err.Error())+"\n")
	}
	m.config, err = settings.Read(settings.Path("config.json"))
	if err != nil {
		if m.message != "" {
			m.message += "; "
		}
		m.message += "Could not load config: " + err.Error()
	}
	if err := runTerminal(&m, input, output); err != nil {
		if errors.Is(err, errCancelled) {
			return "", nil
		}
		return "", wrapError("terminal session", err)
	}
	return m.selected, nil
}
