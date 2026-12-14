// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecretEditErrorCommentRoundTrip(t *testing.T) {
	body := []byte("# data is base64. stringData is plaintext.\napiVersion: v1\n#\nkind: Secret\n")
	path := "/var/folders/k9/k9s-secret-abc.yaml"
	saveErr := errors.New("stringData.PORT must be a string\nsecond line")

	annotated := annotateSecretEditError(body, saveErr, path)

	assert.True(t, bytes.HasPrefix(annotated, []byte(secretEditErrLead+"\n")))
	assert.Contains(t, string(annotated), "# stringData.PORT must be a string\n")
	assert.Contains(t, string(annotated), "# second line\n")
	assert.Contains(t, string(annotated), "# "+path+"\n#\n")
	assert.Equal(t, body, stripSecretEditError(annotated))
	assert.Equal(t, 1, bytes.Count(annotateSecretEditError(annotated, saveErr, path), []byte(secretEditErrLead)))
	assert.Equal(t, body, stripSecretEditError(body))
}

func TestSecretEditErrorCommentIgnoresUnmarkedBuffer(t *testing.T) {
	body := []byte("kind: Secret\n")
	require.Equal(t, body, stripSecretEditError(body))
}
