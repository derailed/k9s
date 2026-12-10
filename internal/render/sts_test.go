// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"testing"

	"github.com/derailed/k9s/internal/model1"
	"github.com/derailed/k9s/internal/render"
	"github.com/derailed/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatefulSetRender(t *testing.T) {
	c := render.StatefulSet{}
	r := model1.NewRow(4)

	require.NoError(t, c.Render(load(t, "sts"), "", &r))
	assert.Equal(t, "default/nginx-sts", r.ID)
	assert.Equal(t, model1.Fields{"default", "nginx-sts", "n/a", "4/4", "app=nginx-sts", "nginx-sts", "nginx", "k8s.gcr.io/nginx-slim:0.8", "app=nginx-sts", ""}, r.Fields[:len(r.Fields)-1])
}

func TestStatefulSetColorer(t *testing.T) {
	uu := map[string]struct {
		ready string
		e     tcell.Color
	}{
		"scaled-to-zero": {ready: "0/0", e: model1.PendingColor},
		"healthy":        {ready: "2/2", e: model1.StdColor},
		"not-ready":      {ready: "1/2", e: model1.ErrColor},
	}

	h := model1.Header{
		model1.HeaderColumn{Name: "NAME"},
		model1.HeaderColumn{Name: "READY"},
		model1.HeaderColumn{Name: "VALID"},
	}

	var r render.StatefulSet
	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			valid := ""
			if k == "not-ready" {
				valid = "want 2 replicas got 1 available"
			}
			re := model1.RowEvent{
				Kind: model1.EventUnchanged,
				Row:  model1.Row{Fields: model1.Fields{"fred", u.ready, valid}},
			}
			assert.Equal(t, u.e, r.ColorerFunc()("", h, &re))
		})
	}
}
