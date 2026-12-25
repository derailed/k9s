// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/derailed/k9s/internal/config/mock"
	"github.com/derailed/k9s/internal/ui"
	"github.com/derailed/tcell/v2"
	"github.com/stretchr/testify/assert"
)

type replicaSetViewerStub struct {
	ResourceViewer

	app *App
}

func (s *replicaSetViewerStub) App() *App {
	return s.app
}

func TestReplicaSetBindKeysReadOnly(t *testing.T) {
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
			r := ReplicaSet{ResourceViewer: &replicaSetViewerStub{app: NewApp(cfg)}}

			aa := ui.NewKeyActions()
			r.bindKeys(aa)

			_, hasRollback := aa.Get(tcell.KeyCtrlL)
			assert.Equal(t, !u.readOnly, hasRollback)
		})
	}
}
