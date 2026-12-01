package picker

import (
	"context"
	"errors"
)

func (m *browser) copyPath() {
	if len(m.visible) == 0 {
		return
	}
	m.message, m.notice = "", ""
	m.action = externalAction{kind: "copy", path: m.focusedPath()}
}

func (m *browser) finishCopyPath(action externalAction, err error) {
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			m.message = err.Error()
		}
		return
	}
	m.notice = "Copied: " + action.path
}
