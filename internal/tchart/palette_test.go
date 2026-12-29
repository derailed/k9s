// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package tchart_test

import (
	"testing"
	"time"

	"github.com/derailed/k9s/internal/tchart"
	"github.com/derailed/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDrawSeriesColors(t *testing.T) {
	blue, purple := tcell.GetColor("#123456"), tcell.GetColor("#abcdef")
	uu := map[string]struct {
		colors    []tcell.Color
		ok, fault tcell.Color
		spark     tcell.Color
	}{
		"nil": {
			ok: tcell.ColorGreen, fault: tcell.ColorOrange, spark: tcell.ColorGreen,
		},
		"empty": {
			colors: []tcell.Color{},
			ok:     tcell.ColorGreen, fault: tcell.ColorOrange, spark: tcell.ColorGreen,
		},
		"single": {
			colors: []tcell.Color{blue},
			ok:     blue, fault: tcell.ColorOrange, spark: blue,
		},
		"two": {
			colors: []tcell.Color{blue, purple},
			ok:     blue, fault: purple, spark: purple,
		},
		"three": {
			colors: []tcell.Color{purple, blue, tcell.ColorRed},
			ok:     purple, fault: blue, spark: purple,
		},
		"four": {
			colors: []tcell.Color{blue, purple, tcell.ColorRed, tcell.ColorYellow},
			ok:     blue, fault: purple, spark: tcell.ColorYellow,
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			screen := tcell.NewSimulationScreen("UTF-8")
			require.NoError(t, screen.Init())
			t.Cleanup(screen.Fini)
			screen.SetSize(30, 10)

			t.Run("gauge", func(t *testing.T) {
				g := tchart.NewGauge("gauge")
				g.SetRect(0, 0, 30, 10)
				g.SetSeriesColors(tcell.ColorRed, tcell.ColorBlue)
				g.Add(1, 2)
				g.Draw(screen)

				// Applying a new skin replaces the previous palette.
				screen.Clear()
				g.SetSeriesColors(u.colors...)
				require.NotPanics(t, func() { g.Draw(screen) })
				var arrows []tcell.Color
				for x := range 30 {
					for y := range 10 {
						r, _, style, _ := screen.GetContent(x, y)
						if r == '↑' {
							fg, _, _ := style.Decompose()
							arrows = append(arrows, fg)
						}
					}
				}
				assert.Equal(t, []tcell.Color{u.ok, u.fault}, arrows)
			})

			t.Run("sparkline", func(t *testing.T) {
				s := tchart.NewSparkLine("sparkline", "c")
				s.SetRect(0, 0, 30, 10)
				s.SetColorIndex(3)
				s.SetMax(10)
				s.AddMetric(time.Unix(1, 0), 5)
				s.SetSeriesColors(tcell.ColorRed, tcell.ColorBlue)
				s.Draw(screen)

				screen.Clear()
				s.SetSeriesColors(u.colors...)
				require.NotPanics(t, func() { s.Draw(screen) })
				r, _, style, _ := screen.GetContent(28, 7)
				assert.Equal(t, '█', r)
				fg, _, _ := style.Decompose()
				assert.Equal(t, u.spark, fg)
			})
		})
	}
}
