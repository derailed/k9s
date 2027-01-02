// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"testing"

	"github.com/derailed/k9s/internal/model1"
	"github.com/derailed/k9s/internal/render"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestNetworkPolicyRender(t *testing.T) {
	c := render.NetworkPolicy{}
	r := model1.NewRow(9)

	require.NoError(t, c.Render(load(t, "np"), "", &r))
	assert.Equal(t, "default/fred", r.ID)
	assert.Equal(t, model1.Fields{"default", "fred", "app=nginx", "ns:app=blee,po:app=fred", "TCP:6379", "172.17.0.0/16[172.17.1.0/24,172.17.3.0/24...]", "", "TCP:5978", "10.0.0.0/24"}, r.Fields[:9])
}

func TestNetworkPolicyRules(t *testing.T) {
	uu := map[string]struct {
		rule        map[string]any
		sels, ports string
	}{
		"port": {
			rule:  map[string]any{"ports": []any{map[string]any{"protocol": "TCP", "port": int64(80)}}},
			ports: "TCP:80",
		},
		"named-port": {
			rule:  map[string]any{"ports": []any{map[string]any{"protocol": "TCP", "port": "http"}}},
			ports: "TCP:http",
		},
		"port-range": {
			rule:  map[string]any{"ports": []any{map[string]any{"protocol": "TCP", "port": int64(32000), "endPort": int64(32768)}}},
			ports: "TCP:32000-32768",
		},
		"all-namespaces": {
			rule: peers(map[string]any{"namespaceSelector": map[string]any{}}),
			sels: "ns:*",
		},
		"all-pods": {
			rule: peers(map[string]any{"podSelector": map[string]any{}}),
			sels: "po:*",
		},
		"pods-in-all-namespaces": {
			rule: peers(map[string]any{"podSelector": labels("role", "frontend"), "namespaceSelector": map[string]any{}}),
			sels: "po:role=frontend&ns:*",
		},
		"pods-in-namespace": {
			rule: peers(map[string]any{"podSelector": labels("role", "frontend"), "namespaceSelector": labels("project", "shop")}),
			sels: "po:role=frontend&ns:project=shop",
		},
		"pods-or-namespace": {
			rule: peers(map[string]any{"podSelector": labels("role", "frontend")}, map[string]any{"namespaceSelector": labels("project", "shop")}),
			sels: "po:role=frontend,ns:project=shop",
		},
		"expressions": {
			rule: peers(map[string]any{"namespaceSelector": exps("env", "In", "dev", "qa")}),
			sels: "ns:env-Indev,qa",
		},
		"labels-and-expressions": {
			rule: peers(map[string]any{"podSelector": map[string]any{
				"matchLabels":      map[string]any{"role": "frontend"},
				"matchExpressions": []any{map[string]any{"key": "canary", "operator": "Exists"}},
			}}),
			sels: "po:role=frontend--canary-Exists",
		},
		"ip-block": {
			rule: peers(map[string]any{"ipBlock": map[string]any{"cidr": "10.0.0.0/24"}}),
		},
		"no-peers": {
			rule: map[string]any{},
		},
	}

	for k, uc := range uu {
		t.Run(k, func(t *testing.T) {
			in, eg := map[string]any{}, map[string]any{}
			for key, v := range uc.rule {
				in[key], eg[key] = v, v
				if key == "from" {
					delete(eg, key)
					eg["to"] = v
				}
			}
			o := unstructured.Unstructured{Object: map[string]any{
				"apiVersion": "networking.k8s.io/v1",
				"kind":       "NetworkPolicy",
				"metadata":   map[string]any{"namespace": "default", "name": "fred"},
				"spec": map[string]any{
					"podSelector": map[string]any{},
					"ingress":     []any{in},
					"egress":      []any{eg},
				},
			}}

			var r model1.Row
			require.NoError(t, render.NetworkPolicy{}.Render(&o, "", &r))
			assert.Equal(t, model1.Fields{uc.sels, uc.ports}, r.Fields[3:5])
			assert.Equal(t, model1.Fields{uc.sels, uc.ports}, r.Fields[6:8])
		})
	}
}

// Helpers...

func peers(pp ...any) map[string]any {
	return map[string]any{"from": pp}
}

func labels(k, v string) map[string]any {
	return map[string]any{"matchLabels": map[string]any{k: v}}
}

func exps(k, op string, vv ...any) map[string]any {
	return map[string]any{"matchExpressions": []any{map[string]any{"key": k, "operator": op, "values": vv}}}
}
