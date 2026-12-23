// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package file

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"

	"encoding/binary"
	"encoding/json"

	"github.com/moov-io/base/log"
	"github.com/moov-io/metro2/pkg/lib"
	"github.com/moov-io/metro2/pkg/utils"
)

// General file interface
type File interface {
	GetType() string
	SetType(string) error
	SetRecord(lib.Record) error
	AddDataRecord(lib.Record) error
	GetRecord(string) (lib.Record, error)
	GetDataRecords() []lib.Record
	GeneratorTrailer() (lib.Record, error)

	Parse(record []byte, isVariableLength bool) error
	Bytes() []byte
	String(newline bool) string
	ConcurrentString(newline bool, goroutines int) string
	Validate() error
}

type headerInformation struct {
	BlockDescriptorWord  int    `json:"blockDescriptorWord"`
	RecordDescriptorWord int    `json:"recordDescriptorWord"`
	RecordIdentifier     string `json:"recordIdentifier"`
}

type dummyFile struct {
	Header *headerInformation `json:"header"`
}

// NewFile constructs a file template.
func NewFile(format string) (File, error) {
	switch format {
	case utils.CharacterFileFormat:
		return &fileInstance{
			logger:  log.NewDefaultLogger(),
			format:  utils.CharacterFileFormat,
			Header:  lib.NewHeaderRecord(),
			Trailer: lib.NewTrailerRecord(),
		}, nil
	case utils.PackedFileFormat:
		return &fileInstance{
			logger:  log.NewDefaultLogger(),
			format:  utils.PackedFileFormat,
			Header:  lib.NewPackedHeaderRecord(),
			Trailer: lib.NewPackedTrailerRecord(),
		}, nil
	}
	return nil, utils.NewErrInvalidSegment(format)
}

// NewFileFromReader attempts to parse raw metro2 file or json file
func NewFileFromReader(r io.Reader) (File, error) {
	if r == nil {
		return nil, errors.New("invalid file reader")
	}

	// Take a peek and see if we encounter '{' (would imply the contents is JSON)
	preview := make([]byte, 1024)
	n, err := io.ReadFull(r, preview)
	switch {
	case err == io.ErrUnexpectedEOF:
		preview = preview[:n]
		r = bytes.NewReader(preview)
	case err != nil:
		return nil, err
	default:
		r = io.MultiReader(bytes.NewReader(preview), r)
	}

	// JSON contents start with '{' after any leading whitespace. A Metro2 file starts with
	// its header record and can contain '{' later on, in alphanumeric fields or in the
	// binary numbers and dates of the packed format.
	trimmed := bytes.TrimLeft(preview, " \t\r\n")
	isJSON := len(trimmed) > 0 && trimmed[0] == '{'

	// Decode contents as Metro2 formatting when it's not JSON
	if !isJSON {
		return NewReader(r).Read()
	}

	// Determine the file format
	var buf bytes.Buffer
	r = io.TeeReader(r, &buf)

	var dummy dummyFile
	err = json.NewDecoder(r).Decode(&dummy)
	if err != nil {
		return nil, fmt.Errorf("reading header: %w", err)
	}

	fileFormat := utils.CharacterFileFormat
	if dummy.Header != nil {
		if dummy.Header.RecordDescriptorWord == lib.UnpackedRecordLength {
			fileFormat = utils.CharacterFileFormat
		} else if dummy.Header.BlockDescriptorWord > 0 {
			fileFormat = utils.PackedFileFormat
		}
	}

	// Decode the file as JSON now
	f, err := NewFile(fileFormat)
	if err != nil {
		return nil, err
	}

	r = io.MultiReader(&buf, r)
	err = json.NewDecoder(r).Decode(f)
	if err != nil {
		return f, fmt.Errorf("reading file: %w", err)
	}
	return f, nil
}

// CreateFile attempts to parse raw metro2 or json
func CreateFile(buf []byte) (File, error) {
	r := bytes.NewReader(buf)
	return NewFileFromReader(r)
}

// Reader reads records from a metro2 encoded file.
type Reader struct {
	// r handles the IO.Reader sent to be parser.
	scanner *bufio.Scanner
	// file is metro2 file model being built as r is parsed.
	File File
	// line is the current line being parsed from the input r
	line []byte
}

// Read reads each record of the metro file
func (r *Reader) Read() (File, error) {
	f, ok := r.File.(*fileInstance)
	if !ok {
		return r.File, fmt.Errorf("unexpected File of %T", r.File)
	}

	f.Bases = []lib.Record{}
	var isVariableLength bool
	// read through the entire file
	if r.scanner.Scan() {
		r.line = r.scanner.Bytes()

		// getting file type
		if !utils.IsMetroFile(r.line) {
			return nil, utils.ErrInvalidMetroFile
		}

		fileFormat := utils.MessageMetroFormat
		if utils.IsPacked(r.line) {
			fileFormat = utils.PackedFileFormat
		}

		f.SetType(fileFormat)
		// only need to set it once based on header record
		isVariableLength = utils.IsVariableLength(r.line)
		// Header Record
		if _, err := f.Header.Parse(r.line, isVariableLength); err != nil {
			return nil, err
		}
	} else {
		return nil, utils.NewErrInvalidSegment("header")
	}

	failedParse := false
	for r.scanner.Scan() {
		r.line = r.scanner.Bytes()

		var base lib.Record
		if f.format == utils.PackedFileFormat {
			base = lib.NewPackedBaseSegment()
		} else {
			base = lib.NewBaseSegment()
		}

		_, err := base.Parse(r.line, isVariableLength)
		if err != nil {
			failedParse = true
			break
		}
		f.Bases = append(f.Bases, base)
	}

	if !failedParse {
		// read new line
		if r.scanner.Scan() {
			r.line = r.scanner.Bytes()
		} else {
			return nil, utils.NewErrInvalidSegment("trailer")
		}
	}

	_, err := f.Trailer.Parse(r.line, isVariableLength)
	if err != nil {
		return nil, err
	}

	return r.File, nil
}

// NewReader returns a new metro reader that reads from io reader.
func NewReader(r io.Reader) *Reader {
	f, _ := NewFile(utils.CharacterFileFormat)
	reader := &Reader{
		File:    f,
		scanner: bufio.NewScanner(r),
	}

	reader.scanner.Split(scanRecord)

	return reader
}

// scanRecord allows reader to split metro file by each record
func scanRecord(data []byte, atEOF bool) (advance int, token []byte, err error) {
	getStripedLength := func() (length int) {
		// Count every byte except for carriage returns and newlines
		for _, b := range data {
			switch b {
			case '\r', '\n':
				continue
			default:
				length += 1
			}
		}
		return length
	}

	// getStripedData collects the first size bytes that are not carriage returns or newlines and
	// returns how many bytes of data it consumed to get them. It makes a single pass over data, so
	// long runs of CR/LF bytes cost linear rather than quadratic time.
	getStripedData := func(size int) (int, []byte, error) {
		buffer := make([]byte, 0, size)
		for i, b := range data {
			if b == '\r' || b == '\n' {
				continue
			}
			buffer = append(buffer, b)
			if len(buffer) == size {
				return i + 1, buffer, nil
			}
		}
		return 0, nil, io.ErrNoProgress
	}

	length := getStripedLength()

	if atEOF && length == 0 {
		return 0, nil, nil
	} else if length < 4 && atEOF {
		// we ran out of bytes and we're at the end of the file
		return 0, nil, io.ErrUnexpectedEOF
	} else if length < 4 {
		// we need at least the control bytes
		return 0, nil, nil
	}

	_, bdw, _ := getStripedData(4)
	size, readErr := strconv.ParseInt(string(bdw), 10, 32)
	if readErr != nil {
		return scanPackedRecord(data, atEOF)
	}
	if size < lib.UnpackedRecordLength {
		return 0, nil, io.ErrNoProgress
	}

	if int(size) <= length {
		// return line while accounting for control bytes
		return getStripedData(int(size))
	} else if int(size) > length && atEOF {
		// we need more data, but there is no more data to read
		return 0, nil, io.ErrUnexpectedEOF
	}

	// request more data.
	return 0, nil, nil
}

// scanPackedRecord splits the next packed record. Numbers, dates and descriptor words are binary
// in the packed format, so 0x0A and 0x0D can be part of a record. Only line breaks between records
// are skipped.
func scanPackedRecord(data []byte, atEOF bool) (advance int, token []byte, err error) {
	start := packedRecordStart(data)
	if len(data) < start+4 {
		if atEOF {
			return 0, nil, io.ErrUnexpectedEOF
		}
		return 0, nil, nil
	}

	size := int(binary.BigEndian.Uint16(data[start:]))
	if size < lib.PackedRecordLength {
		return 0, nil, io.ErrNoProgress
	}

	end := start + size
	if end <= len(data) {
		return end, data[start:end], nil
	}
	if atEOF {
		return 0, nil, io.ErrUnexpectedEOF
	}
	return 0, nil, nil
}

// packedRecordStart returns the index of the first packed record in data, after any line breaks.
func packedRecordStart(data []byte) int {
	start := 0
	for start < len(data) && (data[start] == '\r' || data[start] == '\n') {
		start++
	}

	// The two length bytes of the descriptor word can also be 0x0A or 0x0D. The word ends with two
	// zero bytes, which shows where it starts.
	for i := start; i >= 0 && i >= start-2; i-- {
		if len(data) >= i+4 && data[i+2] == 0x00 && data[i+3] == 0x00 &&
			binary.BigEndian.Uint16(data[i:]) >= lib.PackedRecordLength {
			return i
		}
	}
	return start
}
