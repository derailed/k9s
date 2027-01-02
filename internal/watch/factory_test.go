// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package watch

import (
	"errors"
	"testing"

	"github.com/derailed/k9s/internal/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/dynamic/fake"
	k8stesting "k8s.io/client-go/testing"
)

type dynConn struct {
	client.Connection
	dial dynamic.Interface
}

func (c dynConn) DynDial() (dynamic.Interface, error)                    { return c.dial, nil }
func (dynConn) CanI(string, *client.GVR, string, []string) (bool, error) { return true, nil }

func TestFactoryGetColdCache(t *testing.T) {
	rs := &unstructured.Unstructured{}
	rs.SetAPIVersion("apps/v1")
	rs.SetKind("ReplicaSet")
	rs.SetNamespace("ns1")
	rs.SetName("rs1")

	dial := fake.NewSimpleDynamicClientWithCustomListKinds(
		runtime.NewScheme(),
		map[schema.GroupVersionResource]string{client.RsGVR.GVR(): "ReplicaSetList"},
		rs,
	)
	// Informer LIST never succeeds, so the cache stays cold.
	dial.PrependReactor("list", "replicasets", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("slow list")
	})

	f := NewFactory(dynConn{dial: dial})
	f.Start("ns1")
	defer f.Terminate()

	o, err := f.Get(client.RsGVR, "ns1/rs1", true, nil)
	require.NoError(t, err)
	assert.Equal(t, "rs1", o.(*unstructured.Unstructured).GetName())
}

func TestFactoryCRDSchemas(t *testing.T) {
	version := func(n string) map[string]any {
		return map[string]any{
			"name":         n,
			"served":       true,
			"storage":      n == "v1",
			"subresources": map[string]any{"scale": map[string]any{"specReplicasPath": ".spec.replicas"}},
		}
	}
	v1, v1beta1 := version("v1"), version("v1beta1")
	v1["schema"] = map[string]any{"openAPIV3Schema": map[string]any{"type": "object"}}
	v1beta1["schema"] = map[string]any{"openAPIV3Schema": map[string]any{"type": "object"}}
	crd := &unstructured.Unstructured{Object: map[string]any{
		"spec": map[string]any{
			"group":    "acme.io",
			"versions": []any{v1, v1beta1},
		},
	}}
	crd.SetAPIVersion("apiextensions.k8s.io/v1")
	crd.SetKind("CustomResourceDefinition")
	crd.SetName("fred.acme.io")

	// Only CRDs lose their schemas.
	cm := &unstructured.Unstructured{Object: map[string]any{
		"spec": map[string]any{
			"versions": []any{map[string]any{"schema": "blee"}},
		},
	}}
	cm.SetAPIVersion("v1")
	cm.SetKind("ConfigMap")
	cm.SetNamespace("ns1")
	cm.SetName("cm1")

	f := NewFactory(dynConn{dial: fake.NewSimpleDynamicClientWithCustomListKinds(
		runtime.NewScheme(),
		map[schema.GroupVersionResource]string{
			client.CrdGVR.GVR(): "CustomResourceDefinitionList",
			client.CmGVR.GVR():  "ConfigMapList",
		},
		crd, cm,
	)})
	f.Start("ns1")
	defer f.Terminate()

	// The second pass hits an informer that is already running.
	for range 2 {
		oo, err := f.List(client.CrdGVR, client.ClusterScope, true, labels.Everything())
		require.NoError(t, err)
		require.Len(t, oo, 1)
		u := oo[0].(*unstructured.Unstructured)
		assert.Equal(t, "fred.acme.io", u.GetName())
		assert.Equal(t, map[string]any{
			"group":    "acme.io",
			"versions": []any{version("v1"), version("v1beta1")},
		}, u.Object["spec"])
	}

	oo, err := f.List(client.CmGVR, "ns1", true, labels.Everything())
	require.NoError(t, err)
	require.Len(t, oo, 1)
	assert.Equal(t, cm.Object["spec"], oo[0].(*unstructured.Unstructured).Object["spec"])
}

func TestStripCRDSchemas(t *testing.T) {
	uu := map[string]struct {
		o, e any
	}{
		"not-unstructured": {o: "fred", e: "fred"},
		"empty": {
			o: &unstructured.Unstructured{},
			e: &unstructured.Unstructured{},
		},
		"no-versions": {
			o: &unstructured.Unstructured{Object: map[string]any{"spec": map[string]any{"group": "acme.io"}}},
			e: &unstructured.Unstructured{Object: map[string]any{"spec": map[string]any{"group": "acme.io"}}},
		},
		"toast-versions": {
			o: &unstructured.Unstructured{Object: map[string]any{"spec": map[string]any{"versions": "v1"}}},
			e: &unstructured.Unstructured{Object: map[string]any{"spec": map[string]any{"versions": "v1"}}},
		},
		"toast-version": {
			o: &unstructured.Unstructured{Object: map[string]any{"spec": map[string]any{"versions": []any{nil, "v1"}}}},
			e: &unstructured.Unstructured{Object: map[string]any{"spec": map[string]any{"versions": []any{nil, "v1"}}}},
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			o, err := stripCRDSchemas(u.o)
			require.NoError(t, err)
			assert.Equal(t, u.e, o)
		})
	}
}
