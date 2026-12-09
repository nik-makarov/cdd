package picker

import (
	"strconv"

	"github.com/nik-makarov/cdd/internal/platform"
	"github.com/nik-makarov/cdd/internal/termtext"
)

type pastePrompt struct {
	entry  *platform.CopyPlan
	busy   bool
	scroll int
}

func (m *browser) clipboardEntry(key string) {
	if len(m.visible) == 0 {
		return
	}
	m.message, m.notice = "", ""
	if key == "copy-entry" {
		m.action = externalAction{kind: key, path: m.focusedPath()}
		return
	}
	m.showHelp = false
	m.paste = &pastePrompt{}
	m.action = externalAction{kind: "prepare-paste", path: m.highlightedDirectory()}
}

func pasteOptions(merge bool) []keyHint {
	var options []keyHint
	if merge {
		options = append(options, keyHint{"m", "[ Merge  m ]"}, keyHint{"M", "[ Merge all  M ]"})
	}
	return append(options, keyHint{"k", "[ Keep both  k ]"}, keyHint{"s", "[ Skip  s ]"},
		keyHint{"S", "[ Skip all  S ]"}, keyHint{"esc", "[ Cancel  Esc ]"})
}

func (m *browser) handlePaste(key keyEvent) {
	prompt := m.paste
	if key.name == "esc" && (!prompt.busy || prompt.entry == nil) {
		m.paste, m.message = nil, ""
		return
	}
	if prompt.busy || prompt.entry == nil {
		return
	}
	width, margin := m.viewWidth()
	layout := m.pasteLayout(width)
	if layout.visible < 1 {
		return
	}
	switch key.name {
	case "up", "mouse-up":
		prompt.scroll = max(0, prompt.scroll-1)
		return
	case "down", "mouse-down":
		prompt.scroll = min(prompt.scroll+1, max(0, layout.pathLines-layout.visible))
		return
	case "mouse-left":
		// The controls are the final rows of the centered modal.
		row := key.y - (m.height-len(layout.rows))/2 - (len(layout.rows) - len(layout.buttons))
		if row < 0 || row >= len(layout.buttons) {
			return
		}
		key.name = buttonAt(layout.buttons[row], layout.options, margin, key.x)
	}
	conflict := prompt.entry.Conflict()
	if conflict == nil {
		if key.name == "enter" {
			prompt.busy = true
			m.action = externalAction{kind: "paste-entry", paste: prompt.entry}
		}
		return
	}
	var choice platform.PasteChoice
	switch key.name {
	case "esc":
		m.paste = nil
		return
	case "m", "M":
		if !conflict.CanMerge() {
			return
		}
		choice = platform.Merge
		if key.name == "M" {
			choice = platform.MergeAll
		}
	case "k":
		choice = platform.KeepBoth
	case "s":
		choice = platform.Skip
	case "S":
		choice = platform.SkipAll
	default:
		return
	}
	m.action = externalAction{kind: "review-paste", paste: prompt.entry, choice: choice}
	// The background review owns the plan until it returns the next decision.
	prompt.entry, prompt.busy = nil, true
}

func (m *browser) finishPaste(p *platform.CopyPlan, copyErr error) {
	m.paste = nil
	if m.mode == outlineView {
		m.refreshOutline()
	} else {
		focus := m.focusedPath()
		items, err := readEntries(m.path)
		if err != nil {
			m.message = err.Error()
		} else {
			m.entries = items
			m.refilter()
			m.focusPath(focus)
			m.refreshContext()
		}
	}
	if copyErr != nil {
		m.message = copyErr.Error()
	} else {
		m.notice = "Pasted: " + p.Destination()
	}
}

// Quote control characters and wrap long paths so the complete destination can be reviewed.
func (m browser) pastePathRows() []viewLine {
	width, _ := m.viewWidth()
	plan := m.paste.entry
	paths := []string{plan.Destination()}
	if conflict := plan.Conflict(); conflict != nil {
		paths[0] = conflict.Destination()
	} else {
		paths = append(paths, plan.AlternatePaths()...)
	}
	var rows []viewLine
	for i, path := range paths {
		path = strconv.Quote(path)
		if i > 0 {
			path = "Keep both at " + path
		}
		for path != "" {
			line := termtext.Truncate(path, width)
			if line == "" { // The terminal cannot fit even one wide character.
				return nil
			}
			rows = append(rows, viewLine{{line, m.styles.Accent}})
			path = path[len(line):]
		}
	}
	return rows
}

type pasteLayout struct {
	rows, buttons      []viewLine
	options            []keyHint
	pathLines, visible int
}

func (m browser) pasteLayout(width int) pasteLayout {
	prompt := m.paste
	if prompt.entry == nil {
		if prompt.busy {
			return pasteLayout{rows: []viewLine{{{"Checking name conflicts...", m.styles.Strong}}, m.hints([]keyHint{{"Esc", "cancel"}})}}
		}
		return pasteLayout{rows: []viewLine{{{"Reading file clipboard...", m.styles.Strong}}, m.hints([]keyHint{{"Esc", "cancel"}})}}
	}
	layout := pasteLayout{}
	title, source := "Paste to", prompt.entry.Source()
	controls := []viewLine{m.hints([]keyHint{{"Enter", "paste"}, {"Esc", "cancel"}})}
	if prompt.busy {
		title = "Copying to"
		controls[0] = m.hints([]keyHint{{"Ctrl+C", "exit"}})
	} else if conflict := prompt.entry.Conflict(); conflict != nil {
		title, source = "Name already exists", conflict.Source()
		layout.options = pasteOptions(conflict.CanMerge())
		controls = m.buttonRows(layout.options, width)
		for _, option := range layout.options {
			if termtext.Width(option.action) > width {
				controls = nil
				break
			}
		}
		layout.buttons = controls
	}
	pathRows := m.pastePathRows()
	layout.pathLines, layout.visible = len(pathRows), m.height-1-len(controls)
	if layout.visible < 1 || len(controls) == 0 || len(pathRows) == 0 {
		return pasteLayout{rows: []viewLine{{{"Enlarge terminal to review the destination", m.styles.Strong}}, m.hints([]keyHint{{"Esc", "cancel"}})}}
	}
	if len(pathRows) > layout.visible {
		title += " (Up/Down to scroll)"
		start := min(prompt.scroll, len(pathRows)-layout.visible)
		pathRows = pathRows[start : start+layout.visible]
	}
	rows := []viewLine{{{title, m.styles.Strong}}}
	rows = append(rows, pathRows...)
	rows = append(rows, controls...)
	if len(rows)+2 <= m.height {
		source = "From " + strconv.Quote(source)
		rows = append([]viewLine{{{termtext.Tail(source, width), m.styles.Muted}}, nil}, rows...)
	}
	layout.rows = rows
	return layout
}

func (m browser) pasteView() string {
	width, margin := m.viewWidth()
	return m.modalView(m.pasteLayout(width).rows, width, margin)
}
