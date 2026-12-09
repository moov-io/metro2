// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package utils

import (
	"bufio"
	"os"
	"strings"
)

const maxLineSize = 1 << 30

// File Read
func ReadFile(f *os.File) []byte {
	scanner := bufio.NewScanner(f)
	scanner.Buffer(nil, maxLineSize)
	scanner.Split(bufio.ScanLines)
	var raw []byte
	for scanner.Scan() {
		raw = append(raw, scanner.Bytes()...)
	}

	return raw
}

// Variable block check
func IsVariableLength(data []byte) bool {

	// Checking header record identifier
	if len(data) > 15 && strings.ToUpper(string(data[8:14])) == "HEADER" {
		return true
	}

	return false
}

// IsPacked packed format check
func IsPacked(buf []byte) bool {

	// fix packed format
	if len(buf) >= 4 && buf[2] == 0x00 && buf[3] == 0x00 {
		return true
	}

	// variable packed format
	if len(buf) >= 8 && buf[6] == 0x00 && buf[7] == 0x00 {
		return true
	}

	return false
}

// Metro file check
func IsMetroFile(buf []byte) bool {
	if len(buf) < packedRecordLength {
		return false
	}
	if string(buf[4:10]) == headerIdentifier || string(buf[8:14]) == headerIdentifier {
		return true
	}
	return false
}
