// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/derailed/k9s/internal"
	"github.com/derailed/k9s/internal/client"
	"github.com/derailed/k9s/internal/config"
	"github.com/derailed/k9s/internal/model1"
	"github.com/derailed/k9s/internal/render"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
)

// Only the REST configuration is needed by the table DAO. All traffic stays
// inside the test's own HTTP server.
type workloadTestConn struct {
	client.Connection
	host string
}

func (c workloadTestConn) RestConfig() (*rest.Config, error) {
	return &rest.Config{Host: c.host}, nil
}

type workloadTestFactory struct {
	Factory
	conn client.Connection
}

func (f workloadTestFactory) Client() client.Connection { return f.conn }

func TestWorkloadListRequests(t *testing.T) {
	pod := client.PodGVR
	crd := client.NewGVR("workload-test.example/v1/widgets")
	global := client.NewGVR("workload-test.example/v1/globalwidgets")
	for gvr, namespaced := range map[*client.GVR]bool{pod: true, crd: true, global: false} {
		MetaAccess.mx.Lock()
		old, had := MetaAccess.resMetas[gvr]
		MetaAccess.resMetas[gvr] = &metav1.APIResource{Name: gvr.R(), Namespaced: namespaced}
		MetaAccess.mx.Unlock()
		t.Cleanup(func() {
			MetaAccess.mx.Lock()
			defer MetaAccess.mx.Unlock()
			if had {
				MetaAccess.resMetas[gvr] = old
			} else {
				delete(MetaAccess.resMetas, gvr)
			}
		})
	}

	tests := map[string]struct {
		gvrs     []string
		paths    []string
		fail     map[string]bool
		empty    bool
		wantErr  bool
		wantRows int
	}{
		"all failed": {
			gvrs:    []string{pod.String(), crd.String()},
			paths:   []string{"/api/v1/namespaces/default/pods", "/apis/workload-test.example/v1/namespaces/default/widgets"},
			fail:    map[string]bool{"/api/v1/namespaces/default/pods": true, "/apis/workload-test.example/v1/namespaces/default/widgets": true},
			wantErr: true,
		},
		"empty success is not failure": {
			gvrs:  []string{pod.String(), crd.String()},
			paths: []string{"/api/v1/namespaces/default/pods", "/apis/workload-test.example/v1/namespaces/default/widgets"},
			fail:  map[string]bool{"/apis/workload-test.example/v1/namespaces/default/widgets": true},
			empty: true,
		},
		"partial failure retains rows": {
			gvrs:     []string{pod.String(), crd.String()},
			paths:    []string{"/api/v1/namespaces/default/pods", "/apis/workload-test.example/v1/namespaces/default/widgets"},
			fail:     map[string]bool{"/apis/workload-test.example/v1/namespaces/default/widgets": true},
			wantRows: 1,
		},
		"explicit all namespaces": {
			gvrs:     []string{pod.String() + " all"},
			paths:    []string{"/api/v1/pods"},
			wantRows: 1,
		},
		"cluster scoped resource queried once": {
			gvrs:     []string{global.String() + " default,kube-system"},
			paths:    []string{"/apis/workload-test.example/v1/globalwidgets"},
			wantRows: 1,
		},
		"one failed namespace retains other": {
			gvrs:     []string{pod.String() + " default,kube-system"},
			paths:    []string{"/api/v1/namespaces/default/pods", "/api/v1/namespaces/kube-system/pods"},
			fail:     map[string]bool{"/api/v1/namespaces/default/pods": true},
			wantRows: 1,
		},
		"all subsumes named namespaces": {
			gvrs:     []string{pod.String() + " default,all"},
			paths:    []string{"/api/v1/pods"},
			wantRows: 1,
		},
		"duplicate namespace queried once": {
			gvrs:     []string{pod.String() + " default,default"},
			paths:    []string{"/api/v1/namespaces/default/pods"},
			wantRows: 1,
		},
		"same name across namespaces": {
			gvrs:     []string{pod.String() + " default,kube-system"},
			paths:    []string{"/api/v1/namespaces/default/pods", "/api/v1/namespaces/kube-system/pods"},
			wantRows: 2,
		},
		"same name across resource kinds": {
			gvrs:     []string{pod.String(), crd.String()},
			paths:    []string{"/api/v1/namespaces/default/pods", "/apis/workload-test.example/v1/namespaces/default/widgets"},
			wantRows: 2,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			requests := make(chan string, 10)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests <- r.URL.Path
				if tt.fail[r.URL.Path] {
					http.Error(w, "service unavailable", http.StatusServiceUnavailable)
					return
				}
				table := metav1.Table{
					TypeMeta:          metav1.TypeMeta{APIVersion: "meta.k8s.io/v1", Kind: "Table"},
					ColumnDefinitions: cols("Name", "Ready", "Status"),
				}
				if !tt.empty {
					namespace := "default"
					if _, suffix, ok := strings.Cut(r.URL.Path, "/namespaces/"); ok {
						namespace, _, _ = strings.Cut(suffix, "/")
					} else if strings.HasSuffix(r.URL.Path, "/globalwidgets") {
						namespace = ""
					}
					raw, _ := json.Marshal(metav1.PartialObjectMetadata{
						TypeMeta:   metav1.TypeMeta{APIVersion: "meta.k8s.io/v1", Kind: "PartialObjectMetadata"},
						ObjectMeta: metav1.ObjectMeta{Name: "same-name", Namespace: namespace},
					})
					cells := []any{"same-name", "1/1", "Running"}
					if strings.HasSuffix(r.URL.Path, "/widgets") {
						table.ColumnDefinitions = cols("Name", "Phase", "Region")
						cells = []any{"same-name", "Active", "us-east"}
					}
					table.Rows = []metav1.TableRow{{
						Cells:  cells,
						Object: runtime.RawExtension{Raw: raw},
					}}
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(table)
			}))
			defer server.Close()
			cfg := config.NewCustomView()
			cfg.Workloads[config.DefaultWorkloadGVRs] = tt.gvrs
			ctx := context.WithValue(context.Background(), internal.KeyViewConfig, cfg)
			dao := &Workload{}
			dao.Init(workloadTestFactory{conn: workloadTestConn{host: server.URL}}, client.WkGVR)
			rows, err := dao.List(ctx, "default")
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Len(t, rows, tt.wantRows)
			close(requests)
			var got []string
			for p := range requests {
				got = append(got, p)
			}
			assert.Equal(t, tt.paths, got)
			if len(rows) == 2 {
				var a, b model1.Row
				renderer := &render.Workload{}
				require.NoError(t, renderer.Render(rows[0], "", &a))
				require.NoError(t, renderer.Render(rows[1], "", &b))
				assert.NotEqual(t, a.ID, b.ID)
				if name == "same name across resource kinds" {
					assert.Equal(t, render.MissingValue, b.Fields[3])
					assert.Equal(t, render.NAValue, b.Fields[4])
				}
			}
		})
	}
}
