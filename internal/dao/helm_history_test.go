// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"helm.sh/helm/v3/pkg/chart"
	"helm.sh/helm/v3/pkg/release"
)

func TestReleaseValues(t *testing.T) {
	defaults := map[string]any{
		"replicas": 1,
		"image":    map[string]any{"repo": "nginx", "tag": "1.0"},
	}

	uu := map[string]struct {
		config    map[string]any
		allValues bool
		e         map[string]any
	}{
		"user": {
			config: map[string]any{"replicas": 5},
			e:      map[string]any{"replicas": 5},
		},
		"all": {
			config: map[string]any{
				"replicas": 5,
				"image":    map[string]any{"tag": "2.0"},
				"extra":    "fred",
			},
			allValues: true,
			e: map[string]any{
				"replicas": 5,
				"image":    map[string]any{"repo": "nginx", "tag": "2.0"},
				"extra":    "fred",
			},
		},
		"all-no-user-values": {
			allValues: true,
			e:         defaults,
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			vals, err := releaseValues(&release.Release{
				Chart: &chart.Chart{
					Metadata: &chart.Metadata{Name: "fred"},
					Values:   defaults,
				},
				Config: u.config,
			}, u.allValues)

			require.NoError(t, err)
			assert.Equal(t, u.e, vals)
		})
	}
}
