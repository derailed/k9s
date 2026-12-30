// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/derailed/k9s/internal/config"
	"github.com/derailed/k9s/internal/dao"
	"github.com/derailed/k9s/internal/ui"
	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type drainTestViewer struct {
	ResourceViewer
	app *App
}

func (v *drainTestViewer) App() *App { return v.app }

func TestShowDrainButtonFocusColors(t *testing.T) {
	original := tview.Styles
	t.Cleanup(func() { tview.Styles = original })

	styles := config.NewStyles()
	styles.K9s.Body.FgColor = "#112233"
	styles.K9s.Body.BgColor = "#223344"
	styles.K9s.Dialog.ButtonFocusFgColor = "#ddeeff"
	styles.K9s.Dialog.ButtonFocusBgColor = "#aa5500"
	styles.Update()

	app := &App{
		App: &ui.App{
			Application:  tview.NewApplication(),
			Configurator: ui.Configurator{Styles: styles},
		},
		Content: NewPageStack(),
	}
	t.Cleanup(func() { app.SetFocus(nil) })
	view := &drainTestViewer{app: app}
	ShowDrain(view, []string{"node-a"}, dao.DrainOptions{
		GracePeriodSeconds: 30, Timeout: time.Minute,
	}, func(ResourceViewer, []string, dao.DrainOptions) {
		t.Fatal("unexpected drain callback")
	})
	modal, ok := app.Content.GetPrimitive(drainKey).(*tview.ModalForm)
	require.True(t, ok)

	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(130, 40)

	dialog := styles.Dialog()
	for i, label := range []string{"Cancel", "OK"} {
		t.Run(label, func(t *testing.T) {
			// The two buttons follow the six drain form fields.
			modal.SetFocus(6 + i)
			app.SetFocus(modal)
			button, ok := app.GetFocus().(*tview.Button)
			require.True(t, ok)
			require.Equal(t, label, button.GetLabel())

			screen.Clear()
			modal.Draw(screen)
			fg, bg, _ := drainButtonStyle(t, screen, label).Decompose()
			assert.Equal(t, dialog.ButtonFocusFgColor.Color(), fg)
			assert.Equal(t, dialog.ButtonFocusBgColor.Color(), bg)
		})
	}
}

func drainButtonStyle(t *testing.T, screen tcell.SimulationScreen, label string) tcell.Style {
	t.Helper()
	width, height := screen.Size()
	for y := range height {
		var row strings.Builder
		for x := range width {
			r, _, _, _ := screen.GetContent(x, y)
			row.WriteRune(r)
		}
		if i := strings.Index(row.String(), label); i >= 0 {
			x := utf8.RuneCountInString(row.String()[:i])
			_, _, style, _ := screen.GetContent(x, y)
			return style
		}
	}
	t.Fatalf("button %q not rendered", label)
	return tcell.StyleDefault
}
