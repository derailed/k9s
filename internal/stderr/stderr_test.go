// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package stderr

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestGuard(t *testing.T) (*guard, *os.File, *bytes.Buffer) {
	t.Helper()

	r, w, err := os.Pipe()
	require.NoError(t, err)
	t.Cleanup(func() { _ = w.Close() })
	out := new(bytes.Buffer)

	return newGuard(r, w, out), w, out
}

// installTo installs the guard on top of a file standing in for the terminal.
func installTo(t *testing.T) (restore func(), term *os.File) {
	t.Helper()

	orig := os.Stderr
	term, err := os.Create(filepath.Join(t.TempDir(), "term"))
	require.NoError(t, err)
	os.Stderr = term
	restore, err = Install()
	require.NoError(t, err)
	t.Cleanup(func() {
		restore()
		os.Stderr = orig
		_ = term.Close()
	})

	return restore, term
}

func readFile(t *testing.T, f *os.File) string {
	t.Helper()

	b, err := os.ReadFile(f.Name())
	require.NoError(t, err)

	return string(b)
}

func TestGuardPassThrough(t *testing.T) {
	g, w, out := newTestGuard(t)

	err := g.annotate(func() error {
		_, _ = w.WriteString("Enter code: ")
		return errors.New("boom")
	})

	assert.Equal(t, "Enter code: ", out.String())
	require.EqualError(t, err, "Enter code: boom")
}

func TestGuardAnnotate(t *testing.T) {
	long := "fake-plugin: " + strings.Repeat("x", 2*maxMsgLen) + " END"

	uu := map[string]struct {
		before, during string
		err            error
		e              string
	}{
		"no-error": {
			during: "fake-plugin: warning\n",
		},
		"no-output": {
			err: errors.New("boom"),
			e:   "boom",
		},
		"multi-lines": {
			during: "fake-plugin: line one\n\n  fake-plugin: line two  \r\n",
			err:    errors.New("boom"),
			e:      "fake-plugin: line one fake-plugin: line two: boom",
		},
		"skip-older": {
			before: "fake-plugin: stale\n",
			during: "fake-plugin: fresh\n",
			err:    errors.New("boom"),
			e:      "fake-plugin: fresh: boom",
		},
		"keeps-tail": {
			during: long + "\n",
			err:    errors.New("boom"),
			e:      "…" + long[len(long)-maxMsgLen+1:] + ": boom",
		},
		"trailing-colon": {
			during: "fake-plugin: Enter code:",
			err:    errors.New("boom"),
			e:      "fake-plugin: Enter code: boom",
		},
		"sanitized": {
			during: "\x1b[31mfake-plugin: denied\x1b[0m\n",
			err:    errors.New("boom"),
			e:      "fake-plugin: denied: boom",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			g, w, _ := newTestGuard(t)
			g.setMuted(true, nil)
			if u.before != "" {
				_, _ = w.WriteString(u.before)
				g.sync()
			}

			err := g.annotate(func() error {
				_, _ = w.WriteString(u.during)
				return u.err
			})
			if u.e == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, u.e)
			assert.ErrorIs(t, err, u.err)
		})
	}
}

func TestGuardKeepsRecentLines(t *testing.T) {
	g, w, _ := newTestGuard(t)
	g.setMuted(true, nil)

	err := g.annotate(func() error {
		_, _ = w.WriteString(strings.Repeat("fake-plugin: noise\n", 3*maxLines) + "fake-plugin: last\n")
		return errors.New("boom")
	})

	require.Error(t, err)
	assert.True(t, strings.HasSuffix(err.Error(), "fake-plugin: last: boom"))
	assert.Len(t, g.lines, maxLines)
}

func TestClean(t *testing.T) {
	uu := map[string]struct {
		i, e string
	}{
		"plain":      {i: "fake-plugin: hello", e: "fake-plugin: hello"},
		"sgr":        {i: "\x1b[1;31mfake-plugin RED\x1b[0m done", e: "fake-plugin RED done"},
		"erase-line": {i: "\x1b[2K\x1b[1Gfake-plugin: ok", e: "fake-plugin: ok"},
		"osc-title":  {i: "\x1b]0;fake title\x07fake-plugin: ok", e: "fake-plugin: ok"},
		"osc-st":     {i: "\x1b]8;;https://fake.invalid\x1b\\link\x1b]8;;\x1b\\", e: "link"},
		"charset":    {i: "\x1b(Bfake-plugin: ok", e: "fake-plugin: ok"},
		"spinner":    {i: "fake-plugin: waiting |\rfake-plugin: waiting /\rfake-plugin: done", e: "fake-plugin: done"},
		"crlf":       {i: "fake-plugin: windows\r", e: "fake-plugin: windows"},
		"controls":   {i: "fake\a-plugin\b:\x00\x7f ok\tnow", e: "fake-plugin: ok now"},
		"tview-tags": {i: "[red::]fake-plugin [::b]bold[-]", e: "[red::]fake-plugin [::b]bold[-]"},
		"blank":      {i: " \x1b[0m \r", e: ""},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, clean(u.i))
		})
	}
}

func TestTail(t *testing.T) {
	short := strings.Repeat("é", maxMsgLen)
	assert.Equal(t, short, tail(short))

	long := strings.Repeat("é", maxMsgLen) + "END"
	got := tail(long)
	assert.Len(t, []rune(got), maxMsgLen)
	assert.True(t, strings.HasPrefix(got, "…"))
	assert.True(t, strings.HasSuffix(got, "éEND"))
}

func TestGuardOnOut(t *testing.T) {
	g, w, out := newTestGuard(t)
	var msgs []string
	g.setMuted(true, func(m string) { msgs = append(msgs, m) })

	write := func(s string) {
		_, _ = w.WriteString(s)
		g.sync()
	}
	write("fake-plugin: open https://fake.invalid\nfake-plugin: enter code FAKE-1234\n")
	write("fake-plugin: token expires soon\n")
	write("fake-plugin: token expires soon\n")
	write("\x1b[33mfake-plugin: token expires soon\x1b[0m\r\n")
	write("fake-plugin: other\n")
	write("fake-plugin: token expires soon\n")
	g.mx.Lock()
	g.lastAt = time.Now().Add(-dedupeDelay)
	g.mx.Unlock()
	write("fake-plugin: token expires soon\n")
	write(strings.Repeat("y", 3*maxMsgLen) + " END\n")

	assert.Equal(t, []string{
		"fake-plugin: open https://fake.invalid fake-plugin: enter code FAKE-1234",
		"fake-plugin: token expires soon",
		"fake-plugin: other",
		"fake-plugin: token expires soon",
		"fake-plugin: token expires soon",
		"…" + strings.Repeat("y", maxMsgLen-5) + " END",
	}, msgs)
	assert.Empty(t, out.String())

	g.setMuted(false, nil)
	write("fake-plugin: unmuted\n")
	assert.Len(t, msgs, 6)
	assert.Equal(t, "fake-plugin: unmuted\n", out.String())
}

func TestGuardOnOutAnnotate(t *testing.T) {
	g, w, _ := newTestGuard(t)
	var msgs []string
	g.setMuted(true, func(m string) { msgs = append(msgs, m) })

	err := g.annotate(func() error {
		_, _ = w.WriteString("fake-plugin: login expired\n")
		g.sync()
		return errors.New("boom")
	})
	require.EqualError(t, err, "fake-plugin: login expired: boom")
	assert.Empty(t, msgs, "lines carried by the error must not be shown again")

	_, _ = w.WriteString("fake-plugin: login expired\n")
	g.sync()
	assert.Empty(t, msgs, "a repeat of a line carried by the error is a dup")

	err = g.annotate(func() error {
		_, _ = w.WriteString("fake-plugin: token expires soon\n")
		g.sync()
		assert.Empty(t, msgs, "lines are held while annotating")
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"fake-plugin: token expires soon"}, msgs)
}

func TestGuardReaderExits(t *testing.T) {
	r, w, err := os.Pipe()
	require.NoError(t, err)
	newGuard(r, w, io.Discard)

	require.NoError(t, w.Close())
	assert.Eventually(t, func() bool {
		_, err := r.Read(make([]byte, 1))
		return errors.Is(err, os.ErrClosed)
	}, time.Second, 10*time.Millisecond)
}

func TestInstall(t *testing.T) {
	_, term := installTo(t)

	assert.NotSame(t, term, os.Stderr)
	assert.Same(t, term, Terminal())

	t.Cleanup(Mute(nil))
	err := Annotate(func() error {
		_, _ = os.Stderr.WriteString("fake-plugin: login expired\n")
		return errors.New("boom")
	})
	require.EqualError(t, err, "fake-plugin: login expired: boom")
	assert.Empty(t, readFile(t, term))
}

func TestInstallTwice(t *testing.T) {
	restore, term := installTo(t)
	guarded := os.Stderr

	again, err := Install()
	require.NoError(t, err)
	assert.Same(t, guarded, os.Stderr)
	again()
	assert.Same(t, guarded, os.Stderr)

	restore()
	assert.Same(t, term, os.Stderr)
}

func TestRestore(t *testing.T) {
	restore, term := installTo(t)
	guarded := os.Stderr

	_, _ = guarded.WriteString("fake-plugin: last words\n")
	restore()
	assert.Equal(t, "fake-plugin: last words\n", readFile(t, term), "restore must drain the pipe")

	assert.Same(t, term, os.Stderr)
	assert.Same(t, term, Terminal())
	_, err := guarded.WriteString("x")
	require.Error(t, err, "the pipe must be closed")

	Mute(nil)()
	require.EqualError(t, Annotate(func() error { return errors.New("boom") }), "boom")
	restore()
	assert.Same(t, term, os.Stderr)

	restore, err = Install()
	require.NoError(t, err)
	assert.NotSame(t, term, os.Stderr)
	restore()
	assert.Same(t, term, os.Stderr)
}

func TestUnmuteDrains(t *testing.T) {
	restore, term := installTo(t)

	var msgs []string
	unmute := Mute(func(m string) { msgs = append(msgs, m) })
	_, _ = os.Stderr.WriteString("fake-plugin: while muted\n")
	unmute()
	_, _ = os.Stderr.WriteString("fake-plugin: after\n")
	restore()

	assert.Equal(t, []string{"fake-plugin: while muted"}, msgs)
	assert.Equal(t, "fake-plugin: after\n", readFile(t, term), "muted output must not reach the terminal late")
}
