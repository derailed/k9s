// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/derailed/k9s/internal/client"
	"github.com/derailed/k9s/internal/dao"
	"github.com/derailed/k9s/internal/render/helm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"helm.sh/helm/v3/pkg/chart"
	"helm.sh/helm/v3/pkg/release"
	"helm.sh/helm/v3/pkg/storage/driver"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/version"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

func TestHelmChartListDownloads(t *testing.T) {
	t.Setenv("HELM_DRIVER", "")
	srv := newHelmServer(t)
	srv.put(t, "fred", 1, release.StatusSuperseded)
	srv.put(t, "fred", 2, release.StatusDeployed)
	srv.put(t, "blee", 1, release.StatusDeployed)

	var h dao.HelmChart
	h.Init(srv.factory(t), client.HmGVR)

	uu := []struct {
		name            string
		change          func()
		releases, pulls []string
	}{
		{
			name:     "first load skips superseded revisions",
			change:   func() {},
			releases: []string{"blee-1.0.1 v1 deployed", "fred-1.0.2 v2 deployed"},
			pulls:    []string{"blee.v1", "fred.v2"},
		},
		{
			name:     "unchanged releases are not downloaded again",
			change:   func() {},
			releases: []string{"blee-1.0.1 v1 deployed", "fred-1.0.2 v2 deployed"},
		},
		{
			name:     "upgrade in progress shows the latest revision",
			change:   func() { srv.put(t, "fred", 3, release.StatusPendingUpgrade) },
			releases: []string{"blee-1.0.1 v1 deployed", "fred-1.0.3 v3 pending-upgrade"},
			pulls:    []string{"blee.v1", "fred.v2", "fred.v3"},
		},
		{
			name: "status change on an existing revision",
			change: func() {
				srv.put(t, "fred", 2, release.StatusSuperseded)
				srv.put(t, "fred", 3, release.StatusDeployed)
			},
			releases: []string{"blee-1.0.1 v1 deployed", "fred-1.0.3 v3 deployed"},
			pulls:    []string{"blee.v1", "fred.v3"},
		},
		{
			name:     "uninstall",
			change:   func() { srv.remove(t, "blee", 1) },
			releases: []string{"fred-1.0.3 v3 deployed"},
			pulls:    []string{"fred.v3"},
		},
	}

	for _, u := range uu {
		t.Run(u.name, func(t *testing.T) {
			u.change()
			srv.pulls = nil

			oo, err := h.List(context.Background(), client.BlankNamespace)
			require.NoError(t, err)

			rr := make([]string, 0, len(oo))
			for _, o := range oo {
				r := o.(helm.ReleaseRes).Release
				rr = append(rr, fmt.Sprintf("%s-%s v%d %s", r.Chart.Metadata.Name, r.Chart.Metadata.Version, r.Version, r.Info.Status))
			}
			assert.Equal(t, u.releases, rr)
			assert.ElementsMatch(t, u.pulls, srv.pulls)
		})
	}
}

func TestHelmChartListOtherDriver(t *testing.T) {
	t.Setenv("HELM_DRIVER", "memory")
	srv := newHelmServer(t)
	srv.put(t, "fred", 1, release.StatusDeployed)

	var h dao.HelmChart
	h.Init(srv.factory(t), client.HmGVR)
	oo, err := h.List(context.Background(), client.BlankNamespace)

	require.NoError(t, err)
	assert.Empty(t, oo)
	assert.Zero(t, srv.lists)
}

// ----------------------------------------------------------------------------
// Helpers...

const helmTestNS = "ns1"

// helmServer is an api server that serves helm release secrets and tracks which ones were downloaded.
type helmServer struct {
	*httptest.Server

	clt     *fake.Clientset
	version int
	lists   int
	pulls   []string
}

func newHelmServer(t *testing.T) *helmServer {
	s := helmServer{clt: fake.NewClientset()}
	mux := http.NewServeMux()
	mux.HandleFunc("/version", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, version.Info{Major: "1", Minor: "35"})
	})
	mux.HandleFunc("/api/v1/secrets", s.listSecrets)
	s.Server = httptest.NewServer(mux)
	t.Cleanup(s.Close)

	return &s
}

func (s *helmServer) listSecrets(w http.ResponseWriter, r *http.Request) {
	s.lists++
	ll, err := s.clt.CoreV1().Secrets("").List(r.Context(), metav1.ListOptions{
		LabelSelector: r.URL.Query().Get("labelSelector"),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if strings.Contains(r.Header.Get("Accept"), "as=PartialObjectMetadataList") {
		mm := metav1.PartialObjectMetadataList{
			TypeMeta: metav1.TypeMeta{APIVersion: "meta.k8s.io/v1", Kind: "PartialObjectMetadataList"},
		}
		for i := range ll.Items {
			mm.Items = append(mm.Items, metav1.PartialObjectMetadata{ObjectMeta: ll.Items[i].ObjectMeta})
		}
		writeJSON(w, mm)
		return
	}

	for i := range ll.Items {
		s.pulls = append(s.pulls, strings.TrimPrefix(ll.Items[i].Name, "sh.helm.release.v1."))
	}
	ll.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "SecretList"}
	writeJSON(w, ll)
}

// put stores a release revision the way helm does and bumps its resource version.
func (s *helmServer) put(t *testing.T, name string, rev int, status release.Status) {
	t.Helper()

	ctx, secrets := context.Background(), s.clt.CoreV1().Secrets(helmTestNS)
	key := releaseKey(name, rev)
	rel := release.Release{
		Name:      name,
		Namespace: helmTestNS,
		Version:   rev,
		Info:      &release.Info{Status: status},
		Chart:     &chart.Chart{Metadata: &chart.Metadata{Name: name, Version: fmt.Sprintf("1.0.%d", rev)}},
	}
	d := driver.NewSecrets(secrets)
	if _, err := secrets.Get(ctx, key, metav1.GetOptions{}); err == nil {
		require.NoError(t, d.Update(key, &rel))
	} else {
		require.NoError(t, d.Create(key, &rel))
	}

	// The fake clientset does not assign these.
	sec, err := secrets.Get(ctx, key, metav1.GetOptions{})
	require.NoError(t, err)
	s.version++
	sec.UID, sec.ResourceVersion = types.UID(key), fmt.Sprintf("%d", s.version)
	_, err = secrets.Update(ctx, sec, metav1.UpdateOptions{})
	require.NoError(t, err)
}

func (s *helmServer) remove(t *testing.T, name string, rev int) {
	t.Helper()

	err := s.clt.CoreV1().Secrets(helmTestNS).Delete(context.Background(), releaseKey(name, rev), metav1.DeleteOptions{})
	require.NoError(t, err)
}

func (s *helmServer) factory(t *testing.T) dao.Factory {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config")
	require.NoError(t, clientcmd.WriteToFile(api.Config{
		Clusters:       map[string]*api.Cluster{"c1": {Server: s.URL}},
		Contexts:       map[string]*api.Context{"c1": {Cluster: "c1"}},
		CurrentContext: "c1",
	}, path))
	flags := genericclioptions.NewConfigFlags(false)
	flags.KubeConfig = &path

	return helmFactory{conn: helmConn{cfg: client.NewConfig(flags)}}
}

func releaseKey(name string, rev int) string {
	return fmt.Sprintf("sh.helm.release.v1.%s.v%d", name, rev)
}

func writeJSON(w http.ResponseWriter, o any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(o)
}

type helmFactory struct {
	dao.Factory

	conn client.Connection
}

func (f helmFactory) Client() client.Connection { return f.conn }

type helmConn struct {
	client.Connection

	cfg *client.Config
}

func (c helmConn) Config() *client.Config { return c.cfg }
