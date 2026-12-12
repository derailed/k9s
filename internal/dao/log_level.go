// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"bytes"
)

// LogLevel represents the detected severity of a log line.
type LogLevel int

const (
	// LogLevelOther is any line without a recognized error, warning or debug marker.
	LogLevelOther LogLevel = iota
	// LogLevelDebug covers debug and trace lines.
	LogLevelDebug
	// LogLevelWarn covers warning lines.
	LogLevelWarn
	// LogLevelError covers error, fatal, critical and panic lines.
	LogLevelError
)

// LogLevelColors holds the colors used to tint log lines by severity.
// An empty color leaves lines of that level untinted.
type LogLevelColors struct {
	Error, Warn, Debug string
}

func (c *LogLevelColors) colorFor(l LogLevel) string {
	var col string
	switch l {
	case LogLevelError:
		col = c.Error
	case LogLevelWarn:
		col = c.Warn
	case LogLevelDebug:
		col = c.Debug
	}
	if col == "-" {
		return "" // tview's "default color" marker: nothing to tint
	}

	return col
}

// DetectLogLevel guesses the severity of a log line body (without the
// leading k8s timestamp). It recognizes, in order:
//   - JSON fields "level", "lvl" or "severity" with a string value, or a
//     pino/bunyan numeric value (10/20 debug, 40 warn, 50/60 error);
//   - klog headers such as "E0627 12:00:00.000000 ...";
//   - textual markers such as " error", "level=warn" or "\tdebug".
func DetectLogLevel(line []byte) LogLevel {
	if bytes.IndexByte(line, '{') >= 0 {
		for _, key := range jsonLevelKeys {
			if lvl, ok := jsonFieldLevel(line, key); ok {
				return lvl
			}
		}
	}
	switch {
	case isKlogHeader(line, 'e'), isKlogHeader(line, 'f'):
		return LogLevelError
	case isKlogHeader(line, 'w'):
		return LogLevelWarn
	}

	return textLevel(line)
}

var jsonLevelKeys = [][]byte{[]byte(`"level"`), []byte(`"lvl"`), []byte(`"severity"`)}

// parseLevelName maps a level name to a severity by prefix, case-insensitively.
func parseLevelName(s []byte) LogLevel {
	switch {
	case hasPrefixFold(s, "err"), hasPrefixFold(s, "fatal"),
		hasPrefixFold(s, "crit"), hasPrefixFold(s, "panic"):
		return LogLevelError
	case hasPrefixFold(s, "warn"):
		return LogLevelWarn
	case hasPrefixFold(s, "debug"), hasPrefixFold(s, "trace"):
		return LogLevelDebug
	default:
		return LogLevelOther
	}
}

func numericLevel(n int) (LogLevel, bool) {
	switch n {
	case 10, 20:
		return LogLevelDebug, true
	case 30:
		return LogLevelOther, true
	case 40:
		return LogLevelWarn, true
	case 50, 60:
		return LogLevelError, true
	default:
		return LogLevelOther, false
	}
}

// jsonFieldLevel scans for `"key": "value"` or `"key": <number>` without
// fully parsing the line, so it also works on truncated or prefixed JSON.
func jsonFieldLevel(line, key []byte) (LogLevel, bool) {
	for offset := 0; offset+len(key) <= len(line); {
		rel := indexFold(line[offset:], key)
		if rel < 0 {
			return LogLevelOther, false
		}
		rest := bytes.TrimLeft(line[offset+rel+len(key):], " \t")
		offset += rel + len(key)
		if len(rest) == 0 || rest[0] != ':' {
			continue
		}
		rest = bytes.TrimLeft(rest[1:], " \t")
		if len(rest) > 0 && rest[0] == '"' {
			end := bytes.IndexByte(rest[1:], '"')
			if end < 0 {
				return LogLevelOther, false
			}
			return parseLevelName(rest[1 : 1+end]), true
		}
		n, end := 0, 0
		for end < len(rest) && end < 3 && rest[end] >= '0' && rest[end] <= '9' {
			n = n*10 + int(rest[end]-'0')
			end++
		}
		if end == 0 {
			continue
		}
		if end < len(rest) && !bytes.ContainsRune([]byte(",} \t\r\n"), rune(rest[end])) {
			continue
		}
		if lvl, ok := numericLevel(n); ok {
			return lvl, true
		}
	}

	return LogLevelOther, false
}

// isKlogHeader checks for a klog header: level letter, MMDD, space, HH:MM:SS.
func isKlogHeader(b []byte, level byte) bool {
	if len(b) < 14 || (b[0]|0x20) != level {
		return false
	}
	field := func(i, lo, hi int) bool {
		if b[i] < '0' || b[i] > '9' || b[i+1] < '0' || b[i+1] > '9' {
			return false
		}
		v := int(b[i]-'0')*10 + int(b[i+1]-'0')
		return v >= lo && v <= hi
	}

	return field(1, 1, 12) && field(3, 1, 31) && b[5] == ' ' &&
		field(6, 0, 23) && b[8] == ':' && field(9, 0, 59) && b[11] == ':' && field(12, 0, 59)
}

var textLevelMarkers = []struct {
	marker []byte
	level  LogLevel
}{
	{[]byte(" error"), LogLevelError},
	{[]byte("\terror"), LogLevelError},
	{[]byte("zerror"), LogLevelError},
	{[]byte("level=error"), LogLevelError},
	{[]byte(" fatal"), LogLevelError},
	{[]byte("zfatal"), LogLevelError},
	{[]byte(" panic"), LogLevelError},
	{[]byte(" warn"), LogLevelWarn},
	{[]byte("\twarn"), LogLevelWarn},
	{[]byte("zwarn"), LogLevelWarn},
	{[]byte("level=warn"), LogLevelWarn},
	{[]byte(" debug"), LogLevelDebug},
	{[]byte("\tdebug"), LogLevelDebug},
	{[]byte("zdebug"), LogLevelDebug},
	{[]byte(" trace"), LogLevelDebug},
	{[]byte("ztrace"), LogLevelDebug},
	{[]byte("level=debug"), LogLevelDebug},
}

// textLevel returns the level of the leftmost textual marker, preferring the
// earlier marker in the table on ties.
func textLevel(line []byte) LogLevel {
	// Positions are measured as if the line had a leading space, so a marker
	// like " error" also matches "ERROR ..." at the very start (position 0),
	// without copying the line.
	best, level := -1, LogLevelOther
	for _, m := range textLevelMarkers {
		pos := -1
		if m.marker[0] == ' ' && hasPrefixFold(line, string(m.marker[1:])) {
			pos = 0
		} else if i := indexFold(line, m.marker); i >= 0 {
			pos = i + 1
		}
		if pos >= 0 && (best < 0 || pos < best) {
			best, level = pos, m.level
		}
	}

	return level
}

func hasPrefixFold(s []byte, prefix string) bool {
	return len(s) >= len(prefix) && bytes.EqualFold(s[:len(prefix)], []byte(prefix))
}

// indexFold is an ASCII case-insensitive bytes.Index for lowercase needles.
func indexFold(s, needle []byte) int {
	n := len(needle)
	for i := 0; i+n <= len(s); i++ {
		match := true
		for j := range n {
			c := s[i+j]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			if c != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}

	return -1
}
