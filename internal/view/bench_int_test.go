// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/derailed/k9s/internal/client"
	"github.com/derailed/k9s/internal/config/mock"
	"github.com/derailed/k9s/internal/ui"
	"github.com/stretchr/testify/assert"
)

type benchViewerStub struct {
	ResourceViewer

	app *App
}

func (s *benchViewerStub) App() *App {
	return s.app
}

func (*benchViewerStub) GetTable() *Table {
	return NewTable(client.BeGVR)
}

// A benchmark puts a workload under load, so read-only mode must not bind it
// in either view that offers it, the way CronJob trigger/suspend are unbound.
func TestBenchBindKeysReadOnly(t *testing.T) {
	uu := map[string]struct {
		readOnly bool
	}{
		"read-write": {readOnly: false},
		"read-only":  {readOnly: true},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			cfg := mock.NewMockConfig(t)
			cfg.K9s.ReadOnly = u.readOnly
			stub := &benchViewerStub{app: NewApp(cfg)}

			svc := Service{ResourceViewer: stub}
			aa := ui.NewKeyActions()
			svc.bindKeys(aa)
			_, hasBench := aa.Get(ui.KeyB)
			assert.Equal(t, !u.readOnly, hasBench, "service bench")

			pf := PortForward{ResourceViewer: stub}
			aa = ui.NewKeyActions()
			pf.bindKeys(aa)
			_, hasBench = aa.Get(ui.KeyB)
			assert.Equal(t, !u.readOnly, hasBench, "port-forward bench")
		})
	}
}
