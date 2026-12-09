// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package utils

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadFile(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []byte
	}{
		{"empty", "", nil},
		{"single line", "abc", []byte("abc")},
		{"lines joined without newline", "abc\ndef\n", []byte("abcdef")},
		{"crlf stripped", "abc\r\ndef\r\n", []byte("abcdef")},
		{"blank lines skipped", "a\n\n\nb", []byte("ab")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "in.txt")
			require.NoError(t, os.WriteFile(path, []byte(tc.content), 0o600))
			f, err := os.Open(path)
			require.NoError(t, err)
			defer f.Close()

			require.Equal(t, tc.want, ReadFile(f))
		})
	}
}

func TestReadFile_LongLine(t *testing.T) {
	line := strings.Repeat("a", 200*1024)
	path := filepath.Join(t.TempDir(), "in.txt")
	require.NoError(t, os.WriteFile(path, []byte(line+"\n"+line+"\n"), 0o600))
	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close()

	require.Equal(t, []byte(line+line), ReadFile(f))
}

func TestReadFile_ClosedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "in.txt")
	require.NoError(t, os.WriteFile(path, []byte("abc"), 0o600))
	f, err := os.Open(path)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	require.Empty(t, ReadFile(f))
}

func TestIsVariableLength(t *testing.T) {
	withHeader := func(id string, size int) []byte {
		b := bytes.Repeat([]byte("0"), size)
		copy(b[8:], id)
		return b
	}
	tests := []struct {
		name string
		data []byte
		want bool
	}{
		{"nil", nil, false},
		{"too short", withHeader("HEADER", 15), false},
		{"minimum length uppercase", withHeader("HEADER", 16), true},
		{"lowercase", withHeader("header", 16), true},
		{"mixed case", withHeader("HeAdEr", 16), true},
		{"other identifier", withHeader("TRAILE", 16), false},
		{"header at wrong offset", append([]byte("HEADER"), bytes.Repeat([]byte("0"), 20)...), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, IsVariableLength(tc.data))
		})
	}
}

func TestIsPacked(t *testing.T) {
	buf := func(zeroAt ...int) []byte {
		b := bytes.Repeat([]byte("1"), 8)
		for _, i := range zeroAt {
			b[i] = 0x00
		}
		return b
	}
	tests := []struct {
		name string
		buf  []byte
		want bool
	}{
		{"fixed packed", buf(2, 3), true},
		{"variable packed", buf(6, 7), true},
		{"both", buf(2, 3, 6, 7), true},
		{"only one fixed byte", buf(2), false},
		{"only one variable byte", buf(7), false},
		{"character", buf(), false},
		{"nil", nil, false},
		{"empty", []byte{}, false},
		{"three bytes", []byte{1, 1, 0}, false},
		{"four bytes fixed packed", []byte{1, 1, 0, 0}, true},
		{"four bytes character", []byte{1, 1, 1, 1}, false},
		{"seven bytes", []byte{1, 1, 1, 1, 1, 1, 0}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, IsPacked(tc.buf))
		})
	}
}

func TestIsMetroFile(t *testing.T) {
	build := func(size, offset int, id string) []byte {
		b := bytes.Repeat([]byte("0"), size)
		copy(b[offset:], id)
		return b
	}
	tests := []struct {
		name string
		buf  []byte
		want bool
	}{
		{"nil", nil, false},
		{"too short", build(packedRecordLength-1, 4, headerIdentifier), false},
		{"fixed header at 4", build(packedRecordLength, 4, headerIdentifier), true},
		{"variable header at 8", build(packedRecordLength, 8, headerIdentifier), true},
		{"longer buffer", build(packedRecordLength+100, 8, headerIdentifier), true},
		{"no header", build(packedRecordLength, 4, "TRAILE"), false},
		{"lowercase header is not accepted", build(packedRecordLength, 4, strings.ToLower(headerIdentifier)), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, IsMetroFile(tc.buf))
		})
	}
}
