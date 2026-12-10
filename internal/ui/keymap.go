package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
)

// Hint represents a single contextual key hint shown in the footer bar.
type Hint struct {
	Key  string
	Desc string
}

// KeyMap centralizes keyboard bindings and help descriptions.
type KeyMap struct {
	Up         key.Binding
	Down       key.Binding
	PageUp     key.Binding
	PageDown   key.Binding
	Top        key.Binding
	Bottom     key.Binding
	Enter      key.Binding
	Back       key.Binding
	Quit       key.Binding
	Help       key.Binding
	Theme      key.Binding
	Filter     key.Binding
	Sort       key.Binding
	PlayPause  key.Binding
	Stop       key.Binding
	Next       key.Binding
	Prev       key.Binding
	VolUp      key.Binding
	VolDown    key.Binding
	Loop       key.Binding
	SeekBack   key.Binding
	SeekFwd    key.Binding
	MoveUp     key.Binding
	MoveDown   key.Binding
	AddToPL    key.Binding
	Delete     key.Binding
	NowPlaying key.Binding
}

// DefaultKeyMap provides the standard hybrid (arrows + vim) bindings.
var DefaultKeyMap = KeyMap{
	Up:         key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:       key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	PageUp:     key.NewBinding(key.WithKeys("pgup", "ctrl+u"), key.WithHelp("pgup", "page up")),
	PageDown:   key.NewBinding(key.WithKeys("pgdown", "ctrl+d"), key.WithHelp("pgdn", "page down")),
	Top:        key.NewBinding(key.WithKeys("home", "g"), key.WithHelp("g/home", "top")),
	Bottom:     key.NewBinding(key.WithKeys("end", "G"), key.WithHelp("G/end", "bottom")),
	Enter:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select/play")),
	Back:       key.NewBinding(key.WithKeys("esc", "h"), key.WithHelp("esc/h", "back")),
	Quit:       key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	Help:       key.NewBinding(key.WithKeys("?", "f1"), key.WithHelp("?", "help")),
	Theme:      key.NewBinding(key.WithKeys("T"), key.WithHelp("T", "theme")),
	Filter:     key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
	Sort:       key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "sort")),
	PlayPause:  key.NewBinding(key.WithKeys("p", " "), key.WithHelp("space/p", "pause/play")),
	Stop:       key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "stop")),
	Next:       key.NewBinding(key.WithKeys(">", "tab"), key.WithHelp("tab/>", "next track")),
	Prev:       key.NewBinding(key.WithKeys("<", "shift+tab"), key.WithHelp("s-tab/<", "prev track")),
	VolUp:      key.NewBinding(key.WithKeys("+", "=", "plus"), key.WithHelp("+/-", "volume")),
	VolDown:    key.NewBinding(key.WithKeys("-", "minus"), key.WithHelp("-", "vol down")),
	Loop:       key.NewBinding(key.WithKeys("r", "R", "repeat"), key.WithHelp("r", "loop mode")),
	SeekBack:   key.NewBinding(key.WithKeys("left", ","), key.WithHelp("←/→", "seek ±5s")),
	SeekFwd:    key.NewBinding(key.WithKeys("right", "."), key.WithHelp("[/]", "seek ±15s")),
	MoveUp:     key.NewBinding(key.WithKeys("K", "ctrl+up"), key.WithHelp("K/J", "reorder")),
	MoveDown:   key.NewBinding(key.WithKeys("J", "ctrl+down"), key.WithHelp("J", "move down")),
	AddToPL:    key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add to PL")),
	Delete:     key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "remove")),
	NowPlaying: key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "player")),
}

// RenderHintBar renders contextual key hints fitting cleanly inside maxWidth,
// keeping the most important hints on the left and preserving `? help` on the right when present.
func RenderHintBar(t Theme, hints []Hint, maxWidth int) string {
	if maxWidth <= 0 {
		maxWidth = 80
	}
	sep := " " + t.Subtle.Render(t.Glyphs.Dot) + " "
	sepW := DisplayWidth(sep)

	rendered := make([]string, len(hints))
	widths := make([]int, len(hints))
	for i, h := range hints {
		part := t.KeyHint.Render(h.Key) + " " + t.KeyDesc.Render(h.Desc)
		rendered[i] = part
		widths[i] = DisplayWidth(part)
	}

	if len(rendered) == 0 {
		return ""
	}

	// Keep the last hint if it is "? help" so help stays discoverable.
	hasHelp := hints[len(hints)-1].Key == "?"
	var kept []string
	curW := 0

	helpW := 0
	if hasHelp {
		helpW = widths[len(widths)-1]
	}

	limit := len(rendered)
	if hasHelp {
		limit--
	}

	for i := 0; i < limit; i++ {
		need := widths[i]
		if len(kept) > 0 {
			need += sepW
		}
		reserve := 0
		if hasHelp {
			reserve = helpW + sepW
		}
		if curW+need+reserve <= maxWidth {
			kept = append(kept, rendered[i])
			curW += need
		} else {
			break
		}
	}

	if hasHelp {
		if len(kept) == 0 || curW+sepW+helpW <= maxWidth {
			kept = append(kept, rendered[len(rendered)-1])
		}
	}

	if len(kept) == 0 {
		return TruncateWidth(rendered[0], maxWidth, t.Glyphs.Ellipsis)
	}
	return strings.Join(kept, sep)
}
