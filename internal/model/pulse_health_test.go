// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model_test

import (
	"testing"

	"github.com/derailed/k9s/internal/client"
	"github.com/derailed/k9s/internal/dao"
	"github.com/derailed/k9s/internal/model"
	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestResolvePulseGVRs(t *testing.T) {
	gg := model.ResolvePulseGVRs()
	assert.Contains(t, gg, client.IngGVR)
	assert.NotContains(t, gg, client.HttpRouteGVR)

	dao.MetaAccess.RegisterMeta(client.HttpRouteGVR.String(), &metav1.APIResource{Name: "httproutes", Namespaced: true, Kind: "HTTPRoute"})

	rr := model.ResolvePulseGVRs()
	assert.Len(t, rr, len(model.PulseGVRs))
	assert.Contains(t, rr, client.HttpRouteGVR)
	assert.NotContains(t, rr, client.IngGVR)
	assert.Contains(t, model.PulseGVRs, client.IngGVR)
}
