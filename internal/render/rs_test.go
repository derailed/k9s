// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"testing"

	"github.com/derailed/k9s/internal/model1"
	"github.com/derailed/k9s/internal/render"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReplicaSetRender(t *testing.T) {
	c := render.ReplicaSet{}
	r := model1.NewRow(4)

	require.NoError(t, c.Render(load(t, "rs"), "", &r))
	assert.Equal(t, "icx/icx-db-7d4b578979", r.ID)
	assert.Equal(t, model1.Fields{"icx", "icx-db-7d4b578979", "n/a", "1", "1", "1"}, r.Fields[:6])
}

func TestReplicaSetRenderValid(t *testing.T) {
	uu := map[string]struct {
		replicas, statusReplicas, ready int64
		valid                           string
	}{
		"happy":             {replicas: 1, statusReplicas: 1, ready: 1},
		"no-pods-created":   {replicas: 3, statusReplicas: 0, ready: 0, valid: "want 3 replicas got 0 ready"},
		"some-pods-created": {replicas: 3, statusReplicas: 1, ready: 1, valid: "want 3 replicas got 1 ready"},
		"pod-not-ready":     {replicas: 1, statusReplicas: 1, ready: 0, valid: "mismatch desired(1) vs ready(0)"},
		"scaled-to-zero":    {replicas: 0, statusReplicas: 0, ready: 0},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			o := load(t, "rs")
			o.Object["spec"].(map[string]any)["replicas"] = u.replicas
			st := o.Object["status"].(map[string]any)
			st["replicas"] = u.statusReplicas
			st["readyReplicas"] = u.ready

			c := render.ReplicaSet{}
			r := model1.NewRow(11)
			require.NoError(t, c.Render(o, "", &r))
			assert.Equal(t, u.valid, r.Fields[9])
		})
	}
}

func TestReplicaSetRenderContainers(t *testing.T) {
	uu := map[string]struct {
		initContainers []any
		containers     string
		images         string
	}{
		"regular-containers": {
			containers: "icx-db",
			images:     "postgres:9.2-alpine",
		},
		"init-and-sidecar-containers": {
			initContainers: []any{
				map[string]any{"name": "setup", "image": "busybox:1.36"},
				map[string]any{"name": "proxy", "image": "envoy:1.30", "restartPolicy": "Always"},
			},
			containers: "setup,proxy,icx-db",
			images:     "busybox:1.36,envoy:1.30,postgres:9.2-alpine",
		},
	}
	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			o := load(t, "rs")
			spec := o.Object["spec"].(map[string]any)["template"].(map[string]any)["spec"].(map[string]any)
			if u.initContainers != nil {
				spec["initContainers"] = u.initContainers
			}
			r := model1.NewRow(11)
			require.NoError(t, render.ReplicaSet{}.Render(o, "", &r))
			assert.Equal(t, u.containers, r.Fields[6])
			assert.Equal(t, u.images, r.Fields[7])
		})
	}
}
