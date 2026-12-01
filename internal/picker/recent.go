package picker

type recentPlaces struct {
	paths    []string
	cursor   int
	scroll   int // First display row, including wrapped path continuations.
	focused  bool
	revealed string // Keep hidden components of this path visible in the tree.
}

func (m *browser) revealRecent() {
	path := m.recent.paths[m.recent.cursor]
	if err := validateDirectory(path); err != nil {
		m.message = err.Error()
		return
	}
	next := *m
	next.recent.revealed, next.recent.focused = path, false
	next.query, next.filtering, next.showHelp = "", false, false
	if err := next.prepareOutline(path); err != nil {
		m.message = err.Error()
		return
	}
	if next.focusedPath() != path || !next.visible[next.cursor].isDir() {
		// A cached parent may predate the directory or a link along its path.
		next.refreshOutline()
		next.focusPath(path)
		if next.focusedPath() != path || !next.visible[next.cursor].isDir() {
			m.message = "Could not reveal the recent directory in the tree"
			return
		}
	}
	*m = next
}

func (m *browser) moveRecent(key string) {
	m.message = ""
	r := &m.recent
	if len(r.paths) == 0 {
		return
	}
	width, _ := m.viewWidth()
	rows := m.pageRows()
	list, start := m.recentPage(width, rows)
	r.scroll = start
	switch key {
	case "home", "end", "pgup", "pgdown":
		// Page by screen rows so every part of a multi-page path is reachable.
		from := max(list.first[r.cursor], start)
		to := m.nextCursor(key, from, len(list.rows))
		r.cursor = list.rows[to].entry
		r.scroll += to - from
	default:
		r.cursor = m.nextCursor(key, r.cursor, len(r.paths))
	}
	r.scroll = list.pageStart(*r, rows)
}

func (m *browser) handleRecent(key keyEvent) bool {
	r := &m.recent
	switch key.name {
	case "esc":
		if m.showHelp {
			m.showHelp = false
			return false
		}
		return true
	case "q":
		return true
	case "?":
		m.showHelp = !m.showHelp
	case "v":
		r.focused = false
		m.cycleView()
		r.focused = m.mode == outlineView
		return false
	case "up", "k", "down", "j", "home", "end", "pgup", "pgdown", "mouse-up", "mouse-down":
		m.moveRecent(key.name)
	case "enter", "confirm":
		if len(r.paths) > 0 {
			m.revealRecent()
		}
	}
	return false
}
