// Package styles holds the theme catalog and shared style tokens.
package styles

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Theme is one selectable palette. Unlike the editor TUI there is no syntax
// highlighter here, so the catalog carries only the interface colours.
type Theme struct {
	Name        string
	Description string

	// Surfaces of the layout: the canvas behind the panels, the chrome of the
	// title, the tab and the status bars, the selected row and the overlays.
	Canvas    string
	Header    string
	Selection string
	Divider   string
	Modal     string

	// Text of the body and the chrome.
	Foreground string
	Muted      string
	Accent     string

	// Semantic colours: git-like states, tags and directions.
	Purple string
	Green  string
	Red    string
	Yellow string
	Blue   string
}

// catalog is the ordered list of themes; the first one is the default.
var catalog = []Theme{
	{
		Name:        "tokyonight-night",
		Description: "Tokyo Night",
		Canvas:      "#0f111a",
		Header:      "#161926",
		Selection:   "#1e2538",
		Divider:     "#1f2335",
		Modal:       "#1a1e2e",
		Foreground:  "#d8dee9",
		Muted:       "#565f89",
		Accent:      "#7aa2f7",
		Purple:      "#bb9af7",
		Green:       "#9ece6a",
		Red:         "#f7768e",
		Yellow:      "#e0af68",
		Blue:        "#7dcfff",
	},
	{
		Name:        "catppuccin-mocha",
		Description: "Catppuccin Mocha",
		Canvas:      "#1e1e2e",
		Header:      "#181825",
		Selection:   "#313244",
		Divider:     "#45475a",
		Modal:       "#181825",
		Foreground:  "#cdd6f4",
		Muted:       "#a6adc8",
		Accent:      "#89b4fa",
		Purple:      "#cba6f7",
		Green:       "#a6e3a1",
		Red:         "#f38ba8",
		Yellow:      "#f9e2af",
		Blue:        "#89dceb",
	},
	{
		Name:        "dracula",
		Description: "Dracula",
		Canvas:      "#282a36",
		Header:      "#21222c",
		Selection:   "#44475a",
		Divider:     "#44475a",
		Modal:       "#21222c",
		Foreground:  "#f8f8f2",
		Muted:       "#6272a4",
		Accent:      "#bd93f9",
		Purple:      "#ff79c6",
		Green:       "#50fa7b",
		Red:         "#ff5555",
		Yellow:      "#f1fa8c",
		Blue:        "#8be9fd",
	},
	{
		Name:        "gruvbox-dark",
		Description: "Gruvbox Dark",
		Canvas:      "#1d2021",
		Header:      "#282828",
		Selection:   "#3c3836",
		Divider:     "#504945",
		Modal:       "#282828",
		Foreground:  "#ebdbb2",
		Muted:       "#928374",
		Accent:      "#83a598",
		Purple:      "#d3869b",
		Green:       "#b8bb26",
		Red:         "#fb4934",
		Yellow:      "#fabd2f",
		Blue:        "#8ec07c",
	},
}

// Themes returns a copy of the catalog in selection order.
func Themes() []Theme {
	out := make([]Theme, len(catalog))
	copy(out, catalog)

	return out
}

// DefaultTheme returns Tokyo Night, the palette the TUI ships with.
func DefaultTheme() Theme {
	return catalog[0]
}

// ThemeByName resolves a theme by its exact name, ignoring surrounding space.
func ThemeByName(name string) (Theme, bool) {
	want := strings.TrimSpace(name)
	for _, theme := range catalog {
		if theme.Name == want {
			return theme, true
		}
	}

	return Theme{}, false
}

// ThemeNames lists the catalog names in order.
func ThemeNames() []string {
	names := make([]string, 0, len(catalog))
	for _, theme := range catalog {
		names = append(names, theme.Name)
	}

	return names
}

// current is the palette the tokens were last built from.
var current Theme

// PlainCells keeps tabs untouched, so the rendered rows match the parsed text.
func PlainCells(style lipgloss.Style) lipgloss.Style {
	return style.TabWidth(lipgloss.NoTabConversion)
}

// Border frames an overlay that does not own the keyboard.
var Border = lipgloss.NewStyle()

// BorderFocused frames the overlay that owns the keyboard: the accent colour plus
// the statusbar cue.
var BorderFocused = lipgloss.NewStyle()

// Help is the neutral keymap overlay: frame, modal background and inner padding.
var Help = lipgloss.NewStyle()

// ModalBox is the frame of an overlay: rounded, on the modal background, with the
// inner padding the boxes share. Focused swaps the neutral border for the accent.
func ModalBox(focused bool) lipgloss.Style {
	box := Border
	if focused {
		box = BorderFocused
	}

	return box.Background(lipgloss.Color(current.Modal)).Padding(1, 2)
}

// Chrome tokens paint the three fixed rows of the layout: the title bar, the tab
// bar and the status bar. Their backgrounds are part of the token, so a bar keeps
// its colour across the reset of every inner segment.
var (
	TitleBar     = lipgloss.NewStyle()
	TitleText    = lipgloss.NewStyle()
	VersionText  = lipgloss.NewStyle()
	TabBar       = lipgloss.NewStyle()
	Tab          = lipgloss.NewStyle()
	TabActive    = lipgloss.NewStyle()
	TabSeparator = lipgloss.NewStyle()
	TabControl   = lipgloss.NewStyle()

	SubBar       = lipgloss.NewStyle()
	SectionTitle = lipgloss.NewStyle()
	SubTab       = lipgloss.NewStyle()
	SubTabActive = lipgloss.NewStyle()
	HeaderMeta   = lipgloss.NewStyle()

	HintKey    = lipgloss.NewStyle()
	HintText   = lipgloss.NewStyle()
	FooterMeta = lipgloss.NewStyle()

	Divider      = lipgloss.NewStyle()
	DividerFocus = lipgloss.NewStyle()

	StatusBar    = lipgloss.NewStyle()
	StatusModule = lipgloss.NewStyle()
	StatusText   = lipgloss.NewStyle()
)

// Selection tokens paint a full row: the background spans the whole width and the
// marker sits in the first cell.
var (
	Selection       = lipgloss.NewStyle()
	SelectionDir    = lipgloss.NewStyle()
	SelectionMarker = lipgloss.NewStyle()
)

// Overlay tokens: the modal surface, its title and hints, and the toast.
var (
	Modal      = lipgloss.NewStyle()
	ModalTitle = lipgloss.NewStyle()
	ModalHint  = lipgloss.NewStyle()
	ModalKey   = lipgloss.NewStyle()
	ModalFail  = lipgloss.NewStyle()
	Toast      = lipgloss.NewStyle()
	ToastText  = lipgloss.NewStyle()
	ToastIcon  = lipgloss.NewStyle()
)

// Tokens of text that never carries tabs: the list and the state lines.
var (
	Title       = lipgloss.NewStyle()
	Status      = lipgloss.NewStyle()
	HelpTitle   = lipgloss.NewStyle()
	HelpKey     = lipgloss.NewStyle()
	Placeholder = lipgloss.NewStyle()
	Spinner     = lipgloss.NewStyle()

	Dir    = lipgloss.NewStyle()
	Cursor = lipgloss.NewStyle()
	Meta   = lipgloss.NewStyle()
	Fail   = lipgloss.NewStyle()
)

// The Plain tokens keep the tabs of the rows they render: hosts, tunnels and logs.
var (
	TitlePlain     = lipgloss.NewStyle()
	TabPlain       = lipgloss.NewStyle()
	TabActivePlain = lipgloss.NewStyle()
	CursorPlain    = lipgloss.NewStyle()
	MetaPlain      = lipgloss.NewStyle()
	Header         = lipgloss.NewStyle()
	Gutter         = lipgloss.NewStyle()
	FailPlain      = lipgloss.NewStyle()
	WarnPlain      = lipgloss.NewStyle()
	Warn           = lipgloss.NewStyle()
	ActivePlain    = lipgloss.NewStyle()
	TagPlain       = lipgloss.NewStyle()
	ValuePlain     = lipgloss.NewStyle()
)

// Apply rebuilds every token from theme and makes it the active palette.
func Apply(theme Theme) {
	current = theme

	header := lipgloss.Color(theme.Header)
	selection := lipgloss.Color(theme.Selection)
	divider := lipgloss.Color(theme.Divider)
	modal := lipgloss.Color(theme.Modal)
	foreground := lipgloss.Color(theme.Foreground)
	muted := lipgloss.Color(theme.Muted)
	accent := lipgloss.Color(theme.Accent)
	purple := lipgloss.Color(theme.Purple)
	green := lipgloss.Color(theme.Green)
	red := lipgloss.Color(theme.Red)
	yellow := lipgloss.Color(theme.Yellow)
	blue := lipgloss.Color(theme.Blue)

	Border = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(divider)
	BorderFocused = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accent)
	Help = ModalBox(false)

	TitleBar = lipgloss.NewStyle().Background(header).Foreground(foreground)
	TitleText = lipgloss.NewStyle().Bold(true).Background(header).Foreground(foreground)
	VersionText = lipgloss.NewStyle().Background(header).Foreground(muted)
	TabBar = lipgloss.NewStyle().Background(header).Foreground(muted)
	Tab = lipgloss.NewStyle().Background(header).Foreground(muted)
	TabActive = lipgloss.NewStyle().Bold(true).Background(selection).Foreground(accent)
	TabSeparator = lipgloss.NewStyle().Background(header).Foreground(divider)
	TabControl = lipgloss.NewStyle().Background(header).Foreground(muted)

	SubBar = lipgloss.NewStyle().Background(header).Foreground(muted)
	SectionTitle = lipgloss.NewStyle().Bold(true).Background(header).Foreground(accent)
	SubTab = lipgloss.NewStyle().Foreground(muted)
	SubTabActive = lipgloss.NewStyle().Bold(true).Background(selection).Foreground(foreground)
	HeaderMeta = lipgloss.NewStyle().Background(header).Foreground(muted)

	HintKey = lipgloss.NewStyle().Bold(true).Background(header).Foreground(accent)
	HintText = lipgloss.NewStyle().Background(header).Foreground(muted)
	FooterMeta = lipgloss.NewStyle().Foreground(muted)

	Divider = lipgloss.NewStyle().Foreground(divider)
	DividerFocus = lipgloss.NewStyle().Foreground(accent)

	StatusBar = lipgloss.NewStyle().Background(header).Foreground(muted)
	StatusModule = lipgloss.NewStyle().Bold(true).Background(header).Foreground(accent)
	StatusText = lipgloss.NewStyle().Background(header).Foreground(muted)

	Selection = lipgloss.NewStyle().Background(selection).Foreground(foreground)
	SelectionDir = lipgloss.NewStyle().Background(selection).Foreground(blue)
	SelectionMarker = lipgloss.NewStyle().Background(selection).Foreground(accent)

	Modal = lipgloss.NewStyle().Background(modal)
	ModalTitle = lipgloss.NewStyle().Bold(true).Background(modal).Foreground(accent)
	ModalHint = lipgloss.NewStyle().Background(modal).Foreground(muted)
	ModalKey = lipgloss.NewStyle().Bold(true).Background(modal).Foreground(green)
	ModalFail = lipgloss.NewStyle().Background(modal).Foreground(red)
	Toast = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(green).Background(modal).Padding(0, 1)
	ToastText = lipgloss.NewStyle().Background(modal).Foreground(foreground)
	ToastIcon = lipgloss.NewStyle().Background(modal).Foreground(green)

	Title = lipgloss.NewStyle().Bold(true).Foreground(accent)
	Status = lipgloss.NewStyle().Foreground(muted)
	HelpTitle = lipgloss.NewStyle().Bold(true).Foreground(accent)
	HelpKey = lipgloss.NewStyle().Foreground(green)
	Placeholder = lipgloss.NewStyle().Faint(true)
	Spinner = lipgloss.NewStyle().Background(header).Foreground(accent)

	Dir = lipgloss.NewStyle().Foreground(blue)
	Cursor = lipgloss.NewStyle().Bold(true).Background(selection).Foreground(foreground)
	Meta = lipgloss.NewStyle().Foreground(muted)
	Fail = lipgloss.NewStyle().Foreground(red)

	TitlePlain = PlainCells(lipgloss.NewStyle().Bold(true).Foreground(accent))
	TabPlain = PlainCells(lipgloss.NewStyle().Faint(true))
	TabActivePlain = PlainCells(lipgloss.NewStyle().Bold(true).Foreground(accent))
	CursorPlain = PlainCells(lipgloss.NewStyle().Background(selection).Foreground(foreground))
	MetaPlain = PlainCells(lipgloss.NewStyle().Faint(true))
	Header = PlainCells(lipgloss.NewStyle().Faint(true))
	Gutter = PlainCells(lipgloss.NewStyle().Faint(true))
	FailPlain = PlainCells(lipgloss.NewStyle().Foreground(red))
	WarnPlain = PlainCells(lipgloss.NewStyle().Foreground(yellow))
	Warn = PlainCells(lipgloss.NewStyle().Foreground(yellow))
	ActivePlain = PlainCells(lipgloss.NewStyle().Foreground(green))
	TagPlain = PlainCells(lipgloss.NewStyle().Foreground(purple))
	ValuePlain = PlainCells(lipgloss.NewStyle().Foreground(muted))
}

// CurrentTheme returns the palette the tokens were last built from.
func CurrentTheme() Theme {
	return current
}

// init paints the tokens with the default palette, so the package renders on load.
func init() {
	Apply(DefaultTheme())
}
