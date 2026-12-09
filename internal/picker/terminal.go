package picker

import (
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/nik-makarov/cdd/internal/platform"
	"github.com/nik-makarov/cdd/internal/termtext"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

var errCancelled = errors.New("selection cancelled")

type keyEvent struct {
	name string
	text string
	x, y int
	when time.Time
}

func runTerminal(m *browser, input, output *os.File) (err error) {
	m.styles = termtext.Palette(term.IsTerminal(int(output.Fd())), os.Getenv("TERM"), os.Getenv("NO_COLOR"))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	resize := make(chan os.Signal, 1)
	signal.Notify(resize, syscall.SIGWINCH)
	defer signal.Stop(resize)
	fd := int(input.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return wrapError("enable raw terminal mode", err)
	}
	var enablePaste, disablePaste string
	var pasteInput *bracketedPaste
	if runtime.GOOS == "darwin" {
		enablePaste, disablePaste = "\x1b[?2004h", "\x1b[?2004l"
		pasteInput = &bracketedPaste{}
	}
	defer func() {
		_, screenErr := io.WriteString(output, disablePaste+"\x1b[<u\x1b[?1000l\x1b[?1006l\x1b[0m\x1b[?25h\x1b[?1049l")
		restoreErr := term.Restore(fd, state)
		err = errors.Join(err, screenErr, restoreErr)
	}()
	if _, err := io.WriteString(output, "\x1b[?1049h\x1b[?25l\x1b[?1006h\x1b[?1000h\x1b[>1u"+enablePaste); err != nil {
		return wrapError("open terminal screen", err)
	}
	redraw := func() error {
		if width, height, err := term.GetSize(int(output.Fd())); err == nil && width > 0 && height > 0 {
			if width != m.width || height != m.height {
				m.lastClick = mouseClick{}
			}
			m.width, m.height = width, height
		}
		m.scroll = m.pageStart()
		_, err := io.WriteString(output, "\x1b[H\x1b[2J"+strings.ReplaceAll(m.view(), "\n", "\r\n"))
		return err
	}
	if err := redraw(); err != nil {
		return wrapError("draw terminal", err)
	}
	var actionDone chan actionResult
	var cancelAction context.CancelFunc
	var activeAction externalAction
	defer func() {
		if cancelAction != nil {
			cancelAction()
			<-actionDone
		}
	}()
	var pending []byte
	var lastInput time.Time
	var buffer [4096]byte
	poll := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	for {
		select {
		case <-ctx.Done():
			return errCancelled
		case result := <-actionDone:
			cancelAction()
			actionDone, cancelAction = nil, nil
			m.finishAction(activeAction, result)
			if err := redraw(); err != nil {
				return wrapError("redraw terminal", err)
			}
		case <-resize:
			if err := redraw(); err != nil {
				return wrapError("redraw terminal", err)
			}
		default:
		}
		if _, err := unix.Poll(poll, 50); err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			return wrapError("wait for terminal input", err)
		}
		if poll[0].Revents&(unix.POLLERR|unix.POLLHUP|unix.POLLNVAL) != 0 {
			return errCancelled
		}
		if poll[0].Revents&unix.POLLIN != 0 {
			n, err := unix.Read(fd, buffer[:])
			if err != nil {
				if errors.Is(err, unix.EINTR) || errors.Is(err, unix.EAGAIN) {
					continue
				}
				return wrapError("read terminal", err)
			}
			if n == 0 {
				return errCancelled
			}
			pending = append(pending, buffer[:n]...)
			lastInput = time.Now()
		}
		changed := false
		for len(pending) > 0 {
			key, consumed := pasteInput.decode(pending, time.Since(lastInput) >= 50*time.Millisecond, m)
			if consumed == 0 {
				break
			}
			pending = pending[consumed:]
			if key.name == "" && key.text == "" {
				continue
			}
			key.when = time.Now()
			if m.handle(key) {
				return nil
			}
			if key.name == "esc" && m.paste == nil && activeAction.kind == "review-paste" && cancelAction != nil {
				cancelAction()
			}
			if m.action.kind != "" {
				action := m.action
				m.action = externalAction{}
				if cancelAction != nil {
					// A fast paste must read the item just copied, even if both
					// shortcuts arrived in the same terminal packet.
					awaitCopy := action.kind == "prepare-paste" && (activeAction.kind == "copy-entry" || activeAction.kind == "copy")
					if !awaitCopy {
						cancelAction()
					}
					previous := <-actionDone
					cancelAction()
					actionDone, cancelAction = nil, nil
					if awaitCopy && previous.err != nil {
						m.paste, m.message = nil, previous.err.Error()
						changed = true
						continue
					}
					if action.kind == "preview" && action == activeAction {
						changed = true
						continue
					}
				}
				actionCtx, cancel := context.WithCancel(ctx)
				cancelAction, activeAction = cancel, action
				actionDone = make(chan actionResult, 1)
				go func(done chan<- actionResult) {
					done <- runBrowserAction(actionCtx, action)
				}(actionDone)
			}
			changed = true
		}
		// Finish any partial mouse report against the frame the user clicked.
		if len(pending) == 0 && m.expireMouseClick(time.Now()) {
			changed = true
		}
		if changed {
			if err := redraw(); err != nil {
				return wrapError("redraw terminal", err)
			}
		}
	}
}

type actionResult struct {
	entry *platform.CopyPlan
	err   error
}

func runBrowserAction(ctx context.Context, action externalAction) actionResult {
	if action.kind == "review-paste" {
		return actionResult{action.paste, action.paste.Resolve(ctx, action.choice)}
	}
	if runtime.GOOS == "darwin" {
		switch action.kind {
		case "prepare-paste", "copy-entry", "copy":
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
		}
		if action.kind == "prepare-paste" {
			source, err := platform.ReadClipboardEntry(ctx)
			if err != nil {
				return actionResult{err: err}
			}
			entry, err := platform.PrepareCopy(source, action.path)
			return actionResult{entry, err}
		}
	}
	return actionResult{err: runExternalAction(ctx, action, runtime.GOOS)}
}

func (m *browser) finishAction(action externalAction, result actionResult) {
	switch action.kind {
	case "trash":
		m.finishTrash(action, result.err)
	case "copy", "copy-entry":
		m.finishCopyPath(action, result.err)
	case "prepare-paste", "review-paste":
		if m.paste != nil {
			if result.err != nil {
				m.paste, m.message = nil, result.err.Error()
			} else if result.entry.Empty() {
				m.paste, m.notice = nil, "Nothing to paste"
			} else {
				m.paste.entry = result.entry
				m.paste.busy, m.paste.scroll = false, 0
			}
		}
	case "paste-entry":
		m.finishPaste(action.paste, result.err)
	default:
		if result.err != nil && !errors.Is(result.err, context.Canceled) {
			m.message = result.err.Error()
		}
	}
}

// decodeKey accepts fragmented UTF-8, CSI/SS3 keys, and terminal mouse reports.
// Unknown escape sequences are consumed, never inserted into text input.
func decodeKey(data []byte, expired bool) (keyEvent, int) {
	if len(data) == 0 {
		return keyEvent{}, 0
	}
	if data[0] == '\x1b' {
		if len(data) == 1 {
			if expired {
				return keyEvent{name: "esc"}, 1
			}
			return keyEvent{}, 0
		}
		if data[1] != '[' && data[1] != 'O' {
			// Alt+character. Consume the whole rune, including fragmented UTF-8.
			if !utf8.FullRune(data[1:]) && !expired {
				return keyEvent{}, 0
			}
			_, n := utf8.DecodeRune(data[1:])
			return keyEvent{}, 1 + n
		}
		// Consume the whole legacy packet if a terminal does not support SGR.
		if len(data) >= 3 && data[1] == '[' && data[2] == 'M' {
			if len(data) < 6 {
				if expired {
					return keyEvent{}, len(data)
				}
				return keyEvent{}, 0
			}
			if data[3] < 32 || data[4] < 33 || data[5] < 33 {
				return keyEvent{}, 6
			}
			return mouseKey(int(data[3])-32, int(data[4])-33, int(data[5])-33, false), 6
		}
		for i := 2; i < len(data); i++ {
			if data[i] >= 0x40 && data[i] <= 0x7e {
				sequence := string(data[2 : i+1])
				if data[1] == '[' && strings.HasPrefix(sequence, "<") {
					return decodeMouse(sequence), i + 1
				}
				if data[1] == '[' {
					return decodeCSIKey(sequence, runtime.GOOS), i + 1
				}
				name := ""
				switch sequence {
				case "A":
					name = "up"
				case "B":
					name = "down"
				case "C":
					name = "right"
				case "D":
					name = "left"
				case "H", "1~", "7~":
					name = "home"
				case "F", "4~", "8~":
					name = "end"
				case "5~":
					name = "pgup"
				case "6~":
					name = "pgdown"
				case "Z":
					name = "backtab"
				}
				return keyEvent{name: name}, i + 1
			}
		}
		if expired || len(data) > 64 {
			return keyEvent{}, len(data)
		}
		return keyEvent{}, 0
	}
	switch data[0] {
	case 3:
		return keyEvent{name: "ctrl+c"}, 1
	case 4:
		return keyEvent{name: "ctrl+d"}, 1
	case 18:
		return keyEvent{name: "ctrl+r"}, 1
	case 21:
		// Ghostty/agterm encode Cmd+Backspace as Ctrl+U even in kitty mode.
		// This ambiguous legacy byte only opens name confirmation on macOS.
		if runtime.GOOS == "darwin" {
			return keyEvent{name: "trash"}, 1
		}
		return keyEvent{}, 1
	case '\r', '\n':
		return keyEvent{name: "enter"}, 1
	case '\b', 127:
		return keyEvent{name: "backspace"}, 1
	case '\t':
		return keyEvent{name: "tab"}, 1
	}
	if !utf8.FullRune(data) && !expired {
		return keyEvent{}, 0
	}
	r, n := utf8.DecodeRune(data)
	if !unicode.IsPrint(r) || r == utf8.RuneError {
		return keyEvent{}, n
	}
	text := string(r)
	return keyEvent{name: text, text: text}, n
}
