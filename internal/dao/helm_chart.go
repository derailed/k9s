// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"sync"

	"github.com/derailed/k9s/internal/client"
	"github.com/derailed/k9s/internal/config/data"
	"github.com/derailed/k9s/internal/render/helm"
	"github.com/derailed/k9s/internal/slogs"
	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart"
	"helm.sh/helm/v3/pkg/release"
	"helm.sh/helm/v3/pkg/storage"
	"helm.sh/helm/v3/pkg/storage/driver"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	corev1 "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/metadata"
)

// currentReleaseSel matches helm release secrets minus superseded revisions, which are never the latest one.
const currentReleaseSel = "owner=helm,status!=superseded"

var (
	_ Accessor  = (*HelmChart)(nil)
	_ Nuker     = (*HelmChart)(nil)
	_ Describer = (*HelmChart)(nil)
	_ Valuer    = (*HelmChart)(nil)
)

// HelmChart represents a helm chart.
type HelmChart struct {
	NonResource

	listMx   sync.Mutex
	versions map[types.UID]string // Release secrets resource versions as of the last download.
	releases []runtime.Object
}

// List returns a collection of resources.
func (h *HelmChart) List(ctx context.Context, ns string) ([]runtime.Object, error) {
	cfg, err := ensureHelmConfig(h.Client().Config().Flags(), ns)
	if err != nil {
		return nil, err
	}
	if cfg.Releases.Name() != driver.SecretsDriverName {
		return listReleases(cfg)
	}

	// Release secrets embed the whole chart, so only download them when their metadata changed since the last refresh.
	versions, err := releaseVersions(ctx, cfg, ns)
	if err != nil {
		return nil, err
	}
	h.listMx.Lock()
	defer h.listMx.Unlock()
	if h.versions != nil && maps.Equal(h.versions, versions) {
		return h.releases, nil
	}

	dial, err := cfg.KubernetesClientSet()
	if err != nil {
		return nil, err
	}
	d := driver.NewSecrets(currentReleases{dial.CoreV1().Secrets(ns)})
	d.Log = helmLogger
	cfg.Releases = storage.Init(d)
	oo, err := listReleases(cfg)
	if err != nil {
		return nil, err
	}
	h.versions, h.releases = versions, oo

	return oo, nil
}

// releaseVersions returns the resource versions of the current release secrets without fetching their content.
func releaseVersions(ctx context.Context, cfg *action.Configuration, ns string) (map[types.UID]string, error) {
	rc, err := cfg.RESTClientGetter.ToRESTConfig()
	if err != nil {
		return nil, err
	}
	clt, err := metadata.NewForConfig(rc)
	if err != nil {
		return nil, err
	}
	ll, err := clt.Resource(client.SecGVR.GVR()).Namespace(ns).List(ctx, metav1.ListOptions{LabelSelector: currentReleaseSel})
	if err != nil {
		return nil, err
	}

	vv := make(map[types.UID]string, len(ll.Items))
	for i := range ll.Items {
		vv[ll.Items[i].UID] = ll.Items[i].ResourceVersion
	}

	return vv, nil
}

// currentReleases narrows down helm release listings to the current releases.
type currentReleases struct {
	corev1.SecretInterface
}

// List returns the current release secrets.
//
//nolint:gocritic
func (c currentReleases) List(ctx context.Context, opts metav1.ListOptions) (*v1.SecretList, error) {
	opts.LabelSelector = currentReleaseSel

	return c.SecretInterface.List(ctx, opts)
}

func listReleases(cfg *action.Configuration) ([]runtime.Object, error) {
	list := action.NewList(cfg)
	list.All = true
	list.SetStateMask()
	rr, err := list.Run()
	if err != nil {
		return nil, err
	}

	oo := make([]runtime.Object, 0, len(rr))
	for _, r := range rr {
		// Only hold on to what the view renders. Manifests, values and templates can add up to MBs per release.
		oo = append(oo, helm.ReleaseRes{Release: &release.Release{
			Name:      r.Name,
			Namespace: r.Namespace,
			Version:   r.Version,
			Info:      r.Info,
			Chart:     &chart.Chart{Metadata: r.Chart.Metadata},
		}})
	}

	return oo, nil
}

// Get returns a resource.
func (h *HelmChart) Get(_ context.Context, path string) (runtime.Object, error) {
	ns, n := client.Namespaced(path)
	cfg, err := ensureHelmConfig(h.Client().Config().Flags(), ns)
	if err != nil {
		return nil, err
	}
	resp, err := action.NewGet(cfg).Run(n)
	if err != nil {
		return nil, err
	}

	return helm.ReleaseRes{Release: resp}, nil
}

// GetValues returns values for a release
func (h *HelmChart) GetValues(path string, allValues bool) ([]byte, error) {
	ns, n := client.Namespaced(path)
	cfg, err := ensureHelmConfig(h.Client().Config().Flags(), ns)
	if err != nil {
		return nil, err
	}
	vals := action.NewGetValues(cfg)
	vals.AllValues = allValues
	resp, err := vals.Run(n)
	if err != nil {
		return nil, err
	}

	return data.WriteYAML(resp)
}

// Describe returns the chart notes.
func (h *HelmChart) Describe(path string) (string, error) {
	ns, n := client.Namespaced(path)
	cfg, err := ensureHelmConfig(h.Client().Config().Flags(), ns)
	if err != nil {
		return "", err
	}
	resp, err := action.NewGet(cfg).Run(n)
	if err != nil {
		return "", err
	}

	return resp.Info.Notes, nil
}

// ToYAML returns the chart manifest.
func (h *HelmChart) ToYAML(path string, _ bool) (string, error) {
	ns, n := client.Namespaced(path)
	cfg, err := ensureHelmConfig(h.Client().Config().Flags(), ns)
	if err != nil {
		return "", err
	}
	resp, err := action.NewGet(cfg).Run(n)
	if err != nil {
		return "", err
	}

	return resp.Manifest, nil
}

// Delete uninstall a HelmChart.
func (h *HelmChart) Delete(_ context.Context, path string, _ *metav1.DeletionPropagation, _ Grace) error {
	return h.Uninstall(path, false)
}

// Uninstall uninstalls a HelmChart.
func (h *HelmChart) Uninstall(path string, keepHist bool) error {
	ns, n := client.Namespaced(path)
	flags := h.Client().Config().Flags()
	cfg, err := ensureHelmConfig(flags, ns)
	if err != nil {
		return err
	}

	u := action.NewUninstall(cfg)
	u.KeepHistory = keepHist
	res, err := u.Run(n)
	if err != nil {
		return err
	}
	if res != nil && res.Info != "" {
		return fmt.Errorf("%s", res.Info)
	}

	return nil
}

// ensureHelmConfig return a new configuration.
func ensureHelmConfig(flags *genericclioptions.ConfigFlags, ns string) (*action.Configuration, error) {
	settings := &genericclioptions.ConfigFlags{
		Namespace:        &ns,
		Context:          flags.Context,
		BearerToken:      flags.BearerToken,
		APIServer:        flags.APIServer,
		CAFile:           flags.CAFile,
		KubeConfig:       flags.KubeConfig,
		Impersonate:      flags.Impersonate,
		Insecure:         flags.Insecure,
		TLSServerName:    flags.TLSServerName,
		ImpersonateGroup: flags.ImpersonateGroup,
		WrapConfigFn:     flags.WrapConfigFn,
	}
	cfg := new(action.Configuration)
	err := cfg.Init(settings, ns, os.Getenv("HELM_DRIVER"), helmLogger)

	return cfg, err
}

func helmLogger(fmat string, args ...any) {
	slog.Debug("Log",
		slogs.Log, fmt.Sprintf(fmat, args...),
		slogs.Subsys, "helm",
	)
}
