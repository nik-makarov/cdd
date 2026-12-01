package picker

import (
	"path/filepath"
	"unicode"
	"unicode/utf8"
)

func (m *browser) beginTrash() {
	edit, err := m.mutationTarget()
	if err != nil {
		m.message = err.Error()
		return
	}
	name := filepath.Base(edit.path)
	if !utf8.ValidString(name) {
		m.message = "Cannot confirm a name that is not valid UTF-8"
		return
	}
	for _, r := range name {
		if !unicode.IsPrint(r) {
			m.message = "Cannot confirm a name containing terminal control characters"
			return
		}
	}
	edit.kind = "trash"
	m.mutation, m.message, m.showHelp = edit, "", false
	m.lastClick = mouseClick{}
}

func trashPrefix(name string) string {
	runes := []rune(name)
	return string(runes[:min(4, len(runes))])
}

func (edit entryMutation) trashConfirmed() bool {
	name := filepath.Base(edit.path)
	return edit.input == name || edit.input == trashPrefix(name)
}

func (m *browser) confirmTrash() {
	edit := m.mutation
	if !edit.trashConfirmed() {
		m.message = "Confirmation does not match the name"
		return
	}
	if err := edit.validate(); err != nil {
		m.message = err.Error()
		return
	}
	edit.busy, m.message = true, ""
	snapshot := *edit
	m.action = externalAction{kind: "trash", path: edit.resolved, target: &snapshot}
}

func (m *browser) finishTrash(action externalAction, err error) {
	edit := m.mutation
	m.mutation = nil
	if action.target != nil {
		m.refreshMutation(action.target.path, filepath.Dir(action.target.path))
	}
	if err != nil {
		if edit != nil {
			edit.busy, edit.input = false, ""
			m.mutation = edit
		}
		m.message = err.Error()
	}
}
