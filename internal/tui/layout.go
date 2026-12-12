package tui

type rect struct{ x, y, w, h int }

func (r rect) inside(x, y int) bool { return x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h }

func (r rect) inset(n int) rect { return rect{r.x + n, r.y + n, max(0, r.w-2*n), max(0, r.h-2*n)} }

const (
	sidebarMinWidth  = 118
	sidebarMinHeight = 12
)

type layout struct {
	list, side, info, preview, rows   rect
	header, footer, border, rowHeight int
	columns, hints                    bool
}

func (m *Model) geometry() layout {
	w, h := max(0, m.width), max(0, m.height)
	u := m.ui
	l := layout{header: min(2, max(0, h-1)), rowHeight: 1}
	if h >= 5 {
		l.footer = 1
	}
	if h >= 8 && u.Status.ShowHints {
		l.hints = true
		l.footer++
	}
	if h >= 12 && u.Player.Style != "compact" && u.Player.Compact != "always" && (u.Player.Compact == "never" || w >= 100 && h >= 27) {
		l.footer++
	}
	if u.Borders != "none" && w >= 18 && h >= 8 {
		l.border = 1
	}
	body := rect{0, l.header, w, h - l.header - l.footer}
	if w >= sidebarMinWidth && body.h >= sidebarMinHeight && u.Navigation.Position != "top" {
		l.side = rect{0, body.y, 23, body.h}
		body.x += 23
		body.w -= 23
	}
	l.list = body
	if body.w >= 80 && body.h >= 7 {
		iw := min(body.w-46, max(30, min(u.Preview.MaxWidth+4, body.w*u.Preview.WidthPercent/100)))
		l.list.w -= iw
		l.info = rect{body.x + l.list.w, body.y, iw, body.h}
		if u.Preview.Position == "left" {
			l.info.x = body.x
			l.list.x += iw
		}
	} else if m.details != nil {
		l.info = body
		l.list = rect{}
	}
	r := l.list.inset(l.border)
	if l.border == 0 && r.h >= 4 {
		r.y++
		r.h--
	}
	l.columns = u.List.Style == "table" && u.List.ShowHeader && r.h >= 7 && r.w >= 36
	if l.columns {
		r.y++
		r.h--
	}
	if u.List.Style == "cards" && r.h >= 2 {
		l.rowHeight = 2
	}
	l.rows = r
	if u.Preview.Enabled && m.cfg.PreviewProtocol != "none" && m.cfg.PreviewProtocol != "off" && l.info.w > 0 && l.list.w > 0 {
		area := l.info.inset(l.border)
		pw := min(u.Preview.MaxWidth, area.w-2, (area.h-6)*32/9)
		if pw >= 16 {
			l.preview = rect{area.x + (area.w-pw)/2, area.y, pw, max(5, pw*9/32)}
		}
	}
	return l
}

func (m *Model) previewWidth() int { return m.geometry().preview.w }

func (l layout) visibleRows() int { return l.rows.h / l.rowHeight }

func (m *Model) visibleRows() int { return m.geometry().visibleRows() }

func (m *Model) detailWidth() int { l := m.geometry(); return max(1, l.info.inset(l.border).w) }

func (m *Model) detailRows() int { l := m.geometry(); return max(1, l.info.inset(l.border).h-3) }
