package styles

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

// TestThemesDefineEveryColour guards the catalog: a missing colour would render a
// token with the default of the terminal.
func TestThemesDefineEveryColour(t *testing.T) {
	for _, theme := range Themes() {
		colours := map[string]string{
			"canvas":     theme.Canvas,
			"header":     theme.Header,
			"selection":  theme.Selection,
			"divider":    theme.Divider,
			"modal":      theme.Modal,
			"foreground": theme.Foreground,
			"muted":      theme.Muted,
			"accent":     theme.Accent,
			"purple":     theme.Purple,
			"green":      theme.Green,
			"red":        theme.Red,
			"yellow":     theme.Yellow,
			"blue":       theme.Blue,
		}

		for name, value := range colours {
			if strings.TrimSpace(value) == "" {
				t.Errorf("theme %q leaves %s empty", theme.Name, name)
			}
		}
	}
}

// TestCursorPlainSelectsWithoutReverse keeps the selection contract of the redesign:
// a full row background, never reverse video.
func TestCursorPlainSelectsWithoutReverse(t *testing.T) {
	Apply(DefaultTheme())
	t.Cleanup(func() { Apply(DefaultTheme()) })

	if CursorPlain.GetReverse() {
		t.Fatal("CursorPlain still reverses the video")
	}

	background := CursorPlain.GetBackground()
	if background == nil {
		t.Fatal("CursorPlain has no selection background")
	}

	gotR, gotG, gotB, gotA := background.RGBA()
	wantR, wantG, wantB, wantA := lipgloss.Color(DefaultTheme().Selection).RGBA()
	if gotR != wantR || gotG != wantG || gotB != wantB || gotA != wantA {
		t.Errorf("CursorPlain background = %v, want the theme selection", background)
	}
}

// TestModalTokensKeepTheModalSurface guards the overlay background: every token
// used inside a modal must carry the Modal colour, or its reset punches a hole in
// the box and the terminal default shows through.
func TestModalTokensKeepTheModalSurface(t *testing.T) {
	Apply(DefaultTheme())
	t.Cleanup(func() { Apply(DefaultTheme()) })

	wantR, wantG, wantB, wantA := lipgloss.Color(DefaultTheme().Modal).RGBA()
	tokens := map[string]lipgloss.Style{
		"ModalTitle": ModalTitle,
		"ModalHint":  ModalHint,
		"ModalKey":   ModalKey,
		"ModalFail":  ModalFail,
		"ToastText":  ToastText,
		"ToastIcon":  ToastIcon,
	}

	for name, token := range tokens {
		background := token.GetBackground()
		if background == nil {
			t.Errorf("%s has no background", name)

			continue
		}

		gotR, gotG, gotB, gotA := background.RGBA()
		if gotR != wantR || gotG != wantG || gotB != wantB || gotA != wantA {
			t.Errorf("%s background = %v, want the theme modal", name, background)
		}
	}
}
