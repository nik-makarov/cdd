package picker

import (
	"runtime"
	"slices"
	"strings"

	"github.com/nik-makarov/cdd/internal/termtext"
)

func (m browser) entryActions(platform string) []keyHint {
	if len(m.visible) == 0 {
		return nil
	}
	actions := []keyHint{{"y", "[ Copy Path  y ]"}}
	if platform == "darwin" {
		actions = append(actions, keyHint{"copy-entry", "[ Copy ]"}, keyHint{"paste-entry", "[ Paste ]"})
		if m.visible[m.cursor].isDir() {
			actions = append(actions, keyHint{"f", "[ Finder  f ]"})
		}
	}
	if m.mutationAllowed() {
		actions = append(actions, keyHint{"r", "[ Rename  r ]"}, keyHint{"trash", "[ Delete ]"})
	}
	return actions
}

func (m browser) entryButtons() []viewLine {
	width, _ := m.viewWidth()
	if m.recent.focused || m.creating || m.filtering || m.mutation != nil || m.filePreview != nil || m.paste != nil {
		return nil
	}
	return m.buttonRows(m.entryActions(runtime.GOOS), width)
}

func (m browser) buttonRows(actions []keyHint, width int) []viewLine {
	var rows []viewLine
	var row viewLine
	used := 0
	for _, action := range actions {
		label := action.action
		size := termtext.Width(label)
		if size > width {
			continue
		}
		if len(row) > 0 && used+2+size > width {
			rows = append(rows, row)
			row, used = nil, 0
		}
		if len(row) > 0 {
			row = append(row, span{"  ", ""})
			used += 2
		}
		row = append(row, span{label, m.styles.Directory})
		used += size
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	for i, row := range rows {
		rows[i] = append(viewLine{{strings.Repeat(" ", (width-row.cells())/2), ""}}, row...)
	}
	return rows
}

func (m browser) entryButtonAt(x, y int) string {
	_, footer := m.frame()
	row := y - m.footerTop(footer)
	if row < 0 || row >= len(footer) {
		return ""
	}
	line := footer[row]
	if !slices.ContainsFunc(m.entryButtons(), func(buttons viewLine) bool { return slices.Equal(line, buttons) }) {
		return ""
	}
	_, left := m.viewWidth()
	return buttonAt(line, m.entryActions(runtime.GOOS), left, x)
}

func buttonAt(line viewLine, actions []keyHint, left, x int) string {
	for _, part := range line {
		right := left + termtext.Width(part.text)
		if x >= left && x < right {
			for _, action := range actions {
				if action.action == part.text {
					return action.key
				}
			}
			return ""
		}
		left = right
	}
	return ""
}
