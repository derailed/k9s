// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

// Package stderr keeps third-party writes to the process stderr, such as the
// output of client-go exec credential plugins, from corrupting the terminal UI.
package stderr

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/derailed/k9s/internal/slogs"
)

const (
	maxLines    = 10
	maxLineLen  = 4096
	maxMsgLen   = 120
	syncTimeout = time.Second
	dedupeDelay = time.Minute
	syncMarker  = 0
)

var (
	stdMx sync.Mutex
	std   *guard

	ansiRX = regexp.MustCompile(`\x1b(?:\[[\x30-\x3f]*[\x20-\x2f]*[\x40-\x7e]|\][^\x07\x1b]*(?:\x07|\x1b\\)?|[\x20-\x2f]*[\x30-\x7e])`)
)

// guard sits between os.Stderr and the terminal. Output is passed through as is
// unless muted, in which case it is only logged and handed to onOut. Either way
// the most recent lines are kept around so they can be attached to errors.
type guard struct {
	out    io.Writer
	w      io.Writer
	wmx    sync.Mutex
	synced chan struct{}

	mx         sync.Mutex
	muted      bool
	onOut      func(string)
	annotating int
	held       []string
	last       string
	lastAt     time.Time
	partial    []byte
	lines      []string
	seq        int
}

func newGuard(r io.ReadCloser, w, out io.Writer) *guard {
	g := guard{out: out, w: w, synced: make(chan struct{}, 1)}
	go g.pump(r)

	return &g
}

func current() *guard {
	stdMx.Lock()
	defer stdMx.Unlock()

	return std
}

// Install swaps os.Stderr for a pipe guarded by a process wide guard.
// It must be called before any client-go exec authenticator is created since
// those capture os.Stderr once. The returned func restores the original stderr.
// Installing again while installed is a no-op.
func Install() (func(), error) {
	stdMx.Lock()
	defer stdMx.Unlock()

	if std != nil {
		return func() {}, nil
	}
	r, w, err := os.Pipe()
	if err != nil {
		return func() {}, err
	}
	orig := os.Stderr
	g := newGuard(r, w, orig)
	std, os.Stderr = g, w

	return func() {
		g.sync()
		stdMx.Lock()
		defer stdMx.Unlock()
		if std == g {
			std, os.Stderr = nil, orig
			_ = w.Close()
		}
	}, nil
}

// Terminal returns the stderr that child processes taking over the terminal should use.
func Terminal() *os.File {
	if g := current(); g != nil {
		if f, ok := g.out.(*os.File); ok {
			return f
		}
	}

	return os.Stderr
}

// Mute keeps stderr output from reaching the terminal, typically while the UI
// owns it, until unmute is called. The lines are handed to onOut instead, if
// set, skipping a line that repeats the previous one within a minute. Lines
// written while Annotate runs are held until it returns and dropped if it fails
// since its error carries them. onOut must not block.
func Mute(onOut func(msg string)) (unmute func()) {
	g := current()
	if g == nil {
		return func() {}
	}
	g.setMuted(true, onOut)

	return func() {
		g.sync()
		g.setMuted(false, nil)
	}
}

// Annotate runs fn and on failure prefixes its error with what got written to
// stderr meanwhile. Any stderr output written while fn runs is attributed to
// its error, including output from concurrent callers.
func Annotate(fn func() error) error {
	if g := current(); g != nil {
		return g.annotate(fn)
	}

	return fn()
}

func (g *guard) setMuted(b bool, onOut func(string)) {
	g.mx.Lock()
	defer g.mx.Unlock()

	g.muted, g.onOut = b, onOut
}

func (g *guard) annotate(fn func() error) error {
	g.mx.Lock()
	mark := g.seq
	g.annotating++
	g.mx.Unlock()

	err := fn()
	if err != nil {
		g.sync()
	}

	g.mx.Lock()
	g.annotating--
	var held []string
	if err != nil {
		g.held = nil
	} else if g.annotating == 0 {
		held, g.held = g.held, nil
	}
	n := min(g.seq-mark, len(g.lines))
	msg := tail(strings.TrimRight(strings.Join(g.lines[len(g.lines)-n:], " "), ":"))
	onOut := g.onOut
	g.mx.Unlock()

	if len(held) > 0 && onOut != nil {
		onOut(tail(strings.Join(held, " ")))
	}
	if err == nil || msg == "" {
		return err
	}

	return fmt.Errorf("%s: %w", msg, err)
}

// sync waits for the reader to catch up with everything written so far, since
// a plugin may have exited before its output got read off the pipe.
func (g *guard) sync() {
	g.wmx.Lock()
	defer g.wmx.Unlock()

	select {
	case <-g.synced:
	default:
	}
	if _, err := g.w.Write([]byte{syncMarker}); err != nil {
		return
	}
	select {
	case <-g.synced:
	case <-time.After(syncTimeout):
	}
}

func (g *guard) pump(r io.ReadCloser) {
	defer func() { _ = r.Close() }()

	buff := make([]byte, 4096)
	for {
		n, err := r.Read(buff)
		if n > 0 {
			g.process(buff[:n])
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				slog.Warn("Stderr guard read failed", slogs.Error, err)
			}
			return
		}
	}
}

func (g *guard) process(b []byte) {
	var (
		show   []string
		synced bool
	)
	g.mx.Lock()
	muted, onOut := g.muted, g.onOut
	for _, c := range b {
		if c != '\n' && c != syncMarker {
			g.partial = append(g.partial, c)
			if len(g.partial) < maxLineLen {
				continue
			}
		}
		if l := g.flushLocked(); l != "" {
			show = append(show, l)
		}
		synced = synced || c == syncMarker
	}
	g.mx.Unlock()

	if !muted {
		_, _ = g.out.Write(bytes.ReplaceAll(b, []byte{syncMarker}, nil))
	}
	if len(show) > 0 && onOut != nil {
		onOut(tail(strings.Join(show, " ")))
	}
	if synced {
		select {
		case g.synced <- struct{}{}:
		default:
		}
	}
}

// flushLocked records the pending line and returns it when it should be shown now.
func (g *guard) flushLocked() string {
	l := clean(string(g.partial))
	g.partial = g.partial[:0]
	if l == "" {
		return ""
	}
	slog.Warn("Stderr output", slogs.Subsys, "stderr", slogs.Line, l)
	g.seq++
	g.lines = append(g.lines, l)
	if len(g.lines) > maxLines {
		g.lines = g.lines[len(g.lines)-maxLines:]
	}
	if !g.muted || g.onOut == nil {
		return ""
	}
	now := time.Now()
	dup := l == g.last && now.Sub(g.lastAt) < dedupeDelay
	g.last, g.lastAt = l, now
	if dup {
		return ""
	}
	if g.annotating > 0 {
		g.held = append(g.held, l)
		return ""
	}

	return l
}

// clean strips terminal escapes and control characters and keeps only what a
// carriage return would have left visible.
func clean(s string) string {
	s = strings.TrimRight(ansiRX.ReplaceAllString(s, ""), "\r")
	if i := strings.LastIndexByte(s, '\r'); i >= 0 {
		s = s[i+1:]
	}

	return strings.TrimSpace(strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return -1
		default:
			return r
		}
	}, s))
}

func tail(s string) string {
	if r := []rune(s); len(r) > maxMsgLen {
		return "…" + string(r[len(r)-maxMsgLen+1:])
	}

	return s
}
