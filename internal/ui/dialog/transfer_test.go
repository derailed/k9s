// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dialog

import (
	"testing"

	"github.com/derailed/k9s/internal/config"
	"github.com/derailed/k9s/internal/ui"
	"github.com/derailed/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddContainerFieldDropDown(t *testing.T) {
	f := tview.NewForm()
	args := TransferArgs{}

	addContainerField(f, new(config.Dialog), &args, []string{"c1", "c2", "c3"})

	item := f.GetFormItemByLabel("Container:")
	require.NotNil(t, item)
	dd, ok := item.(*tview.DropDown)
	require.True(t, ok, "Container field must be a DropDown when containers are available")

	assert.Equal(t, "c1", args.CO)

	dd.SetCurrentOption(1)
	assert.Equal(t, "c2", args.CO)

	dd.SetCurrentOption(2)
	assert.Equal(t, "c3", args.CO)
}

func TestAddContainerFieldInputFallback(t *testing.T) {
	f := tview.NewForm()
	args := TransferArgs{}

	addContainerField(f, new(config.Dialog), &args, nil)

	item := f.GetFormItemByLabel("Container:")
	require.NotNil(t, item)
	_, ok := item.(*tview.InputField)
	assert.True(t, ok, "Container field must fall back to an InputField without containers")
}

func TestTransferDialogRenders(t *testing.T) {
	p := ui.NewPages()

	opts := TransferDialogOpts{
		Title:      "Transfer",
		Containers: []string{"c1", "c2"},
		Message:    "Download Files",
		Pod:        "ns1/p1:",
		Retries:    3,
		Ack:        func(TransferArgs) bool { return true },
		Cancel:     func() {},
	}
	ShowUploads(new(config.Dialog), p, &opts)

	modal := p.GetPrimitive(confirmKey).(*tview.ModalForm)
	require.NotNil(t, modal)

	dismissConfirm(p)
	assert.Nil(t, p.GetPrimitive(confirmKey))
}
