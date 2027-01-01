// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"testing"

	"github.com/derailed/k9s/internal/model1"
	"github.com/derailed/k9s/internal/render"
	"github.com/derailed/tcell/v2"
	"github.com/stretchr/testify/assert"
)

func TestWorkloadLifecycleColors(t *testing.T) {
	workload := render.Workload{}
	header := workload.Header("")
	colorer := workload.ColorerFunc()
	oldAdd, oldMod, oldKill, oldPending := model1.AddColor, model1.ModColor, model1.KillColor, model1.PendingColor
	t.Cleanup(func() {
		model1.AddColor, model1.ModColor, model1.KillColor, model1.PendingColor = oldAdd, oldMod, oldKill, oldPending
	})
	model1.AddColor, model1.ModColor, model1.KillColor, model1.PendingColor = tcell.ColorWhite, tcell.ColorYellow, tcell.ColorRed, tcell.ColorOrange
	for kind, want := range map[model1.ResEvent]tcell.Color{
		model1.EventAdd:    model1.AddColor,
		model1.EventUpdate: model1.ModColor,
		model1.EventDelete: model1.KillColor,
	} {
		event := model1.NewRowEvent(kind, model1.Row{Fields: model1.Fields{"v1/pods", "default", "p1", "OK", "1/1", "", "1m"}})
		assert.Equal(t, want, colorer("", header, &event))
	}
	event := model1.NewRowEvent(model1.EventUnchanged, model1.Row{Fields: model1.Fields{"v1/pods", "default", "p1", "OK", "1/1", "", "1m"}})
	tint := colorer("", header, &event)
	assert.NotEqual(t, model1.StdColor, tint)
	event.Row.Fields[3] = "DEGRADED"
	assert.Equal(t, model1.PendingColor, colorer("", header, &event))
}
