// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/derailed/k9s/internal/client"
	"github.com/derailed/k9s/internal/config"
	"github.com/derailed/k9s/internal/model"
	"github.com/derailed/k9s/internal/tchart"
	"github.com/stretchr/testify/assert"
)

func TestPulseChangedSeriesColors(t *testing.T) {
	uu := map[string]struct {
		colors        config.Colors
		total, faults int
	}{
		"hex_no_faults": {
			colors: config.Colors{"#ff0000", "#00ff00", "#0000ff"},
			total:  3,
		},
		"named_no_faults": {
			colors: config.Colors{"green", "orange", "red"},
			total:  3,
		},
		"hex_no_resources": {
			colors: config.Colors{"#ff0000", "#00ff00", "#0000ff"},
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			g := tchart.NewGauge(client.DpGVR.String())
			g.SetSeriesColors(u.colors.Colors()...)
			p := Pulse{charts: map[*client.GVR]Graphable{client.DpGVR: g}}

			assert.NotPanics(t, func() {
				p.PulseChanged(model.HealthPoint{GVR: client.DpGVR, Total: u.total, Faults: u.faults})
			})
		})
	}
}
