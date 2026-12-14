// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/derailed/k9s/internal/client"
	"github.com/derailed/k9s/internal/config/data"
	"github.com/derailed/k9s/internal/dao"
	"github.com/derailed/k9s/internal/slogs"
	"github.com/derailed/k9s/internal/ui"
	"github.com/derailed/tcell/v2"
	"k8s.io/apimachinery/pkg/labels"
)

// Secret presents a secret viewer.
type Secret struct {
	ResourceViewer
}

// NewSecret returns a new viewer.
func NewSecret(gvr *client.GVR) ResourceViewer {
	s := Secret{
		ResourceViewer: NewOwnerExtender(NewBrowser(gvr)),
	}
	s.AddBindKeysFn(s.bindKeys)

	return &s
}

func (s *Secret) bindKeys(aa *ui.KeyActions) {
	aa.Bulk(ui.KeyMap{
		ui.KeyX: ui.NewKeyAction("Decode", s.decodeCmd, true),
		ui.KeyU: ui.NewKeyAction("UsedBy", s.refCmd, true),
	})
	if !s.App().Config.IsReadOnly() {
		aa.Bulk(ui.KeyMap{
			ui.KeyE: ui.NewKeyActionWithOpts("Edit Decoded", s.editDecodedCmd,
				ui.ActionOpts{Visible: true, Dangerous: true}),
			ui.KeyShiftE: ui.NewKeyActionWithOpts("Edit Raw", s.editRawCmd,
				ui.ActionOpts{Visible: true, Dangerous: true}),
		})
	}
}

func (s *Secret) refCmd(evt *tcell.EventKey) *tcell.EventKey {
	return scanRefs(evt, s.App(), s.GetTable(), client.SecGVR)
}

func (s *Secret) editRawCmd(evt *tcell.EventKey) *tcell.EventKey {
	path := s.GetTable().GetSelectedItem()
	if path == "" {
		return evt
	}

	s.Stop()
	defer s.Start()
	if err := editRes(s.App(), s.GVR(), path); err != nil {
		s.App().Flash().Err(err)
	}

	return nil
}

func (s *Secret) editDecodedCmd(evt *tcell.EventKey) *tcell.EventKey {
	path := s.GetTable().GetSelectedItem()
	if path == "" {
		return evt
	}

	s.Stop()
	defer s.Start()
	if err := editDecodedSecret(s.App(), path); err != nil {
		s.App().Flash().Err(err)
	}

	return nil
}

func editDecodedSecret(app *App, path string) error {
	ns, n := client.Namespaced(path)
	if n == "" {
		return fmt.Errorf("missing resource name in path %q", path)
	}
	if client.IsClusterScoped(ns) {
		ns = client.BlankNamespace
	}

	ok, err := app.Conn().CanI(ns, client.SecGVR, n, client.UpdateAccess)
	if err != nil {
		return fmt.Errorf("current user can't edit secret %s: %w", path, err)
	}
	if !ok {
		return fmt.Errorf("current user can't edit secret %s", path)
	}

	var sec dao.Secret
	sec.Init(app.factory, client.SecGVR)

	original, err := sec.GetEditableYAML(path)
	if err != nil {
		return fmt.Errorf("failed to get secret: %w", err)
	}
	openedRV, err := dao.OpenedResourceVersion(original)
	if err != nil {
		return err
	}

	tmpFile, err := os.CreateTemp("", "k9s-secret-*.yaml")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	keepFile := false
	defer func() {
		if keepFile {
			return
		}
		if e := os.Remove(tmpFile.Name()); e != nil {
			slog.Debug("Failed to remove temp file", slogs.Error, e)
		}
	}()
	if e := tmpFile.Close(); e != nil {
		return fmt.Errorf("failed to close temp file: %w", e)
	}

	buf := original
	for {
		if e := os.WriteFile(tmpFile.Name(), buf, 0600); e != nil {
			return fmt.Errorf("failed to write temp file: %w", e)
		}
		if !edit(app, &shellOpts{clear: true, args: []string{tmpFile.Name()}}) {
			if !bytes.Equal(buf, original) {
				keepFile = true
				slog.Info("decoded secret edit kept", "path", tmpFile.Name())
			}
			return fmt.Errorf("editor command failed")
		}

		edited, e := os.ReadFile(tmpFile.Name())
		if e != nil {
			return fmt.Errorf("failed to read edited file: %w", e)
		}
		if bytes.Equal(buf, edited) {
			if bytes.Equal(buf, original) {
				app.Flash().Info("Edit canceled, no changes made")
				return nil
			}
			keepFile = true
			slog.Info("decoded secret edit kept", "path", tmpFile.Name())
			app.Flash().Errf("Save failed. The kept file path is in the editor comment")
			return nil
		}

		payload := stripSecretEditError(edited)
		if bytes.Equal(payload, original) {
			app.Flash().Info("Edit canceled, no changes made")
			return nil
		}
		if e := sec.UpdateFromEditedYAML(path, openedRV, payload); e != nil {
			buf = annotateSecretEditError(payload, e, tmpFile.Name())
			continue
		}

		app.Flash().Infof("Secret %s updated successfully", path)
		return nil
	}
}

// secretEditErrLead is the first line of the comment block written when a
// decoded save fails. The flash bar is one row, so the error and the kept
// path are reopened in the editor instead.
const secretEditErrLead = "# k9s: the save failed. This file is kept."

func annotateSecretEditError(body []byte, saveErr error, path string) []byte {
	body = stripSecretEditError(body)
	var b strings.Builder
	b.WriteString(secretEditErrLead)
	b.WriteByte('\n')
	for _, line := range strings.Split(strings.TrimRight(saveErr.Error(), "\n"), "\n") {
		b.WriteString("# ")
		b.WriteString(strings.TrimRight(line, "\r"))
		b.WriteByte('\n')
	}
	b.WriteString("# ")
	b.WriteString(path)
	b.WriteString("\n#\n")
	b.Write(body)

	return []byte(b.String())
}

func stripSecretEditError(body []byte) []byte {
	lead := []byte(secretEditErrLead + "\n")
	if !bytes.HasPrefix(body, lead) {
		return body
	}
	rest := body[len(lead):]
	end := bytes.Index(rest, []byte("#\n"))
	if end < 0 {
		return body
	}

	return rest[end+2:]
}

func (s *Secret) decodeCmd(evt *tcell.EventKey) *tcell.EventKey {
	path := s.GetTable().GetSelectedItem()
	if path == "" {
		return evt
	}

	o, err := s.App().factory.Get(s.GVR(), path, true, labels.Everything())
	if err != nil {
		s.App().Flash().Err(err)
		return nil
	}

	mm, err := dao.ExtractSecrets(o)
	if err != nil {
		s.App().Flash().Err(err)
		return nil
	}

	raw, err := data.WriteYAML(mm)
	if err != nil {
		s.App().Flash().Errf("Error decoding secret %s", err)
		return nil
	}

	details := NewDetails(s.App(), "Secret Decoder", path, contentYAML, true).Update(string(raw))
	if err := s.App().inject(details, false); err != nil {
		s.App().Flash().Err(err)
	}

	return nil
}
