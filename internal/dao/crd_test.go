// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"

	"github.com/derailed/k9s/internal/client"
	"github.com/derailed/k9s/internal/dao"
	"github.com/derailed/k9s/internal/watch"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/dynamic/fake"
)

type crdConn struct {
	client.Connection
	dial dynamic.Interface
}

func (c crdConn) DynDial() (dynamic.Interface, error)                    { return c.dial, nil }
func (crdConn) CanI(string, *client.GVR, string, []string) (bool, error) { return true, nil }

// The informer cache drops the schemas, the yaml must still have them.
func TestCRDToYAMLSchema(t *testing.T) {
	o := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "apiextensions.k8s.io/v1",
		"kind":       "CustomResourceDefinition",
		"metadata":   map[string]any{"name": "fred.acme.io"},
		"spec": map[string]any{
			"versions": []any{map[string]any{
				"name":   "v1",
				"schema": map[string]any{"openAPIV3Schema": map[string]any{"type": "object"}},
			}},
		},
	}}
	f := watch.NewFactory(crdConn{dial: fake.NewSimpleDynamicClientWithCustomListKinds(
		runtime.NewScheme(),
		map[schema.GroupVersionResource]string{client.CrdGVR.GVR(): "CustomResourceDefinitionList"},
		o,
	)})
	f.Start(client.BlankNamespace)
	defer f.Terminate()

	var c dao.CustomResourceDefinition
	c.Init(f, client.CrdGVR)
	_, err := c.Get(t.Context(), "-/fred.acme.io")
	require.NoError(t, err)

	raw, err := c.ToYAML("-/fred.acme.io", false)
	require.NoError(t, err)
	assert.Contains(t, raw, "openAPIV3Schema:")
}
