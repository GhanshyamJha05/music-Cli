package ui

import (
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/GhanshyamJha05/music-Cli/internal/player"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// ThemePreset identifies a built-in color theme.
type ThemePreset int

const (
	ThemeCatppuccinMocha ThemePreset = iota
	ThemeTokyoNight
	ThemeAmberStudio
	ThemeGruvboxWarm
	ThemeRosePine
	ThemeNordFrost
	ThemeEmeraldVinyl
)

// VizMode controls the Now Playing visualizer rendering style.
type VizMode int

const (
	VizSpectrum VizMode = iota
	VizWaveform
	VizMinimal
)

func (v VizMode) Label() string {
	switch v {
	case VizWaveform:
		return "Waveform"
	case VizMinimal:
		return "Minimal"
	default:
		return "Spectrum"
	}
}

// DeckMode controls the Now Playing centerpiece art/deck display.
type DeckMode int

const (
	DeckCover DeckMode = iota
	DeckCassette
	DeckVinyl
)

func (d DeckMode) Label() string {
	switch d {
	case DeckCassette:
		return "Cassette"
	case DeckVinyl:
		return "Vinyl"
	default:
		return "Cover"
	}
}

type themeDef struct {
	Name       string
	Tagline    string
	Accent     lipgloss.AdaptiveColor
	AccentSoft lipgloss.AdaptiveColor
	Success    lipgloss.AdaptiveColor
	Warning    lipgloss.AdaptiveColor
	Error      lipgloss.AdaptiveColor
	Info       lipgloss.AdaptiveColor
	SpecLow    lipgloss.AdaptiveColor
	SpecMid    lipgloss.AdaptiveColor
	SpecHigh   lipgloss.AdaptiveColor
	SpecPeak   lipgloss.AdaptiveColor
	Border     lipgloss.AdaptiveColor
	SelectedFg lipgloss.AdaptiveColor
}

var allThemes = []themeDef{
	{
		Name:       "Catppuccin Mocha",
		Tagline:    "Soft mauve & peach twilight",
		Accent:     lipgloss.AdaptiveColor{Light: "#8839EF", Dark: "#CBA6F7"},
		AccentSoft: lipgloss.AdaptiveColor{Light: "#FE640B", Dark: "#FAB387"},
		Success:    lipgloss.AdaptiveColor{Light: "#40A02B", Dark: "#A6E3A1"},
		Warning:    lipgloss.AdaptiveColor{Light: "#DF8E1D", Dark: "#F9E2AF"},
		Error:      lipgloss.AdaptiveColor{Light: "#D20F39", Dark: "#F38BA8"},
		Info:       lipgloss.AdaptiveColor{Light: "#1E66F5", Dark: "#89B4FA"},
		SpecLow:    lipgloss.AdaptiveColor{Light: "#7287FD", Dark: "#89B4FA"},
		SpecMid:    lipgloss.AdaptiveColor{Light: "#8839EF", Dark: "#CBA6F7"},
		SpecHigh:   lipgloss.AdaptiveColor{Light: "#FE640B", Dark: "#FAB387"},
		SpecPeak:   lipgloss.AdaptiveColor{Light: "#D20F39", Dark: "#F38BA8"},
		Border:     lipgloss.AdaptiveColor{Light: "#BCC0CC", Dark: "#45475A"},
		SelectedFg: lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#11111B"},
	},
	{
		Name:       "Tokyo Night",
		Tagline:    "Neon blue & violet skyline",
		Accent:     lipgloss.AdaptiveColor{Light: "#2E7DE9", Dark: "#7AA2F7"},
		AccentSoft: lipgloss.AdaptiveColor{Light: "#007197", Dark: "#7DCFFF"},
		Success:    lipgloss.AdaptiveColor{Light: "#587539", Dark: "#9ECE6A"},
		Warning:    lipgloss.AdaptiveColor{Light: "#8C6C3E", Dark: "#E0AF68"},
		Error:      lipgloss.AdaptiveColor{Light: "#F52A65", Dark: "#F7768E"},
		Info:       lipgloss.AdaptiveColor{Light: "#9854F1", Dark: "#BB9AF7"},
		SpecLow:    lipgloss.AdaptiveColor{Light: "#2E7DE9", Dark: "#3D59A1"},
		SpecMid:    lipgloss.AdaptiveColor{Light: "#007197", Dark: "#7AA2F7"},
		SpecHigh:   lipgloss.AdaptiveColor{Light: "#007197", Dark: "#7DCFFF"},
		SpecPeak:   lipgloss.AdaptiveColor{Light: "#9854F1", Dark: "#BB9AF7"},
		Border:     lipgloss.AdaptiveColor{Light: "#C4C8DA", Dark: "#3B4261"},
		SelectedFg: lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#16161E"},
	},
	{
		Name:       "Amber Studio",
		Tagline:    "Warm analog console orange",
		Accent:     lipgloss.AdaptiveColor{Light: "#C2410C", Dark: "#FF7A00"},
		AccentSoft: lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#FFB74D"},
		Success:    lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#34D399"},
		Warning:    lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#FBBF24"},
		Error:      lipgloss.AdaptiveColor{Light: "#DC2626", Dark: "#F87171"},
		Info:       lipgloss.AdaptiveColor{Light: "#0284C7", Dark: "#38BDF8"},
		SpecLow:    lipgloss.AdaptiveColor{Light: "#9A3412", Dark: "#A84300"},
		SpecMid:    lipgloss.AdaptiveColor{Light: "#C2410C", Dark: "#FF7A00"},
		SpecHigh:   lipgloss.AdaptiveColor{Light: "#D97706", Dark: "#FFB74D"},
		SpecPeak:   lipgloss.AdaptiveColor{Light: "#DC2626", Dark: "#FFE082"},
		Border:     lipgloss.AdaptiveColor{Light: "#D4D4D8", Dark: "#3F3F46"},
		SelectedFg: lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#121212"},
	},
	{
		Name:       "Gruvbox Warm",
		Tagline:    "Retro earthy copper & aqua",
		Accent:     lipgloss.AdaptiveColor{Light: "#AF3A03", Dark: "#FE8019"},
		AccentSoft: lipgloss.AdaptiveColor{Light: "#B57614", Dark: "#FABD2F"},
		Success:    lipgloss.AdaptiveColor{Light: "#79740E", Dark: "#B8BB26"},
		Warning:    lipgloss.AdaptiveColor{Light: "#B57614", Dark: "#FABD2F"},
		Error:      lipgloss.AdaptiveColor{Light: "#9D0006", Dark: "#FB4934"},
		Info:       lipgloss.AdaptiveColor{Light: "#427B58", Dark: "#8EC07C"},
		SpecLow:    lipgloss.AdaptiveColor{Light: "#427B58", Dark: "#8EC07C"},
		SpecMid:    lipgloss.AdaptiveColor{Light: "#79740E", Dark: "#B8BB26"},
		SpecHigh:   lipgloss.AdaptiveColor{Light: "#B57614", Dark: "#FABD2F"},
		SpecPeak:   lipgloss.AdaptiveColor{Light: "#AF3A03", Dark: "#FE8019"},
		Border:     lipgloss.AdaptiveColor{Light: "#D5C4A1", Dark: "#504945"},
		SelectedFg: lipgloss.AdaptiveColor{Light: "#FBF1C7", Dark: "#1D2021"},
	},
	{
		Name:       "Rose Pine",
		Tagline:    "Muted rose, iris & coastal foam",
		Accent:     lipgloss.AdaptiveColor{Light: "#D7827E", Dark: "#EBBCBA"},
		AccentSoft: lipgloss.AdaptiveColor{Light: "#907AA9", Dark: "#C4A7E7"},
		Success:    lipgloss.AdaptiveColor{Light: "#286983", Dark: "#9CCFD8"},
		Warning:    lipgloss.AdaptiveColor{Light: "#EA9D34", Dark: "#F6C177"},
		Error:      lipgloss.AdaptiveColor{Light: "#B4637A", Dark: "#EB6F92"},
		Info:       lipgloss.AdaptiveColor{Light: "#56949F", Dark: "#31748F"},
		SpecLow:    lipgloss.AdaptiveColor{Light: "#56949F", Dark: "#31748F"},
		SpecMid:    lipgloss.AdaptiveColor{Light: "#286983", Dark: "#9CCFD8"},
		SpecHigh:   lipgloss.AdaptiveColor{Light: "#907AA9", Dark: "#C4A7E7"},
		SpecPeak:   lipgloss.AdaptiveColor{Light: "#B4637A", Dark: "#EB6F92"},
		Border:     lipgloss.AdaptiveColor{Light: "#DFDAD9", Dark: "#403D52"},
		SelectedFg: lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#191724"},
	},
	{
		Name:       "Nord Frost",
		Tagline:    "Arctic cyan & aurora green",
		Accent:     lipgloss.AdaptiveColor{Light: "#5E81AC", Dark: "#88C0D0"},
		AccentSoft: lipgloss.AdaptiveColor{Light: "#4C566A", Dark: "#81A1C1"},
		Success:    lipgloss.AdaptiveColor{Light: "#4F772D", Dark: "#A3BE8C"},
		Warning:    lipgloss.AdaptiveColor{Light: "#B48EAD", Dark: "#EBCB8B"},
		Error:      lipgloss.AdaptiveColor{Light: "#BF616A", Dark: "#BF616A"},
		Info:       lipgloss.AdaptiveColor{Light: "#5E81AC", Dark: "#8FBCBB"},
		SpecLow:    lipgloss.AdaptiveColor{Light: "#5E81AC", Dark: "#5E81AC"},
		SpecMid:    lipgloss.AdaptiveColor{Light: "#5E81AC", Dark: "#81A1C1"},
		SpecHigh:   lipgloss.AdaptiveColor{Light: "#4C566A", Dark: "#88C0D0"},
		SpecPeak:   lipgloss.AdaptiveColor{Light: "#4F772D", Dark: "#A3BE8C"},
		Border:     lipgloss.AdaptiveColor{Light: "#D8DEE9", Dark: "#434C5E"},
		SelectedFg: lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#2E3440"},
	},
	{
		Name:       "Emerald Vinyl",
		Tagline:    "Crisp studio mint & deep emerald",
		Accent:     lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#1DB954"},
		AccentSoft: lipgloss.AdaptiveColor{Light: "#0D9488", Dark: "#2DD4BF"},
		Success:    lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#4ADE80"},
		Warning:    lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#FBBF24"},
		Error:      lipgloss.AdaptiveColor{Light: "#DC2626", Dark: "#F87171"},
		Info:       lipgloss.AdaptiveColor{Light: "#0284C7", Dark: "#38BDF8"},
		SpecLow:    lipgloss.AdaptiveColor{Light: "#166534", Dark: "#15803D"},
		SpecMid:    lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#1DB954"},
		SpecHigh:   lipgloss.AdaptiveColor{Light: "#0D9488", Dark: "#2DD4BF"},
		SpecPeak:   lipgloss.AdaptiveColor{Light: "#0284C7", Dark: "#A7F3D0"},
		Border:     lipgloss.AdaptiveColor{Light: "#D4D4D8", Dark: "#2F3E35"},
		SelectedFg: lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#09100B"},
	},
}

func themeConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".music-Cli", "ui_theme.txt")
}

// LoadSavedThemePreset reads the user's persisted theme preference, defaulting to Catppuccin Mocha.
func LoadSavedThemePreset() ThemePreset {
	p := themeConfigPath()
	if p == "" {
		return ThemeCatppuccinMocha
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ThemeCatppuccinMocha
	}
	name := strings.TrimSpace(string(data))
	for i, td := range allThemes {
		if strings.EqualFold(td.Name, name) {
			return ThemePreset(i)
		}
	}
	return ThemeCatppuccinMocha
}

// SaveThemePreset persists the selected theme name to disk (best-effort).
func SaveThemePreset(preset ThemePreset) {
	p := themeConfigPath()
	if p == "" {
		return
	}
	idx := int(preset)
	if idx < 0 || idx >= len(allThemes) {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0755)
	_ = os.WriteFile(p, []byte(allThemes[idx].Name+"\n"), 0644)
}

// Glyphs holds Unicode or ASCII symbols depending on terminal capability.
type Glyphs struct {
	ASCII       bool
	Arrow       string
	ArrowDown   string
	SortAsc     string
	SortDesc    string
	Check       string
	Cross       string
	Warn        string
	Dot         string
	Play        string
	Pause       string
	Stop        string
	Note        string
	LoopAll     string
	LoopOne     string
	LoopOff     string
	ShuffleOn   string
	ShuffleOff  string
	Ellipsis    string
	BoxBorder   lipgloss.Border
	FocusBorder lipgloss.Border
	ProgBlocks  []string
	EqBars      []string
}

// Theme holds semantic styles derived from the active preset and color capabilities.
type Theme struct {
	Preset        ThemePreset
	Name          string
	Tagline       string
	NoColor       bool
	ReducedMotion bool
	Glyphs        Glyphs

	// Semantic colors
	AccentColor      lipgloss.TerminalColor
	AccentSoftColor  lipgloss.TerminalColor
	SuccessColor     lipgloss.TerminalColor
	WarningColor     lipgloss.TerminalColor
	ErrorColor       lipgloss.TerminalColor
	InfoColor        lipgloss.TerminalColor
	TextPrimaryColor lipgloss.TerminalColor
	TextMutedColor   lipgloss.TerminalColor
	TextSubtleColor  lipgloss.TerminalColor
	BorderColor      lipgloss.TerminalColor
	SelectedFgColor  lipgloss.TerminalColor
	SelectedBgColor  lipgloss.TerminalColor
	SpecColors       [4]lipgloss.TerminalColor

	// Semantic styles
	Brand        lipgloss.Style
	Title        lipgloss.Style
	Subtitle     lipgloss.Style
	Body         lipgloss.Style
	Muted        lipgloss.Style
	Subtle       lipgloss.Style
	Accent       lipgloss.Style
	AccentSoft   lipgloss.Style
	Selected     lipgloss.Style
	PlayingRow   lipgloss.Style
	NavActive    lipgloss.Style
	NavInactive  lipgloss.Style
	SectionTitle lipgloss.Style
	TableHeader  lipgloss.Style
	Divider      lipgloss.Style
	Panel        lipgloss.Style
	PanelFocused lipgloss.Style
	Modal        lipgloss.Style
	Dock         lipgloss.Style
	HeaderBar    lipgloss.Style
	KeyHint      lipgloss.Style
	KeyDesc      lipgloss.Style
	InputBox     lipgloss.Style
	InputFocused lipgloss.Style
	Success      lipgloss.Style
	Warning      lipgloss.Style
	Error        lipgloss.Style
	Info         lipgloss.Style
	BadgeAccent  lipgloss.Style
	BadgePlay    lipgloss.Style
	BadgePause   lipgloss.Style
	BadgeMuted   lipgloss.Style
}

// DetectEnvCapabilities checks environment variables for NO_COLOR, TERM=dumb,
// ASCII mode, and reduced-motion preferences.
func DetectEnvCapabilities() (noColor, ascii, reducedMotion bool) {
	if os.Getenv("NO_COLOR") != "" || strings.EqualFold(os.Getenv("TERM"), "dumb") || os.Getenv("MUSIC_NO_COLOR") != "" {
		noColor = true
	}
	if os.Getenv("MUSIC_ASCII") == "1" || strings.EqualFold(os.Getenv("TERM"), "dumb") {
		ascii = true
	}
	if os.Getenv("MUSIC_REDUCED_MOTION") == "1" || os.Getenv("REDUCED_MOTION") == "1" || strings.EqualFold(os.Getenv("TERM"), "dumb") {
		reducedMotion = true
	}
	return noColor, ascii, reducedMotion
}

func defaultGlyphs(ascii bool) Glyphs {
	if ascii {
		return Glyphs{
			ASCII:       true,
			Arrow:       ">",
			ArrowDown:   "v",
			SortAsc:     "^",
			SortDesc:    "v",
			Check:       "+",
			Cross:       "x",
			Warn:        "!",
			Dot:         "*",
			Play:        ">",
			Pause:       "||",
			Stop:        "[]",
			Note:        "*",
			LoopAll:     "R:ALL",
			LoopOne:     "R:1",
			LoopOff:     "R:OFF",
			ShuffleOn:   "SHUF",
			ShuffleOff:  "SEQ",
			Ellipsis:    "...",
			BoxBorder:   lipgloss.ASCIIBorder(),
			FocusBorder: lipgloss.ASCIIBorder(),
			ProgBlocks:  []string{" ", "#", "#", "#", "#", "#", "#", "#", "#"},
			EqBars:      []string{"_", ".", "-", "=", "^", "#", "|", "!"},
		}
	}
	return Glyphs{
		ASCII:       false,
		Arrow:       "▸",
		ArrowDown:   "▾",
		SortAsc:     "▴",
		SortDesc:    "▾",
		Check:       "✓",
		Cross:       "✗",
		Warn:        "!",
		Dot:         "⋅",
		Play:        "▶",
		Pause:       "⏸",
		Stop:        "■",
		Note:        "♫",
		LoopAll:     "↻ ALL",
		LoopOne:     "↻ ONE",
		LoopOff:     "↻ OFF",
		ShuffleOn:   "⇄ SHUF",
		ShuffleOff:  "→ SEQ",
		Ellipsis:    "…",
		BoxBorder:   lipgloss.RoundedBorder(),
		FocusBorder: lipgloss.ThickBorder(),
		ProgBlocks:  []string{" ", "▏", "▎", "▍", "▌", "▋", "▊", "▉", "█"},
		EqBars:      []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"},
	}
}

// NewTheme builds a complete semantic Theme for the given preset and flags.
func NewTheme(preset ThemePreset, noColor, ascii, reducedMotion bool) Theme {
	idx := int(preset)
	if idx < 0 || idx >= len(allThemes) {
		preset = ThemeCatppuccinMocha
		idx = 0
	}
	def := allThemes[idx]
	g := defaultGlyphs(ascii)
	t := Theme{
		Preset:        preset,
		Name:          def.Name,
		Tagline:       def.Tagline,
		NoColor:       noColor,
		ReducedMotion: reducedMotion,
		Glyphs:        g,
	}

	if noColor {
		t.AccentColor = lipgloss.NoColor{}
		t.AccentSoftColor = lipgloss.NoColor{}
		t.SuccessColor = lipgloss.NoColor{}
		t.WarningColor = lipgloss.NoColor{}
		t.ErrorColor = lipgloss.NoColor{}
		t.InfoColor = lipgloss.NoColor{}
		t.TextPrimaryColor = lipgloss.NoColor{}
		t.TextMutedColor = lipgloss.NoColor{}
		t.TextSubtleColor = lipgloss.NoColor{}
		t.BorderColor = lipgloss.NoColor{}
		t.SelectedFgColor = lipgloss.NoColor{}
		t.SelectedBgColor = lipgloss.NoColor{}
		t.SpecColors = [4]lipgloss.TerminalColor{lipgloss.NoColor{}, lipgloss.NoColor{}, lipgloss.NoColor{}, lipgloss.NoColor{}}

		t.Brand = lipgloss.NewStyle().Bold(true)
		t.Title = lipgloss.NewStyle().Bold(true)
		t.Subtitle = lipgloss.NewStyle().Faint(true)
		t.Body = lipgloss.NewStyle()
		t.Muted = lipgloss.NewStyle().Faint(true)
		t.Subtle = lipgloss.NewStyle().Faint(true)
		t.Accent = lipgloss.NewStyle().Bold(true)
		t.AccentSoft = lipgloss.NewStyle().Bold(true)
		t.Selected = lipgloss.NewStyle().Reverse(true).Bold(true)
		t.PlayingRow = lipgloss.NewStyle().Bold(true).Underline(true)
		t.NavActive = lipgloss.NewStyle().Reverse(true).Bold(true)
		t.NavInactive = lipgloss.NewStyle()
		t.SectionTitle = lipgloss.NewStyle().Bold(true).Faint(true)
		t.TableHeader = lipgloss.NewStyle().Bold(true).Underline(true)
		t.Divider = lipgloss.NewStyle().Faint(true)
		t.Panel = lipgloss.NewStyle().Border(g.BoxBorder).Padding(0, 1)
		t.PanelFocused = lipgloss.NewStyle().Border(g.FocusBorder).Padding(0, 1)
		t.Modal = lipgloss.NewStyle().Border(g.FocusBorder).Padding(1, 2)
		t.Dock = lipgloss.NewStyle().Border(g.BoxBorder, true, false, false, false).Padding(0, 1)
		t.HeaderBar = lipgloss.NewStyle().Bold(true)
		t.KeyHint = lipgloss.NewStyle().Bold(true)
		t.KeyDesc = lipgloss.NewStyle().Faint(true)
		t.InputBox = lipgloss.NewStyle().Border(g.BoxBorder).Padding(0, 1)
		t.InputFocused = lipgloss.NewStyle().Border(g.FocusBorder).Padding(0, 1)
		t.Success = lipgloss.NewStyle().Bold(true)
		t.Warning = lipgloss.NewStyle().Bold(true)
		t.Error = lipgloss.NewStyle().Bold(true)
		t.Info = lipgloss.NewStyle().Bold(true)
		t.BadgeAccent = lipgloss.NewStyle().Reverse(true).Padding(0, 1).Bold(true)
		t.BadgePlay = lipgloss.NewStyle().Reverse(true).Padding(0, 1).Bold(true)
		t.BadgePause = lipgloss.NewStyle().Bold(true).Padding(0, 1).Underline(true)
		t.BadgeMuted = lipgloss.NewStyle().Faint(true).Padding(0, 1)
		return t
	}

	t.TextPrimaryColor = lipgloss.AdaptiveColor{Light: "#18181B", Dark: "#F4F4F5"}
	t.TextMutedColor = lipgloss.AdaptiveColor{Light: "#52525B", Dark: "#A1A1AA"}
	t.TextSubtleColor = lipgloss.AdaptiveColor{Light: "#71717A", Dark: "#585B70"}
	t.BorderColor = def.Border
	t.AccentColor = def.Accent
	t.AccentSoftColor = def.AccentSoft
	t.SuccessColor = def.Success
	t.WarningColor = def.Warning
	t.ErrorColor = def.Error
	t.InfoColor = def.Info
	t.SelectedFgColor = def.SelectedFg
	t.SelectedBgColor = def.Accent
	t.SpecColors = [4]lipgloss.TerminalColor{def.SpecLow, def.SpecMid, def.SpecHigh, def.SpecPeak}

	t.Brand = lipgloss.NewStyle().Bold(true).Foreground(t.AccentColor)
	t.Title = lipgloss.NewStyle().Bold(true).Foreground(t.TextPrimaryColor)
	t.Subtitle = lipgloss.NewStyle().Foreground(t.TextMutedColor)
	t.Body = lipgloss.NewStyle().Foreground(t.TextPrimaryColor)
	t.Muted = lipgloss.NewStyle().Foreground(t.TextMutedColor)
	t.Subtle = lipgloss.NewStyle().Foreground(t.TextSubtleColor)
	t.Accent = lipgloss.NewStyle().Foreground(t.AccentColor).Bold(true)
	t.AccentSoft = lipgloss.NewStyle().Foreground(t.AccentSoftColor).Bold(true)
	t.Selected = lipgloss.NewStyle().
		Foreground(t.SelectedFgColor).
		Background(t.SelectedBgColor).
		Bold(true)
	t.PlayingRow = lipgloss.NewStyle().Foreground(t.AccentSoftColor).Bold(true)
	t.NavActive = lipgloss.NewStyle().
		Foreground(t.SelectedFgColor).
		Background(t.SelectedBgColor).
		Bold(true)
	t.NavInactive = lipgloss.NewStyle().Foreground(t.TextMutedColor)
	t.SectionTitle = lipgloss.NewStyle().Foreground(t.TextMutedColor).Bold(true)
	t.TableHeader = lipgloss.NewStyle().Foreground(t.TextMutedColor).Bold(true)
	t.Divider = lipgloss.NewStyle().Foreground(t.BorderColor)
	t.Panel = lipgloss.NewStyle().
		Border(g.BoxBorder).
		BorderForeground(t.BorderColor).
		Padding(0, 1)
	t.PanelFocused = lipgloss.NewStyle().
		Border(g.BoxBorder).
		BorderForeground(t.AccentColor).
		Padding(0, 1)
	t.Modal = lipgloss.NewStyle().
		Border(g.BoxBorder).
		BorderForeground(t.AccentColor).
		Padding(1, 2)
	t.Dock = lipgloss.NewStyle().
		Border(g.BoxBorder, true, false, false, false).
		BorderForeground(t.BorderColor).
		Padding(0, 1)
	t.HeaderBar = lipgloss.NewStyle().
		Border(g.BoxBorder, false, false, true, false).
		BorderForeground(t.BorderColor).
		Padding(0, 1)
	t.KeyHint = lipgloss.NewStyle().Foreground(t.AccentSoftColor).Bold(true)
	t.KeyDesc = lipgloss.NewStyle().Foreground(t.TextMutedColor)
	t.InputBox = lipgloss.NewStyle().
		Border(g.BoxBorder).
		BorderForeground(t.BorderColor).
		Padding(0, 1)
	t.InputFocused = lipgloss.NewStyle().
		Border(g.BoxBorder).
		BorderForeground(t.AccentColor).
		Padding(0, 1)
	t.Success = lipgloss.NewStyle().Foreground(t.SuccessColor).Bold(true)
	t.Warning = lipgloss.NewStyle().Foreground(t.WarningColor).Bold(true)
	t.Error = lipgloss.NewStyle().Foreground(t.ErrorColor).Bold(true)
	t.Info = lipgloss.NewStyle().Foreground(t.InfoColor).Bold(true)
	t.BadgeAccent = lipgloss.NewStyle().
		Foreground(t.SelectedFgColor).
		Background(t.AccentColor).
		Padding(0, 1).
		Bold(true)
	t.BadgePlay = lipgloss.NewStyle().
		Foreground(t.SelectedFgColor).
		Background(t.AccentColor).
		Padding(0, 1).
		Bold(true)
	t.BadgePause = lipgloss.NewStyle().
		Foreground(t.SelectedFgColor).
		Background(t.WarningColor).
		Padding(0, 1).
		Bold(true)
	t.BadgeMuted = lipgloss.NewStyle().
		Foreground(t.TextMutedColor).
		Padding(0, 1)
	return t
}

// ThemeSwatches renders 4 color preview blocks for a given preset (ASCII-safe under NO_COLOR).
func ThemeSwatches(preset ThemePreset, noColor, ascii bool) string {
	idx := int(preset)
	if idx < 0 || idx >= len(allThemes) {
		idx = 0
	}
	if noColor {
		if ascii {
			return "[*][*][*][*]"
		}
		return "■■■■"
	}
	def := allThemes[idx]
	block := "██"
	if ascii {
		block = "##"
	}
	cols := []lipgloss.AdaptiveColor{def.SpecLow, def.Accent, def.AccentSoft, def.SpecPeak}
	var b strings.Builder
	for _, c := range cols {
		b.WriteString(lipgloss.NewStyle().Foreground(c).Render(block))
	}
	return b.String()
}

// ── Display-width safe text helpers ───────────────────────────────────────────

// DisplayWidth measures terminal cell width accurately (grapheme & ANSI aware).
func DisplayWidth(s string) int {
	return lipgloss.Width(s)
}

// TruncateWidth truncates s so its rendered cell width does not exceed maxCells,
// appending ellipsis when clipped. Handles CJK, emoji, and combining marks safely.
func TruncateWidth(s string, maxCells int, ellipsis string) string {
	if maxCells <= 0 {
		return ""
	}
	if DisplayWidth(s) <= maxCells {
		return s
	}
	ew := DisplayWidth(ellipsis)
	if maxCells <= ew {
		return ansi.Truncate(s, maxCells, "")
	}
	return ansi.Truncate(s, maxCells, ellipsis)
}

// PadRightWidth pads s on the right with spaces to exact cell width targetCells.
func PadRightWidth(s string, targetCells int) string {
	w := DisplayWidth(s)
	if w >= targetCells {
		return s
	}
	return s + strings.Repeat(" ", targetCells-w)
}

// PadLeftWidth pads s on the left with spaces to exact cell width targetCells.
func PadLeftWidth(s string, targetCells int) string {
	w := DisplayWidth(s)
	if w >= targetCells {
		return s
	}
	return strings.Repeat(" ", targetCells-w) + s
}

func truncate(s string, max int) string {
	return TruncateWidth(s, max, "…")
}

// ── Visual Widgets ────────────────────────────────────────────────────────────

// Logo renders the studio wordmark adapted to terminal width.
func (t Theme) Logo(maxWidth int) string {
	if maxWidth >= 50 && !t.Glyphs.ASCII {
		art := []string{
			" ███╗   ███╗██╗   ██╗███████╗██╗ ██████╗",
			" ████╗ ████║██║   ██║██╔════╝██║██╔════╝",
			" ██╔████╔██║██║   ██║███████╗██║██║     ",
			" ██║╚██╔╝██║██║   ██║╚════██║██║██║     ",
			" ██║ ╚═╝ ██║╚██████╔╝███████║██║╚██████╗",
			" ╚═╝     ╚═╝ ╚═════╝ ╚══════╝╚═╝ ╚═════╝",
		}
		var out []string
		for i, line := range art {
			c := t.SpecColors[i%4]
			if t.NoColor {
				out = append(out, t.Brand.Render(line))
			} else {
				out = append(out, lipgloss.NewStyle().Foreground(c).Bold(true).Render(line))
			}
		}
		return strings.Join(out, "\n")
	}
	return t.Brand.Render("MUSIC-CLI // TERMINAL STUDIO")
}

// CoverArt renders procedural mosaic / vinyl art seeded deterministically from track metadata.
// Uses half-block cells for crisp geometric color art without relying on Sixel/Kitty.
func (t Theme) CoverArt(title, artist string, frame int, playing bool) string {
	if t.Glyphs.ASCII {
		center := "o"
		if playing && !t.ReducedMotion && frame%2 == 0 {
			center = "*"
		}
		art := strings.Join([]string{
			"+---------+",
			"| .-----. |",
			"| | (" + center + ") | |",
			"| '-----' |",
			"+---------+",
		}, "\n")
		if playing {
			return t.Accent.Render(art)
		}
		return t.Muted.Render(art)
	}

	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(strings.TrimSpace(title + "|" + artist))))
	seed := h.Sum32()

	// 12x5 cell symmetric mosaic with a vinyl center ring
	cols := 12
	rows := 5
	var lines []string
	for r := 0; r < rows; r++ {
		var row strings.Builder
		for c := 0; c < cols; c++ {
			// Center vinyl spindle at rows 2, cols 5..6
			if r == 2 && (c == 5 || c == 6) {
				sym := "◎"
				if c == 6 {
					sym = " "
				}
				if playing && !t.ReducedMotion && frame%4 < 2 && c == 5 {
					sym = "◉"
				}
				row.WriteString(t.Accent.Render(sym))
				continue
			}

			// Horizontal mirror symmetry for pleasant album-cover balance
			mc := c
			if mc >= cols/2 {
				mc = cols - 1 - mc
			}
			bit := (seed >> ((r*6 + mc) % 24)) & 1
			colorIdx := int((seed>>((r+mc)%16))%4) % 4
			if playing && !t.ReducedMotion && (frame/3+r+mc)%7 == 0 {
				colorIdx = (colorIdx + 1) % 4
			}

			fg := t.SpecColors[colorIdx]
			bg := t.SpecColors[(colorIdx+1)%4]
			glyph := "▀"
			if bit == 0 {
				glyph = "▄"
			}
			if (r == 0 || r == rows-1) && (c == 0 || c == cols-1) {
				glyph = "▪"
			}
			if t.NoColor {
				if bit == 1 {
					row.WriteString("▓")
				} else {
					row.WriteString("░")
				}
			} else {
				row.WriteString(lipgloss.NewStyle().Foreground(fg).Background(bg).Render(glyph))
			}
		}
		lines = append(lines, row.String())
	}

	borderStyle := t.Muted
	if playing {
		borderStyle = t.Accent
	}
	return lipgloss.NewStyle().
		Border(t.Glyphs.BoxBorder).
		BorderForeground(borderStyle.GetForeground()).
		Render(strings.Join(lines, "\n"))
}

// ProgressBar renders a smooth sub-cell progress bar using 1/8th blocks (or ASCII fallback).
func (t Theme) ProgressBar(percent float64, width int) string {
	if width <= 0 {
		width = 24
	}
	if percent < 0 {
		percent = 0
	}
	if percent > 1 {
		percent = 1
	}

	if t.Glyphs.ASCII {
		filled := int(math.Round(percent * float64(width)))
		if filled > width {
			filled = width
		}
		return t.Accent.Render(strings.Repeat("#", filled)) +
			t.Subtle.Render(strings.Repeat("-", width-filled))
	}

	totalEighths := int(math.Round(percent * float64(width*8)))
	fullCells := totalEighths / 8
	rem := totalEighths % 8

	var filledStr strings.Builder
	for i := 0; i < fullCells && i < width; i++ {
		filledStr.WriteString("█")
	}

	partialStr := ""
	emptyCount := width - fullCells
	if fullCells < width && rem > 0 {
		partialStr = t.Glyphs.ProgBlocks[rem]
		emptyCount--
	}
	if emptyCount < 0 {
		emptyCount = 0
	}

	var emptyStr strings.Builder
	for i := 0; i < emptyCount; i++ {
		emptyStr.WriteString("─")
	}

	return t.Accent.Render(filledStr.String()) +
		t.AccentSoft.Render(partialStr) +
		t.Subtle.Render(emptyStr.String())
}

// VolumeBar renders a compact volume meter.
func (t Theme) VolumeBar(vol float64, width int) string {
	if width <= 0 {
		width = 12
	}
	if vol < 0 {
		vol = 0
	}
	if vol > 1 {
		vol = 1
	}
	filled := int(math.Round(float64(width) * vol))
	if filled > width {
		filled = width
	}
	empty := width - filled

	fillChar := "█"
	emptyChar := "░"
	if t.Glyphs.ASCII {
		fillChar = "#"
		emptyChar = "."
	}

	barStyle := t.Success
	if vol < 0.25 {
		barStyle = t.Error
	} else if vol < 0.55 {
		barStyle = t.Warning
	}
	return barStyle.Render(strings.Repeat(fillChar, filled)) +
		t.Subtle.Render(strings.Repeat(emptyChar, empty))
}

// VisualizerBars renders a compact single-row equalizer bar strip (for dock/sidebar),
// reacting to live AudioMetrics when available.
func (t Theme) VisualizerBars(bars int, frame int, playing bool, metrics player.AudioMetrics) string {
	if bars <= 0 {
		bars = 12
	}
	levels := t.Glyphs.EqBars
	var b strings.Builder

	for i := 0; i < bars; i++ {
		lvl := 0
		if playing && !t.ReducedMotion {
			var norm float64
			if metrics.Active {
				norm = sampleBand(metrics.Bands, i, bars)
			} else {
				phase := float64(frame)*0.58 + float64(i)*0.75
				norm = (math.Sin(phase) + math.Cos(phase*0.61+float64(i)*0.33) + 2.0) / 4.0
			}
			lvl = int(math.Round(norm * float64(len(levels)-1)))
			lvl = maxInt(0, minInt(len(levels)-1, lvl))
		}
		ch := levels[lvl]
		if !playing {
			b.WriteString(t.Subtle.Render(ch))
		} else if t.NoColor {
			b.WriteString(t.Accent.Render(ch))
		} else {
			colorIdx := (lvl * 4) / len(levels)
			if colorIdx > 3 {
				colorIdx = 3
			}
			b.WriteString(lipgloss.NewStyle().Foreground(t.SpecColors[colorIdx]).Render(ch))
		}
	}
	return b.String()
}

// SpectrumVisualizer renders a rich multi-row cava-style spectrum or mirrored waveform,
// driven by real-time FFT AudioMetrics when playing.
func (t Theme) SpectrumVisualizer(width, rows, frame int, playing bool, mode VizMode, metrics player.AudioMetrics) string {
	if mode == VizMinimal || rows <= 1 {
		return t.VisualizerBars(width, frame, playing, metrics)
	}
	if width < 8 {
		width = 8
	}
	if rows > 6 {
		rows = 6
	}

	levels := t.Glyphs.EqBars // 8 sub-levels per cell
	heights := make([]float64, width)

	for x := 0; x < width; x++ {
		if !playing {
			heights[x] = 0.08
			continue
		}
		if t.ReducedMotion {
			heights[x] = 0.35 + 0.25*math.Sin(float64(x)*0.45)
			continue
		}
		if metrics.Active {
			val := sampleBand(metrics.Bands, x, width)
			if val < 0.06 {
				val = 0.06
			}
			if val > 1.0 {
				val = 1.0
			}
			heights[x] = val
			continue
		}
		// Fallback harmonic envelope when no live PCM stream is active (e.g. unit tests)
		pos := float64(x) / float64(maxInt(1, width-1))
		bassEnv := 1.0 - 0.32*pos
		f := float64(frame)
		w1 := math.Sin(f*0.52 + float64(x)*0.38)
		w2 := math.Cos(f*0.87 - float64(x)*0.61)
		w3 := math.Sin(f*1.31 + float64(x)*0.95)
		val := ((w1*0.48 + w2*0.34 + w3*0.18) + 1.0) / 2.0
		val = math.Pow(val, 1.15) * bassEnv
		if val < 0.06 {
			val = 0.06
		}
		if val > 1.0 {
			val = 1.0
		}
		heights[x] = val
	}

	if mode == VizWaveform {
		return t.renderMirroredWaveform(heights, rows, playing)
	}

	// Render top row -> bottom row
	var out []string
	for r := rows - 1; r >= 0; r-- {
		var line strings.Builder
		rowColorIdx := (r * 4) / rows
		if rowColorIdx > 3 {
			rowColorIdx = 3
		}
		cellStyle := t.Subtle
		if playing {
			if t.NoColor {
				cellStyle = t.Accent
			} else {
				cellStyle = lipgloss.NewStyle().Foreground(t.SpecColors[rowColorIdx])
			}
		}

		for x := 0; x < width; x++ {
			totalEighths := int(math.Round(heights[x] * float64(rows*8)))
			rowBase := r * 8
			fill := totalEighths - rowBase
			if fill <= 0 {
				line.WriteString(" ")
			} else if fill >= 8 {
				line.WriteString(cellStyle.Render(levels[len(levels)-1]))
			} else {
				line.WriteString(cellStyle.Render(levels[fill-1]))
			}
		}
		out = append(out, line.String())
	}
	return strings.Join(out, "\n")
}

func sampleBand(bands [player.SpectrumBands]float64, col, totalCols int) float64 {
	if totalCols <= 1 {
		return bands[0]
	}
	pos := float64(col) / float64(totalCols-1) * float64(player.SpectrumBands-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo < 0 {
		lo = 0
	}
	if hi >= player.SpectrumBands {
		hi = player.SpectrumBands - 1
	}
	frac := pos - float64(lo)
	return bands[lo]*(1-frac) + bands[hi]*frac
}

// VUMeter renders a stereo Left/Right live audio level meter.
func (t Theme) VUMeter(metrics player.AudioMetrics, playing bool, barWidth int) string {
	if barWidth < 6 {
		barWidth = 6
	}
	renderChannel := func(label string, rms, peak float64) string {
		if !playing || !metrics.Active {
			rms = 0
			peak = 0
		}
		filled := int(math.Round(rms * float64(barWidth)))
		peakPos := int(math.Round(peak * float64(barWidth-1)))
		if filled > barWidth {
			filled = barWidth
		}

		fillCh := "█"
		emptyCh := "·"
		peakCh := "┃"
		if t.Glyphs.ASCII {
			fillCh = "#"
			emptyCh = "."
			peakCh = "|"
		}

		var b strings.Builder
		b.WriteString(t.KeyHint.Render(label) + " ")
		for i := 0; i < barWidth; i++ {
			if i < filled {
				if t.NoColor {
					b.WriteString(t.Accent.Render(fillCh))
				} else {
					cIdx := (i * 4) / barWidth
					if cIdx > 3 {
						cIdx = 3
					}
					b.WriteString(lipgloss.NewStyle().Foreground(t.SpecColors[cIdx]).Render(fillCh))
				}
			} else if peak > 0.05 && i == peakPos {
				b.WriteString(t.Warning.Render(peakCh))
			} else {
				b.WriteString(t.Subtle.Render(emptyCh))
			}
		}
		return b.String()
	}
	return renderChannel("L", metrics.LeftRMS, metrics.LeftPeak) + "  " + renderChannel("R", metrics.RightRMS, metrics.RightPeak)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// WaveformScrubber renders a SoundCloud-style variable-height waveform track bar
// with played progress highlighted and a sharp playhead cursor.
func (t Theme) WaveformScrubber(title, artist string, percent float64, width int) string {
	if width < 10 {
		width = 10
	}
	if percent < 0 {
		percent = 0
	}
	if percent > 1 {
		percent = 1
	}

	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(strings.TrimSpace(title + "|" + artist))))
	seed := h.Sum32()

	head := int(math.Round(percent * float64(width-1)))
	if percent == 0 {
		head = 0
	}
	levels := t.Glyphs.EqBars

	var b strings.Builder
	for x := 0; x < width; x++ {
		if x == head {
			cur := "┃"
			if t.Glyphs.ASCII {
				cur = "|"
			}
			if t.NoColor {
				b.WriteString(t.Title.Render(cur))
			} else {
				b.WriteString(lipgloss.NewStyle().Foreground(t.SpecColors[3]).Bold(true).Render(cur))
			}
			continue
		}

		// Deterministic musical silhouette (intro ramp + rhythmic peaks + outro taper)
		pos := float64(x) / float64(maxInt(1, width-1))
		env := 0.55 + 0.45*math.Sin(pos*math.Pi)
		s1 := math.Sin(pos*19.0 + float64(seed%37)*0.4)
		s2 := math.Cos(pos*43.0 + float64((seed>>6)%29)*0.5)
		s3 := math.Sin(pos*89.0 + float64((seed>>12)%17)*0.7)
		val := ((s1*0.45 + s2*0.35 + s3*0.20) + 1.0) / 2.0
		amp := clamp01((0.20 + 0.78*val) * env)

		lvl := int(math.Round(amp * float64(len(levels)-1)))
		lvl = maxInt(0, minInt(len(levels)-1, lvl))
		ch := levels[lvl]

		if x < head {
			if t.NoColor {
				b.WriteString(t.Accent.Render(ch))
			} else {
				cIdx := 1
				if amp > 0.65 {
					cIdx = 2
				}
				b.WriteString(lipgloss.NewStyle().Foreground(t.SpecColors[cIdx]).Render(ch))
			}
		} else {
			b.WriteString(t.Subtle.Render(ch))
		}
	}
	return b.String()
}

// CassetteDeck renders an animated retro cassette tape with spinning reels and shifting spool.
func (t Theme) CassetteDeck(title string, pct float64, frame int, playing bool) string {
	if pct < 0 {
		pct = 0
	}
	if pct > 1 {
		pct = 1
	}

	reels := []string{"◐", "◓", "◑", "◒"}
	if t.Glyphs.ASCII {
		reels = []string{"|", "/", "-", "\\"}
	}
	reelL := reels[0]
	reelR := reels[2%len(reels)]
	if playing && !t.ReducedMotion {
		reelL = reels[frame%len(reels)]
		reelR = reels[(frame+2)%len(reels)]
	}

	tapeW := 12
	filled := int(math.Round(pct * float64(tapeW)))
	if filled > tapeW {
		filled = tapeW
	}
	spoolFill := strings.Repeat("▓", filled) + strings.Repeat("░", tapeW-filled)
	if t.Glyphs.ASCII {
		spoolFill = strings.Repeat("#", filled) + strings.Repeat(".", tapeW-filled)
	}

	pctText := fmt.Sprintf("%3d%%", int(math.Round(pct*100)))
	lblText := PadRightWidth(TruncateWidth(title, 21, t.Glyphs.Ellipsis), 21)

	b := t.Glyphs.BoxBorder
	border := t.Muted
	reelStyle := t.Muted
	if playing {
		border = t.Accent
		reelStyle = t.AccentSoft
	}

	line0 := border.Render(b.TopLeft + strings.Repeat(b.Top, 32) + b.TopRight)
	line1 := border.Render(b.Left) + " " + t.BadgeAccent.Render("A") + " " + t.Title.Render(lblText) + " " + t.Muted.Render(pctText) + " " + border.Render(b.Right)
	line2 := border.Render(b.Left) + " " + border.Render(b.TopLeft+strings.Repeat(b.Top, 28)+b.TopRight) + " " + border.Render(b.Right)
	line3 := border.Render(b.Left) + " " + border.Render(b.Left) + "  " +
		reelStyle.Render("("+reelL+")") + t.Subtle.Render("==") +
		t.Accent.Render("["+spoolFill+"]") + t.Subtle.Render("==") +
		reelStyle.Render("("+reelR+")") + "  " + border.Render(b.Right) + " " + border.Render(b.Right)
	line4 := border.Render(b.Left) + " " + border.Render(b.BottomLeft+strings.Repeat(b.Bottom, 28)+b.BottomRight) + " " + border.Render(b.Right)
	baseTray := "   ▁▁  ╱──────────────╲  ▁▁   "
	if t.Glyphs.ASCII {
		baseTray = "   __  /--------------\\  __   "
	}
	line5 := border.Render(b.Left) + " " + t.Subtle.Render(baseTray) + " " + border.Render(b.Right)
	line6 := border.Render(b.BottomLeft + strings.Repeat(b.Bottom, 32) + b.BottomRight)

	return strings.Join([]string{line0, line1, line2, line3, line4, line5, line6}, "\n")
}

// TurntableDeck renders a spinning vinyl record platter with a progress-tracking tonearm.
func (t Theme) TurntableDeck(pct float64, frame int, playing bool) string {
	if pct < 0 {
		pct = 0
	}
	if pct > 1 {
		pct = 1
	}

	grooves := []string{"╱", "─", "╲", "│"}
	if t.Glyphs.ASCII {
		grooves = []string{"/", "-", "\\", "|"}
	}
	gIdx := 0
	if playing && !t.ReducedMotion {
		gIdx = frame % len(grooves)
	}
	gA := grooves[gIdx]
	gB := grooves[(gIdx+2)%len(grooves)]

	spindle := "◎"
	if t.Glyphs.ASCII {
		spindle = "o"
	} else if playing && !t.ReducedMotion && frame%4 < 2 {
		spindle = "◉"
	}

	// Tonearm shifts slightly inward as pct advances
	armTip := "╲"
	if t.Glyphs.ASCII {
		armTip = "\\"
	}
	if pct > 0.66 {
		armTip = "│"
		if t.Glyphs.ASCII {
			armTip = "|"
		}
	} else if pct > 0.33 {
		armTip = "╱"
		if t.Glyphs.ASCII {
			armTip = "/"
		}
	}

	platter := t.Muted
	label := t.Muted
	if playing {
		platter = t.Accent
		label = t.AccentSoft
	}

	if t.Glyphs.ASCII {
		return strings.Join([]string{
			platter.Render("   .---===---.     ") + t.Muted.Render("(o)"),
			platter.Render("  /  "+gA+" .-. "+gB+"  \\     ") + t.Warning.Render("| "),
			platter.Render(" |  | (") + label.Render(spindle) + platter.Render(") |  |   ") + t.Warning.Render(armTip+" "),
			platter.Render("  \\  "+gB+" '-' "+gA+"  /   ") + t.Warning.Render("'  "),
			platter.Render("   '---===---'       "),
		}, "\n")
	}

	return strings.Join([]string{
		platter.Render("   ╭──═══──╮     ") + t.Muted.Render("◉ "),
		platter.Render("  ╱ "+gA+" ╭───╮ "+gB+" ╲   ") + t.Warning.Render("│ "),
		platter.Render(" │  │ │ ") + label.Render(spindle) + platter.Render(" │  │  ") + t.Warning.Render(armTip+" "),
		platter.Render("  ╲ "+gB+" ╰───╯ "+gA+" ╱ ") + t.Warning.Render("╰─ "),
		platter.Render("   ╰──═══──╯       "),
	}, "\n")
}

func (t Theme) renderMirroredWaveform(heights []float64, rows int, playing bool) string {
	half := rows / 2
	if half < 1 {
		half = 1
	}
	totalRows := half * 2
	var out []string

	for r := 0; r < totalRows; r++ {
		var line strings.Builder
		distFromCenter := math.Abs(float64(r) - (float64(totalRows)-1)/2.0)
		normDist := distFromCenter / float64(half)

		colorIdx := int(normDist * 3.5)
		if colorIdx > 3 {
			colorIdx = 3
		}
		cellStyle := t.Subtle
		if playing {
			if t.NoColor {
				cellStyle = t.Accent
			} else {
				cellStyle = lipgloss.NewStyle().Foreground(t.SpecColors[colorIdx])
			}
		}

		for _, h := range heights {
			if !playing && (r == half-1 || r == half) {
				if r == half {
					ch := "▔"
					if t.Glyphs.ASCII {
						ch = "-"
					}
					line.WriteString(t.Subtle.Render(ch))
				} else {
					line.WriteString(" ")
				}
				continue
			}
			if h >= normDist {
				ch := "█"
				if t.Glyphs.ASCII {
					ch = "|"
				} else if r < half && h-normDist < 0.25 {
					ch = "▄"
				} else if r >= half && h-normDist < 0.25 {
					ch = "▀"
				}
				line.WriteString(cellStyle.Render(ch))
			} else {
				line.WriteString(" ")
			}
		}
		out = append(out, line.String())
	}
	return strings.Join(out, "\n")
}

// FormatTotalDuration formats seconds into "Xh Ym" or "Mm Ss".
func FormatTotalDuration(totalSec int) string {
	if totalSec <= 0 {
		return "0:00"
	}
	h := totalSec / 3600
	m := (totalSec % 3600) / 60
	s := totalSec % 60
	if h > 0 {
		return fmt.Sprintf("%dh %02dm", h, m)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}
