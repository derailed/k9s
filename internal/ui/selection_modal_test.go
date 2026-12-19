// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"strings"
	"testing"

	"github.com/derailed/k9s/internal/ui"
	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelectionModal(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	defer screen.Fini()
	screen.SetSize(80, 12)

	form := tview.NewForm().AddButton("Cancel", nil).AddButton("OK", nil)
	names := []string{"worker-c", "worker-a", "worker-b", "worker-d", "worker-e"}
	m := ui.NewSelectionModal(tview.NewModalForm("<Cordon>", form), form, "Cordon 5 nodes?", names)
	draw := func() string {
		screen.Clear()
		m.Draw(screen)
		var text strings.Builder
		w, h := screen.Size()
		for y := range h {
			for x := range w {
				r, _, _, _ := screen.GetContent(x, y)
				text.WriteRune(r)
			}
			text.WriteByte('\n')
		}
		assert.Contains(t, text.String(), "Cordon 5 nodes?")
		assert.Contains(t, text.String(), "Cancel")
		assert.Contains(t, text.String(), "OK")
		return text.String()
	}

	first := draw()
	assert.Contains(t, first, "worker-a")
	assert.Contains(t, first, "worker-c")
	assert.NotContains(t, first, "worker-d")
	assert.Contains(t, first, "PgUp/PgDn 1/2")
	assert.Equal(t, "worker-c", names[0], "display sorting must not reorder the action")

	m.InputHandler()(tcell.NewEventKey(tcell.KeyPgDn, 0, tcell.ModNone), nil)
	second := draw()
	assert.Contains(t, second, "worker-d")
	assert.Contains(t, second, "worker-e")
	assert.Contains(t, second, "PgUp/PgDn 2/2")
	m.InputHandler()(tcell.NewEventKey(tcell.KeyPgUp, 0, tcell.ModNone), nil)
	assert.Equal(t, first, draw())

	screen.SetSize(80, 24)
	all := draw()
	assert.NotContains(t, all, "PgUp")
	for _, name := range names {
		assert.Contains(t, all, name)
	}

	// At 80 columns, the modal has 26 columns for each name.
	names[0] = strings.Repeat("a", 26) + ".example.org"
	m = ui.NewSelectionModal(tview.NewModalForm("<Cordon>", form), form, "Cordon 5 nodes?", names)
	wrapped := draw()
	assert.Contains(t, wrapped, strings.Repeat("a", 26))
	assert.Contains(t, wrapped, ".example.org")
}
