// Package common holds the shared rendering primitives of the TUI: the cell
// arithmetic every panel needs, the line helpers and the confirm and prompt
// modals. Nothing here performs I/O.
package common

import (
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"

	"github.com/MiguelFPP/tui-ssh/internal/tui/styles"
)

// ResetStyle closes the attributes a clipped panel row may leave open.
const ResetStyle = "\x1b[m"

// ColumnSeparator joins the fields of a header, a footer or a status line.
const ColumnSeparator = " · "

// Fit splits a rendered view into exactly height rows, each padded to width cells.
func Fit(view string, width, height int) []string {
	lines := strings.Split(view, "\n")
	out := make([]string, 0, max(height, 0))

	for i := 0; i < height; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}

		out = append(out, Pad(line, width))
	}

	return out
}

// Pad clips line to width cells and fills the rest with spaces.
func Pad(line string, width int) string {
	if width <= 0 {
		return ""
	}

	line = Clip(line, width)
	if gap := width - lipgloss.Width(line); gap > 0 {
		return line + strings.Repeat(" ", gap)
	}

	return line
}

// PadRight pads a plain, unstyled string to width cells with spaces.
func PadRight(text string, width int) string {
	if width <= 0 {
		return text
	}

	gap := width - CellWidth(text)
	if gap <= 0 {
		return text
	}

	return text + strings.Repeat(" ", gap)
}

// CellWidth is the number of terminal cells a rendered string occupies.
func CellWidth(s string) int {
	return lipgloss.Width(s)
}

// PanelHeader builds a header bar of exactly width cells on the sub-bar surface.
// Both blocks arrive already styled; the gap between them is filled with SubBar,
// so a SectionTitle on the left and a HeaderMeta on the right read as one band.
// The left block keeps its cells first and the right one is clipped when the two
// do not fit, so a panel with a long identity must budget the space it leaves.
func PanelHeader(left, right string, width int) string {
	if width <= 0 {
		return ""
	}

	left = Clip(left, width)
	if left != "" {
		left += ResetStyle // a clipped style must not bleed into the gap
	}
	leftWidth := CellWidth(left)

	right = Clip(right, max(width-leftWidth, 0))
	if right != "" {
		right += ResetStyle
	}
	rightWidth := CellWidth(right)

	gap := max(width-leftWidth-rightWidth, 0)

	return left + styles.SubBar.Render(strings.Repeat(" ", gap)) + right
}

// PanelFooter joins key/description pairs with the column separator, styling the
// key with HelpKey and the description with FooterMeta. Pairs that do not fit are
// skipped, and an empty width returns no row at all. An empty key renders the
// description alone, which is how a panel shows a notice beside its shortcuts.
func PanelFooter(pairs [][2]string, width int) string {
	return footerWith(pairs, width, styles.HelpKey, styles.FooterMeta)
}

// ModalFooter is PanelFooter on the modal surface: the keys keep the modal
// background so a hint never punches a hole in the overlay.
func ModalFooter(pairs [][2]string, width int) string {
	return footerWith(pairs, width, styles.ModalKey, styles.ModalHint)
}

// footerWith joins the pairs with the given key and description tokens.
func footerWith(pairs [][2]string, width int, keyStyle, descStyle lipgloss.Style) string {
	if width <= 0 {
		return ""
	}

	row := ""
	for _, pair := range pairs {
		key, desc := pair[0], pair[1]
		if key == "" && desc == "" {
			continue
		}

		segment := descStyle.Render(desc)
		switch {
		case key == "":
			// A notice keeps the description style only.
		case desc == "":
			segment = keyStyle.Render(key)
		default:
			segment = keyStyle.Render(key) + descStyle.Render(" "+desc)
		}

		next := segment
		if row != "" {
			next = row + descStyle.Render(ColumnSeparator) + segment
		}
		if CellWidth(next) > width {
			continue
		}

		row = next
	}

	return row
}

// SelectedRow paints a full row: the marker owns the first cell and the selection
// surface covers the rest. text must be plain, because nesting a style inside the
// selection would reset the background halfway through the row.
func SelectedRow(text string, width int) string {
	if width <= 0 {
		return ""
	}

	return styles.SelectionMarker.Render("▏") + styles.Selection.Render(Pad(" "+text, max(width-1, 0)))
}

// Clip cuts a styled string to width visible cells, keeping the ANSI intact. A
// wide rune that would straddle the limit is dropped instead of half-rendered.
func Clip(s string, width int) string {
	if width <= 0 {
		return ""
	}

	var b strings.Builder
	visible := 0
	inEscape := false

	for _, r := range s {
		if r == 0x1b {
			inEscape = true
			b.WriteRune(r)

			continue
		}
		if inEscape {
			b.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}

			continue
		}

		cells := runeCells(r)
		if cells > 0 && visible+cells > width {
			break
		}

		b.WriteRune(r)
		visible += cells
	}

	return b.String()
}

// runeCells is the number of terminal cells one rune occupies. Control characters
// take none; combining marks report zero through lipgloss.
func runeCells(r rune) int {
	if r < ' ' || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
		return 0
	}

	return lipgloss.Width(string(r))
}

// Tail returns an ANSI line from its n-th visible cell, keeping the escapes of
// that cell. A wide rune crossed by the boundary is skipped as a whole.
func Tail(s string, cells int) string {
	if cells <= 0 {
		return s
	}

	var pending strings.Builder
	visible := 0
	inEscape := false

	for i, r := range s {
		switch {
		case r == 0x1b:
			inEscape = true
			pending.WriteRune(r)
		case inEscape:
			pending.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
		default:
			width := runeCells(r)
			if width > 0 && visible >= cells {
				return pending.String() + s[i:]
			}
			if width > 0 && visible+width > cells {
				return pending.String() + s[i+utf8.RuneLen(r):]
			}

			visible += width
			if width > 0 {
				pending.Reset()
			} else {
				pending.WriteRune(r)
			}
		}
	}

	return ""
}

// Truncate shortens a plain string to width cells, appending an ellipsis.
func Truncate(text string, width int) string {
	if width <= 0 {
		return text
	}
	if CellWidth(text) <= width {
		return text
	}
	if width == 1 {
		return "…"
	}

	var b strings.Builder
	used := 0

	for _, r := range text {
		runeWidth := runeCells(r)
		if runeWidth > 0 && used+runeWidth > width-1 {
			break
		}

		b.WriteRune(r)
		used += runeWidth
	}

	return b.String() + "…"
}

// InnerCells returns the cells left by the frame of a box, never negative.
func InnerCells(size int) int {
	return max(size-2, 0)
}

// Clamp keeps value inside the inclusive range, tolerating a reversed range.
func Clamp(value, low, high int) int {
	if high < low {
		return low
	}
	if value < low {
		return low
	}
	if value > high {
		return high
	}

	return value
}

// PadLines fills lines up to height, so a panel body never changes size.
func PadLines(lines []string, height int) []string {
	for len(lines) < height {
		lines = append(lines, "")
	}

	return lines
}

// Window returns the visible slice of rows given an offset and a height.
func Window[T any](rows []T, offset, height int) []T {
	if height <= 0 || offset < 0 || offset >= len(rows) {
		return nil
	}

	end := min(offset+height, len(rows))

	return rows[offset:end]
}
