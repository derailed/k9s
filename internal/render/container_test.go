// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"fmt"
	"testing"
	"time"

	cfg "github.com/derailed/k9s/internal/config"
	"github.com/derailed/k9s/internal/model1"
	"github.com/derailed/k9s/internal/render"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	mv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"
)

func TestContainer(t *testing.T) {
	var c render.Container

	cres := render.ContainerRes{
		Container: makeContainer(),
		Status:    makeContainerStatus(),
		MX:        makeContainerMetrics(),
		Age:       makeAge(),
	}
	var r model1.Row
	require.NoError(t, c.Render(cres, "blee", &r))
	assert.Equal(t, "fred", r.ID)
	assert.Equal(t, model1.Fields{
		"",
		"fred",
		"●",
		"img",
		"false",
		"Running",
		"0",
		"off:off:off",
		"10",
		"20:20",
		"50",
		"50",
		"20",
		"100:100",
		"20",
		"20",
		"0:0",
		"",
		"container is not ready",
	},
		r.Fields[:len(r.Fields)-1],
	)
	assert.Equal(t, cres.Age.Time, r.Age)
}

func TestContainerCustomColumns(t *testing.T) {
	uu := map[string]struct {
		cols    []string
		eHeader []string
		eFields model1.Fields
	}{
		"none": {
			eHeader: []string{"IDX", "NAME", "PF", "IMAGE"},
			eFields: model1.Fields{"", "fred", "●", "img"},
		},
		"reorder": {
			cols:    []string{"NAME", "IMAGE", "STATE"},
			eHeader: []string{"NAME", "IMAGE", "STATE", "IDX"},
			eFields: model1.Fields{"fred", "img", "Running", ""},
		},
		"parens": {
			cols:    []string{"NAME", "PROBES(L:R:S)", "STATE"},
			eHeader: []string{"NAME", "PROBES(L:R:S)", "STATE", "IDX"},
			eFields: model1.Fields{"fred", "off:off:off", "Running", ""},
		},
		"jsonpath": {
			cols:    []string{"NAME", "IMG:.Container.image"},
			eHeader: []string{"NAME", "IMG", "IDX"},
			eFields: model1.Fields{"fred", "img", ""},
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			c := new(render.Container)
			if u.cols != nil {
				c.SetViewSetting(&cfg.ViewSetting{Columns: u.cols})
			}
			cres := render.ContainerRes{
				Container: makeContainer(),
				Status:    makeContainerStatus(),
				MX:        makeContainerMetrics(),
				Age:       makeAge(),
			}
			var r model1.Row
			require.NoError(t, c.Render(cres, "", &r))

			h := c.Header("")
			require.Len(t, r.Fields, len(h))
			assert.Equal(t, u.eHeader, h.ColumnNames(true)[:len(u.eHeader)])
			assert.Equal(t, u.eFields, r.Fields[:len(u.eFields)])
		})
	}
}

func BenchmarkContainerRender(b *testing.B) {
	var (
		c    render.Container
		r    model1.Row
		cres = render.ContainerRes{
			Container: makeContainer(),
			Status:    makeContainerStatus(),
			MX:        makeContainerMetrics(),
			Age:       makeAge(),
		}
	)

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_ = c.Render(cres, "blee", &r)
	}
}

// ----------------------------------------------------------------------------
// Helpers...

func toQty(s string) resource.Quantity {
	q, _ := resource.ParseQuantity(s)
	return q
}

func makeContainerMetrics() *mv1beta1.ContainerMetrics {
	return &mv1beta1.ContainerMetrics{
		Name: "fred",
		Usage: v1.ResourceList{
			v1.ResourceCPU:    toQty("10m"),
			v1.ResourceMemory: toQty("20Mi"),
		},
	}
}

func makeAge() metav1.Time {
	return metav1.Time{Time: testTime()}
}

func makeContainer() *v1.Container {
	return &v1.Container{
		Name:  "fred",
		Image: "img",
		Resources: v1.ResourceRequirements{
			Limits: v1.ResourceList{
				v1.ResourceCPU:    toQty("20m"),
				v1.ResourceMemory: toQty("100Mi"),
			},
		},
		Env: []v1.EnvVar{
			{
				Name:  "fred",
				Value: "1",
				ValueFrom: &v1.EnvVarSource{
					ConfigMapKeyRef: &v1.ConfigMapKeySelector{Key: "blee"},
				},
			},
		},
	}
}

func makeContainerStatus() *v1.ContainerStatus {
	return &v1.ContainerStatus{
		Name:         "fred",
		State:        v1.ContainerState{Running: &v1.ContainerStateRunning{}},
		RestartCount: 0,
	}
}

func testTime() time.Time {
	t, err := time.Parse(time.RFC3339, "2018-12-14T10:36:43.326972-07:00")
	if err != nil {
		fmt.Println("TestTime Failed", err)
	}
	return t
}
