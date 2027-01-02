// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
)

// SelectionModal keeps the prompt and form visible while paging through the selection.
type SelectionModal struct {
	*tview.ModalForm
	prompt       string
	formHeight   int
	width, page  int
	names, lines []string
}

func NewSelectionModal(modal *tview.ModalForm, form *tview.Form, prompt string, items []string) *SelectionModal {
	names := slices.Clone(items)
	slices.Sort(names)
	m := &SelectionModal{
		ModalForm:  modal,
		prompt:     prompt,
		names:      names,
		formHeight: form.GetFormItemCount() + form.GetButtonCount() + 5,
	}
	m.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyPgUp:
			m.page--
		case tcell.KeyPgDn:
			m.page++
		default:
			return event
		}
		return nil
	})
	return m
}

func (m *SelectionModal) Draw(screen tcell.Screen) {
	w, h := screen.Size()
	// Match tview.ModalForm's text width and space reserved for the form and borders.
	width := max(w/3, 18) // Minimum width of the Cancel and OK buttons.
	if width != m.width {
		m.width = width
		m.lines = nil
		for _, name := range m.names {
			// Wrap before tview can clip a dot or dash at the right edge.
			for part := range slices.Chunk([]rune(name), width) {
				m.lines = append(m.lines, string(part))
			}
		}
	}
	rows := h - m.formHeight - len(tview.WordWrap(m.prompt, width))
	if len(m.lines) <= rows || len(m.lines) == 0 {
		m.page = 0
		m.SetText(m.prompt + "\n" + strings.Join(m.lines, "\n"))
	} else {
		rows = max(1, rows-1) // Reserve a line for navigation.
		pages := (len(m.lines) + rows - 1) / rows
		m.page = min(max(m.page, 0), pages-1)
		start := m.page * rows
		names := strings.Join(m.lines[start:min(start+rows, len(m.lines))], "\n")
		m.SetText(fmt.Sprintf("%s\n%s\nPgUp/PgDn %d/%d", m.prompt, names, m.page+1, pages))
	}
	m.ModalForm.Draw(screen)
}
