package app

import (
	"fmt"
	"image"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/tui-ssh/internal/domain"
	"github.com/MiguelFPP/tui-ssh/internal/tui/common"
	"github.com/MiguelFPP/tui-ssh/internal/tui/keymap"
	"github.com/MiguelFPP/tui-ssh/internal/tui/styles"
)

const (
	// toastPrefix marks the toast shown over the layout, distinct from the panel
	// error lines. The display drops it; the field keeps it for the tests.
	toastPrefix = "aviso: "

	// splitDivider is the single cell that separates the list from the detail.
	splitDivider = "│"

	// overlayBoxChrome is the cells the shared overlay box spends: a frame plus the
	// padding on both sides. Long lines are clipped to what is left of the canvas.
	overlayBoxChrome = 6

	// toastChrome is the cells the toast spends besides its text: the frame, the
	// padding and the icon.
	toastChrome = 6

	// statusGap is the minimum space between the summary and the hints of the bar.
	statusGap = 2
)

// tabControl is one right-aligned control of the tab row: the list button of the
// Hosts tab and the help hints. The rectangle is the hitbox the render follows.
type tabControl struct {
	label      string
	listButton bool
	rect       image.Rectangle
}

// resize recomputes the canvas and the panel rectangles; the root owns hit-testing.
// The body has no frame, so every rectangle is the real area of its panel.
func (m *Model) resize() {
	width, height := m.canvas()
	body := bodyHeight(height)
	listW, detailW := m.panelWidths(width)

	// The hidden list keeps the geometry of its visible form: its cursor must not be clamped.
	listArea := image.Rect(0, headerRows, splitWidth(width, m.listWidth), headerRows+body)
	listRect := image.Rectangle{}
	if listW > 0 {
		listArea = image.Rect(0, headerRows, listW, headerRows+body)
		listRect = listArea
	}

	detailX := listW
	if listW > 0 {
		detailX = listW + 1 // the divider owns the cell between the two panels
	}
	detailArea := image.Rect(detailX, headerRows, detailX+detailW, headerRows+body)
	panelArea := image.Rect(0, headerRows, width, headerRows+body)

	m.list.SetBounds(listArea.Min.X, listArea.Min.Y, listArea.Dx(), listArea.Dy())
	m.detail.SetBounds(detailArea.Dx(), detailArea.Dy())
	m.tunnels.SetBounds(panelArea.Min.X, panelArea.Min.Y, panelArea.Dx(), panelArea.Dy())
	m.config.SetBounds(panelArea.Dx(), panelArea.Dy())

	m.listRect, m.detailRect = listRect, detailArea
	m.panelRect = panelArea
	m.splitterRect = m.splitterBounds(listW, body)
	m.markTabs(width)
}

// panelWidths returns the list and detail widths of the Hosts body: the list keeps
// its budget, the divider spends one cell and the detail takes the rest.
func (m Model) panelWidths(width int) (int, int) {
	listW := m.listWidthNow(width)
	if listW == 0 {
		return 0, max(width, 0)
	}

	return listW, max(width-listW-1, 0)
}

// splitterBounds is the cell of the vertical divider between the list and the
// detail, or an empty rectangle while they are not split.
func (m Model) splitterBounds(listW, body int) image.Rectangle {
	if !m.canSplit() {
		return image.Rectangle{}
	}

	return image.Rect(listW, headerRows, listW+1, headerRows+body)
}

// collapseLabel is the list button: it points left while the list is shown and
// right while hidden.
func (m Model) collapseLabel() string {
	if m.listCollapsed {
		return "[>]"
	}

	return "[<]"
}

// markTabs stores the rectangle of every top tab and of the right-aligned controls,
// all on the row between the title and the body.
func (m *Model) markTabs(width int) {
	m.tabRects = [tabCount]image.Rectangle{}
	m.controls = m.controls[:0]
	m.collapseRect = image.Rectangle{}

	row := headerRows - 1
	column := 0
	for tab := Tab(0); tab < tabCount; tab++ {
		size := tabPad*2 + lipgloss.Width(tabLabel(tab))
		if column+size > width {
			break // the labels a narrow row cannot show are not clickable
		}

		m.tabRects[tab] = image.Rect(column, row, column+size, row+1)
		column += size + tabGap
	}

	labelsEnd := column
	if labelsEnd > 0 {
		labelsEnd -= tabGap // the last label spends no gap after it
	}

	m.markControls(width, row, labelsEnd)
}

// markControls stores the right-aligned controls of the tab row: the list button
// and the two hints, dropped while they do not fit beside the labels.
func (m *Model) markControls(width, row, labelsEnd int) {
	controls := make([]tabControl, 0, 3)
	if m.showListButton(width) {
		controls = append(controls, tabControl{label: m.collapseLabel(), listButton: true})
	}
	for _, action := range [...]keymap.Action{keymap.ActionHelp, keymap.ActionSettings} {
		if label := m.keys.Label(action); label != "" {
			controls = append(controls, tabControl{label: label})
		}
	}

	total := controlsWidth(controls)
	for len(controls) > 1 && width-total <= labelsEnd {
		controls = controls[:len(controls)-1]
		total = controlsWidth(controls)
	}
	if len(controls) == 0 || width-total <= labelsEnd {
		return
	}

	x := width - total
	for _, control := range controls {
		control.rect = image.Rect(x, row, x+lipgloss.Width(control.label), row+1)
		m.controls = append(m.controls, control)
		x = control.rect.Max.X + 1

		if control.listButton {
			m.collapseRect = control.rect
		}
	}
}

// controlsWidth is the cells the controls spend, including the gaps between them.
func controlsWidth(controls []tabControl) int {
	total := 0
	for index, control := range controls {
		if index > 0 {
			total++ // the gap between two controls
		}
		total += lipgloss.Width(control.label)
	}

	return total
}

func (m Model) canvas() (int, int) {
	return max(m.width, minWidth), max(m.height, minHeight)
}

func bodyHeight(height int) int {
	return max(height-headerRows-footerRows, 0)
}

// splitWidth reserves the left column for the list: the explicit width when given,
// a percentage otherwise, always capped so the detail keeps a minimum.
func splitWidth(total, explicit int) int {
	reserve := explicit
	if reserve == 0 {
		reserve = total * listPercent / 100
	}

	list := common.Clamp(reserve, minList, max(total-minDetailBox, minList))

	return common.Clamp(list, 0, total)
}

// render composes the title bar, the tab bar, the active tab and the status bar.
func (m Model) render() string {
	width, height := m.canvas()

	lines := make([]string, 0, height)
	lines = append(lines, m.titleRow(width))
	lines = append(lines, m.tabsRow(width))
	lines = append(lines, m.body(width, height)...)
	lines = append(lines, m.statusRow(width))

	content := strings.Join(lines, "\n")

	overlayWidth := max(width-overlayBoxChrome, 1)
	switch {
	case m.tagPrompt.Visible():
		return framedOverlay(content, m.tagPrompt.View(overlayWidth), width, height, true)
	case m.forwardPrompt.Visible():
		return framedOverlay(content, m.forwardPrompt.View(overlayWidth), width, height, true)
	case m.confirm.Visible():
		boxLines := append(m.confirm.View(overlayWidth), "", m.confirmHint())

		return framedOverlay(content, boxLines, width, height, true)
	case m.help:
		return framedOverlay(content, m.helpLines(overlayWidth), width, height, false)
	case m.settings:
		return framedOverlay(content, m.settingsLines(overlayWidth), width, height, false)
	}

	return m.toastOverlay(content, width, height)
}

// titleRow renders the identity and the loaded config centered, with the build
// label at the right when one was given.
func (m Model) titleRow(width int) string {
	title := styles.TitleText.Render("tui-ssh") +
		styles.TitleBar.Render(" — ") +
		styles.TitleText.Render(m.configLabel())

	start := max((width-lipgloss.Width(title))/2, 0)
	row := fillTo("", start, styles.TitleBar) + title

	if version := common.Clip(strings.TrimSpace(m.version), max(width-2, 0)); version != "" {
		label := styles.VersionText.Render(version)
		if at := width - lipgloss.Width(label) - 1; at > lipgloss.Width(row) {
			row = fillTo(row, at, styles.TitleBar) + label
		}
	}

	return fillTo(row, width, styles.TitleBar)
}

// tabsRow renders the numbered labels plus the list button and the hints on the
// right, all of them at the columns their hitboxes stored.
func (m Model) tabsRow(width int) string {
	row := ""
	for tab := Tab(0); tab < tabCount; tab++ {
		rect := m.tabRects[tab]
		if rect.Dx() == 0 {
			break
		}

		style := styles.Tab
		if tab == m.tab {
			style = styles.TabActive
		}

		row = fillTo(row, rect.Min.X, styles.TabBar) +
			style.Render(strings.Repeat(" ", tabPad)+tabLabel(tab)+strings.Repeat(" ", tabPad))
	}

	for _, control := range m.controls {
		style := styles.TabControl
		if control.listButton {
			style = styles.HintKey
		}

		row = fillTo(row, control.rect.Min.X, styles.TabBar) + style.Render(control.label)
	}

	return fillTo(row, width, styles.TabBar)
}

// body renders the panels of the active tab, always exactly bodyHeight rows high.
// The base panels draw no frame: the split spends a single divider cell.
func (m Model) body(width, height int) []string {
	rows := bodyHeight(height)

	switch m.tab {
	case TunnelsTab:
		return fitPanel(m.tunnels.View(), width, rows)
	case ConfigTab:
		return fitPanel(m.config.View(), width, rows)
	}

	listW, detailW := m.panelWidths(width)
	detailLines := fitPanel(m.detail.View(), detailW, rows)
	if listW == 0 {
		return detailLines // a collapsed list leaves the whole width to the detail
	}

	listLines := fitPanel(m.list.View(), listW, rows)
	divider := m.dividerStyle().Render(splitDivider)

	for index := range detailLines {
		detailLines[index] = listLines[index] + divider + detailLines[index]
	}

	return detailLines
}

// fitPanel renders a panel view as exactly width x height cells, closing the
// attribute a clipped row may leave open.
func fitPanel(view string, width, height int) []string {
	lines := common.Fit(view, width, height)
	for index, line := range lines {
		lines[index] = line + common.ResetStyle
	}

	return lines
}

// dividerStyle paints the split divider: the accent marks the seam of the panels
// that own the keyboard, including while it is being dragged.
func (m Model) dividerStyle() lipgloss.Style {
	if m.dragging || m.focus == FocusList || m.focus == FocusDetail {
		return styles.DividerFocus
	}

	return styles.Divider
}

// statusRow renders the bottom bar: the module and its summary on the left, the
// key hints on the right and the chrome fill between them.
func (m Model) statusRow(width int) string {
	left := styles.StatusModule.Render("tui-ssh")
	if m.loading() {
		left += styles.StatusBar.Render(" ") + m.spinner.View()
	}
	left += styles.StatusBar.Render(common.ColumnSeparator) + styles.StatusText.Render(m.statusSummary())

	if hintRow := m.statusHints(max(width-lipgloss.Width(left)-statusGap, 0)); hintRow != "" {
		left = fillTo(left, width-lipgloss.Width(hintRow), styles.StatusBar) + hintRow
	}

	return fillTo(left, width, styles.StatusBar)
}

// statusSummary is the left block of the status bar: the config, the tab, the
// focus and the counters the panels already know.
func (m Model) statusSummary() string {
	parts := []string{
		"config: " + m.configLabel(),
		"tab: " + m.tab.String(),
		"foco: " + m.focusLabel(),
	}

	if total := m.list.Total(); total > 0 {
		parts = append(parts, plural(total, "host", "hosts"))
	}
	if running := m.runningCount(); running > 0 {
		parts = append(parts, plural(running, "túnel", "túneles"))
	}

	return strings.Join(parts, common.ColumnSeparator)
}

// statusHints renders the key pairs of the status bar from the right, skipping the
// ones the available width cannot show.
func (m Model) statusHints(avail int) string {
	pairs := [][2]string{
		{m.keys.Label(keymap.ActionFocusNext), "foco"},
		{m.keys.Label(keymap.ActionHelp), "ayuda"},
		{m.keys.Label(keymap.ActionSettings), "ajustes"},
		{m.keys.Label(keymap.ActionQuit), "salir"},
	}
	separator := styles.StatusBar.Render(common.ColumnSeparator)

	row := ""
	for index := len(pairs) - 1; index >= 0; index-- {
		key := pairs[index][0]
		if key == "" {
			continue
		}

		pair := styles.HintKey.Render(key) + styles.StatusText.Render(" "+pairs[index][1])
		next := pair
		if row != "" {
			next = pair + separator + row
		}
		if lipgloss.Width(next) > avail {
			continue
		}
		row = next
	}

	return row
}

// toastOverlay draws the toast at the bottom right, over the layout. The field
// keeps the notify prefix; the display drops it.
func (m Model) toastOverlay(base string, width, height int) string {
	// The toast may quote an external error, so its control characters go first.
	text := strings.TrimSpace(strings.TrimPrefix(m.toast, toastPrefix))
	text = strings.TrimSpace(domain.StripControlChars(text))
	if text == "" {
		return base
	}

	text = common.Clip(text, max(width-toastChrome-2, 1))
	box := styles.Toast.Render(styles.ToastIcon.Render("✓ ") + styles.ToastText.Render(text))
	if lipgloss.Height(box) > height {
		return base
	}

	x := max(width-lipgloss.Width(box)-1, 0)
	y := max(height-lipgloss.Height(box)-2, 0)

	return placeBox(base, box, x, y, width, height)
}

// framedOverlay frames and centers the lines of an overlay over the layout.
func framedOverlay(base string, lines []string, width, height int, focused bool) string {
	box := styles.ModalBox(focused).Render(strings.Join(lines, "\n"))

	return overlayBox(base, box, width, height)
}

// helpLines renders the full keymap shown by the help overlay.
func (m Model) helpLines(width int) []string {
	lines := make([]string, 0, 24)
	lines = append(lines, styles.ModalTitle.Render("tui-ssh · atajos"), "")

	for _, binding := range m.keys.Bindings(keymap.ScopeRoot) {
		lines = append(lines, m.helpLine(binding))
	}

	lines = append(lines, "", styles.ModalTitle.Render("hosts"))
	for _, binding := range m.keys.Bindings(keymap.ScopeHosts) {
		lines = append(lines, m.helpLine(binding))
	}

	lines = append(lines, "", styles.ModalTitle.Render("túneles"))
	for _, binding := range m.keys.Bindings(keymap.ScopeTunnels) {
		lines = append(lines, m.helpLine(binding))
	}

	lines = append(lines, "", styles.ModalTitle.Render("config"))
	for _, binding := range m.keys.Bindings(keymap.ScopeConfigView) {
		lines = append(lines, m.helpLine(binding))
	}

	lines = append(lines, "", styles.ModalKey.Render("esc")+
		styles.ModalHint.Render("  cerrar la ayuda o reenviarla al panel"))

	limit := max(width, 1)
	for index, line := range lines {
		lines[index] = common.Clip(line, limit)
	}

	return lines
}

// helpLine renders one binding: its keys and its description.
func (m Model) helpLine(binding keymap.Binding) string {
	return styles.ModalKey.Render(common.PadRight(m.keys.Label(binding.Action), 12)) + " " +
		styles.ModalHint.Render(binding.Desc)
}

// settingsLines renders the settings summary: the file, the theme, the ssh config
// and the key overrides.
func (m Model) settingsLines(width int) []string {
	actions := m.overrideActions()

	lines := make([]string, 0, len(actions)+10)
	lines = append(lines, styles.ModalTitle.Render("configuración"))
	lines = append(lines, styles.ModalHint.Render("archivo: "+m.settingsFileLabel()))
	lines = append(lines, styles.ModalHint.Render("tema: "+styles.CurrentTheme().Name))
	lines = append(lines, styles.ModalHint.Render("ssh: "+m.cfg.SSHConfig))
	lines = append(lines, styles.ModalHint.Render("binario ssh: "+m.cfg.SSHBinary))
	lines = append(lines, styles.ModalHint.Render("runtime: "+m.runtimeLabel()))
	lines = append(lines, styles.ModalHint.Render("detalle: "+m.detailLayoutName()))
	lines = append(lines, styles.ModalHint.Render(fmt.Sprintf("overrides: %d", len(actions))))

	if len(actions) == 0 {
		lines = append(lines, styles.ModalHint.Render("sin overrides"))
	} else {
		for _, action := range actions {
			lines = append(lines, styles.ModalHint.Render("  "+action+": "+strings.Join(m.cfg.Keys[action], " / ")))
		}
	}

	lines = append(lines, "", styles.ModalHint.Render("edita el archivo y reinicia para aplicar"), "")
	lines = append(lines, styles.ModalKey.Render(m.keys.Label(keymap.ActionSettings))+
		styles.ModalHint.Render(" / esc: cerrar"))

	limit := max(width, 1)
	for index, line := range lines {
		lines[index] = common.Clip(line, limit)
	}

	return lines
}

// settingsFileLabel names the loaded file, or reports the built-in defaults.
func (m Model) settingsFileLabel() string {
	if strings.TrimSpace(m.cfg.ConfigPath) == "" {
		return "sin archivo (defaults)"
	}

	return m.cfg.ConfigPath
}

// overrideActions returns the actions with at least one override key, sorted.
func (m Model) overrideActions() []string {
	actions := make([]string, 0, len(m.cfg.Keys))
	for action, keys := range m.cfg.Keys {
		if len(keys) > 0 {
			actions = append(actions, action)
		}
	}

	sort.Strings(actions)

	return actions
}

// confirmHint is the esc line every confirmation documents.
func (m Model) confirmHint() string {
	return styles.ModalHint.Render("esc también cancela")
}

// fillTo pads row with the chrome background up to column cells, clipping it when
// it is already longer.
func fillTo(row string, column int, fill lipgloss.Style) string {
	row = common.Clip(row, column)
	if gap := column - lipgloss.Width(row); gap > 0 {
		return row + fill.Render(strings.Repeat(" ", gap))
	}

	return row
}

// overlayBox centers an already rendered box over base without resizing base. A box
// wider than the canvas is clipped instead of overflowing it.
func overlayBox(base, box string, width, height int) string {
	boxLines := strings.Split(box, "\n")
	boxWidth := 0
	for _, line := range boxLines {
		boxWidth = max(boxWidth, lipgloss.Width(line))
	}

	boxWidth = min(boxWidth, width)
	if boxWidth <= 0 {
		return base
	}

	boxLines = clipBox(boxLines, boxWidth)
	left := max((width-boxWidth)/2, 0)
	top := max((height-len(boxLines))/2, 0)

	return placeBox(base, strings.Join(boxLines, "\n"), left, top, width, height)
}

// clipBox cuts every line of a rendered box to width cells.
func clipBox(lines []string, width int) []string {
	out := make([]string, len(lines))
	for index, line := range lines {
		out[index] = common.Clip(line, width)
	}

	return out
}

// placeBox draws a rendered box at (x, y) over base, row by row, clipping it to the
// canvas and never changing the size of base.
func placeBox(base, box string, x, y, width, height int) string {
	lines := strings.Split(base, "\n")
	boxLines := strings.Split(box, "\n")

	for index, line := range boxLines {
		row := y + index
		if row < 0 || row >= len(lines) || row >= height {
			continue
		}

		lines[row] = spliceRow(lines[row], x, line, lipgloss.Width(line), width)
	}

	return strings.Join(lines, "\n")
}

// spliceRow replaces width cells of base, starting at x, with piece.
func spliceRow(base string, x int, piece string, cells, width int) string {
	left := common.Pad(base, x)
	right := common.Tail(base, x+cells)

	return common.Pad(left+piece+right, width)
}

// configLabel is the ssh config the TUI reads, shortened for the chrome.
func (m Model) configLabel() string {
	if strings.TrimSpace(m.cfg.SSHConfig) == "" {
		return "-"
	}

	return shortPath(m.cfg.SSHConfig)
}

// runtimeLabel names the directory of the tunnel state.
func (m Model) runtimeLabel() string {
	if strings.TrimSpace(m.cfg.RuntimeDir) == "" {
		return "(temporal)"
	}

	return m.cfg.RuntimeDir
}

// detailLayoutName reports the effective layout of the Hosts tab.
func (m Model) detailLayoutName() string {
	if m.detailSingle {
		return "single"
	}

	return "split"
}

// focusLabel names the panel that owns the keyboard.
func (m Model) focusLabel() string {
	switch m.focus {
	case FocusDetail:
		return "detalle"
	case FocusTunnels:
		return "túneles"
	case FocusConfig:
		return "config"
	default:
		return "lista"
	}
}

// showListButton reports whether the tab row can offer the list toggle: the Hosts
// tab in split mode, where collapsing the list changes the body.
func (m Model) showListButton(width int) bool {
	return m.tab == HostsTab && !m.detailSingle && width >= splitThreshold
}

// canSplit reports whether the Hosts tab shows a draggable splitter: a list beside
// the detail.
func (m Model) canSplit() bool {
	width, _ := m.canvas()
	if m.detailSingle || width < splitThreshold {
		return false
	}
	listW := m.listWidthNow(width)

	return m.tab == HostsTab && listW > 0 && width > listW
}

// listWidthNow returns the width of the list, or zero while it is collapsed.
func (m Model) listWidthNow(width int) int {
	if m.listCollapsed {
		return 0
	}
	if m.detailSingle || width < splitThreshold {
		return 0
	}

	return splitWidth(width, m.listWidth)
}

// shortPath keeps the last two components of a path.
func shortPath(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) <= 2 {
		return path
	}

	return ".../" + strings.Join(parts[len(parts)-2:], "/")
}
