// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package file

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/check.v1"

	"github.com/stretchr/testify/require"

	"github.com/moov-io/metro2/pkg/lib"
	"github.com/moov-io/metro2/pkg/utils"
)

func TestFile_StringHugeRecordDescriptorWord(t *testing.T) {
	// FuzzReader hung/OOM'd while minimizing JSON with recordDescriptorWord=5175555555.
	const input = `{
		"header": {
			"recordDescriptorWord": 5175555555,
			"recordIdentifier": "HEADER"
		},
		"trailer": {
			"recordDescriptorWord": 426,
			"recordIdentifier": "TRAILER"
		}
	}`

	f, err := NewFileFromReader(strings.NewReader(input))
	if err != nil {
		// Parse failure is acceptable; the regression is that we must not hang or OOM.
		return
	}
	out := f.String(false)
	if len(out) > 1<<20 {
		t.Fatalf("String() allocated %d bytes from huge descriptor word", len(out))
	}
	_ = f.Bytes()
}

func TestScanRecord_LeadingNewlines(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", "unpacked_fixed_file.dat"))
	require.NoError(t, err)

	want, err := NewFileFromReader(bytes.NewReader(raw))
	require.NoError(t, err)

	padded := append(bytes.Repeat([]byte{'\n'}, 4096), raw...)
	got, err := NewFileFromReader(bytes.NewReader(padded))
	require.NoError(t, err)
	require.Equal(t, want.String(false), got.String(false))

	rec := raw[:470] // first unpacked record, length prefix 0470
	_, token, err := scanRecord(rec, true)
	require.NoError(t, err)
	require.Equal(t, rec, token)

	withCRLF := append(bytes.Repeat([]byte{'\r', '\n'}, 50), rec...)
	advance, token2, err := scanRecord(withCRLF, true)
	require.NoError(t, err)
	require.Equal(t, token, token2)
	require.Equal(t, 100+len(rec), advance)
}

func TestFile__PackedLineBreakBytes(t *testing.T) {
	// 10 and 13 are the bytes 0x0A and 0x0D in a packed number. They are not line breaks.
	tests := []struct {
		name     string
		accounts int
		balance  int
	}{
		{"balance of 10", 1, 10},
		{"balance of 13", 1, 13},
		{"balance of 2573", 1, 2573}, // 0x0A0D
		{"block count of 10", 8, 100},
		{"10 accounts", 10, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := readJSONTestFile(t, "packed_file.json")
			base, ok := f.GetDataRecords()[0].(*lib.PackedBaseSegment)
			require.True(t, ok)
			base.CurrentBalance = tt.balance
			for i := 1; i < tt.accounts; i++ {
				require.NoError(t, f.AddDataRecord(base))
			}
			trailer, err := f.GeneratorTrailer()
			require.NoError(t, err)
			require.NoError(t, f.SetRecord(trailer))
			require.NoError(t, f.Validate())

			for _, newline := range []bool{false, true} {
				raw := []byte(f.String(newline))

				got, err := NewReader(bytes.NewReader(raw)).Read()
				require.NoError(t, err)
				require.NoError(t, got.Validate())
				require.Equal(t, f.String(false), got.String(false))

				parsed, err := NewFile(utils.PackedFileFormat)
				require.NoError(t, err)
				require.NoError(t, parsed.Parse(raw, true))
				require.Equal(t, f.String(false), parsed.String(false))
			}
		})
	}
}

func TestFile__NegativeAmounts(t *testing.T) {
	tests := []struct {
		format, path string
	}{
		{utils.CharacterFileFormat, "unpacked_fixed_file.json"},
		{utils.PackedFileFormat, "packed_file.json"},
	}
	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			f := readJSONTestFile(t, tt.path)
			switch base := f.GetDataRecords()[0].(type) {
			case *lib.BaseSegment:
				base.CurrentBalance = -19
			case *lib.PackedBaseSegment:
				base.CurrentBalance = -19
			default:
				t.Fatalf("unexpected base segment type %T", base)
			}
			require.NoError(t, f.Validate())

			got, err := NewReader(bytes.NewReader(f.Bytes())).Read()
			require.NoError(t, err)
			require.Equal(t, tt.format, got.GetType())
			require.Len(t, got.GetDataRecords(), len(f.GetDataRecords()))

			switch base := got.GetDataRecords()[0].(type) {
			case *lib.BaseSegment:
				require.Equal(t, 0, base.CurrentBalance)
			case *lib.PackedBaseSegment:
				require.Equal(t, 0, base.CurrentBalance)
			default:
				t.Fatalf("unexpected base segment type %T", base)
			}
		})
	}
}

func TestFile__BlankPaymentHistory(t *testing.T) {
	// The profile is blank filled when there is no payment history to report, e.g. for collection
	// accounts, debt buyers and repeated reports of account status 89.
	blank := strings.Repeat(" ", 24)

	for _, path := range []string{"unpacked_fixed_file.json", "unpacked_variable_file.json", "packed_file.json"} {
		t.Run(path, func(t *testing.T) {
			f := readJSONTestFile(t, path)
			switch base := f.GetDataRecords()[0].(type) {
			case *lib.BaseSegment:
				base.PaymentHistoryProfile = blank
			case *lib.PackedBaseSegment:
				base.PaymentHistoryProfile = blank
			default:
				t.Fatalf("unexpected base segment type %T", base)
			}
			require.NoError(t, f.Validate())

			got, err := NewReader(bytes.NewReader(f.Bytes())).Read()
			require.NoError(t, err)
			require.Equal(t, f.GetType(), got.GetType())
			require.NoError(t, got.Validate())
			require.Equal(t, f.String(false), got.String(false))

			switch base := got.GetDataRecords()[0].(type) {
			case *lib.BaseSegment:
				require.Equal(t, blank, base.PaymentHistoryProfile)
				require.Equal(t, "SMITH-JONES", base.Surname) // other fields are still trimmed
			case *lib.PackedBaseSegment:
				require.Equal(t, blank, base.PaymentHistoryProfile)
				require.Equal(t, "SMITH-JONES", base.Surname)
			default:
				t.Fatalf("unexpected base segment type %T", base)
			}
		})
	}
}

func TestFile__ParseTruncatedPackedFile(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", "packed_file.dat"))
	require.NoError(t, err)

	for size := range raw {
		f, err := NewFile(utils.PackedFileFormat)
		require.NoError(t, err)
		require.NotPanics(t, func() { err = f.Parse(raw[:size], true) }, "size=%d", size)
		require.Error(t, err, "size=%d", size)
	}
}

func TestScanRecord_PackedDescriptorWord(t *testing.T) {
	record := func(size int) []byte {
		rec := make([]byte, size)
		binary.BigEndian.PutUint16(rec, uint16(size))
		binary.BigEndian.PutUint16(rec[4:], uint16(size-4))
		return rec
	}
	// 522 is 0x020A, 2562 is 0x0A02, 2573 is 0x0A0D and 1024 is 0x0400
	for _, size := range []int{370, 522, 1024, 2562, 2573} {
		for _, lineBreak := range []string{"", "\n", "\r\n", "\n\n\n"} {
			rec := record(size)
			advance, token, err := scanRecord(append([]byte(lineBreak), rec...), true)
			require.NoError(t, err, "size=%d lineBreak=%q", size, lineBreak)
			require.Equal(t, rec, token)
			require.Equal(t, len(lineBreak)+size, advance)
		}
	}
}

func TestFile__NewFileFromReaderWithOpenBrace(t *testing.T) {
	// A '{' inside a Metro2 file must not make NewFileFromReader decode it as JSON.
	readAndWrite := func(t *testing.T, f File) []byte {
		t.Helper()

		trailer, err := f.GeneratorTrailer()
		require.NoError(t, err)
		require.NoError(t, f.SetRecord(trailer))
		require.NoError(t, f.Validate())

		buf := f.Bytes()
		idx := bytes.IndexByte(buf, '{')
		require.True(t, idx > 0 && idx < 1024, "expected '{' within the first 1024 bytes, found at %d", idx)
		return buf
	}

	t.Run("packed", func(t *testing.T) {
		f := readJSONTestFile(t, "packed_file.json")
		base, ok := f.GetDataRecords()[0].(*lib.PackedBaseSegment)
		require.True(t, ok)
		base.CurrentBalance = 123 // written as the binary byte 0x7B, which is '{'

		got, err := CreateFile(readAndWrite(t, f))
		require.NoError(t, err)
		require.Equal(t, utils.PackedFileFormat, got.GetType())

		base, ok = got.GetDataRecords()[0].(*lib.PackedBaseSegment)
		require.True(t, ok)
		require.Equal(t, 123, base.CurrentBalance)
	})

	t.Run("character", func(t *testing.T) {
		f := readJSONTestFile(t, "unpacked_fixed_file.json")
		header, ok := f.(*fileInstance).Header.(*lib.HeaderRecord)
		require.True(t, ok)
		header.ReporterName = "ACME {US} BANK" // '{' is allowed in alphanumeric fields

		got, err := CreateFile(readAndWrite(t, f))
		require.NoError(t, err)
		require.Equal(t, utils.CharacterFileFormat, got.GetType())

		header, ok = got.(*fileInstance).Header.(*lib.HeaderRecord)
		require.True(t, ok)
		require.Equal(t, "ACME {US} BANK", header.ReporterName)
	})

	t.Run("json with leading whitespace", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", "packed_file.json"))
		require.NoError(t, err)

		got, err := CreateFile(append([]byte(" \t\r\n"), raw...))
		require.NoError(t, err)
		require.Equal(t, utils.PackedFileFormat, got.GetType())
	})
}

func TestFile__SetTypeDescriptorWords(t *testing.T) {
	cases := []struct {
		file    string
		newType string
		words   []int // block and record descriptor words of the header, then of the base record
	}{
		{"packed_file.json", utils.CharacterFileFormat, []int{430, 426, 1068, 1064}},
		{"unpacked_variable_file.json", utils.PackedFileFormat, []int{436, 366, 944, 940}},
		{"unpacked_fixed_file.json", utils.PackedFileFormat, []int{370, 366, 944, 940}},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			f := readJSONTestFile(t, tc.file)
			oldType := f.GetType()
			require.NoError(t, f.SetType(tc.newType))
			header, err := f.GetRecord(utils.HeaderRecordName)
			require.NoError(t, err)
			base := f.GetDataRecords()[0]
			require.Equal(t, tc.words, []int{header.BlockSize(), header.Length(), base.BlockSize(), base.Length()})

			for _, newLine := range []bool{false, true} {
				got, err := NewReader(strings.NewReader(f.String(newLine))).Read()
				require.NoError(t, err)
				require.Equal(t, tc.newType, got.GetType())
				require.NoError(t, got.Validate())
				require.Equal(t, f.String(false), got.String(false))
			}

			// converting back gives a file that can be read as well
			require.NoError(t, f.SetType(oldType))
			got, err := NewReader(strings.NewReader(f.String(false))).Read()
			require.NoError(t, err)
			require.Equal(t, oldType, got.GetType())
			require.NoError(t, got.Validate())
		})
	}
}

func readJSONTestFile(t *testing.T, name string) File {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", name))
	require.NoError(t, err)

	f, err := CreateFile(raw)
	require.NoError(t, err)
	return f
}

func TestFile__Crashers(t *testing.T) {
	paths := readCrasherInputFilePaths(t)
	for i := range paths {

		f, err := os.Open(paths[i])
		if err != nil {
			t.Fatal(err)
		}

		if testing.Verbose() {
			t.Logf("parsing %s", paths[i])
		}

		if _, err := NewFileFromReader(f); err == nil {
			t.Errorf("expected error with %s", paths[i])
		} else {
			t.Logf("error with %s\n  %#v", paths[i], err)
		}

		if testing.Verbose() {
			t.Logf("read %s without crashing", paths[i])
		}

		f.Close()
	}
}

func readCrasherInputFilePaths(t *testing.T) []string {
	t.Helper()

	basePath := filepath.Join("..", "..", "test", "testdata", "crashers")
	fds, err := os.ReadDir(basePath)
	if err != nil {
		t.Fatal(err)
	}

	var out []string
	for i := range fds {
		if strings.HasSuffix(fds[i].Name(), ".output") {
			continue
		}
		out = append(out, filepath.Join(basePath, fds[i].Name()))
	}
	return out
}

func (t *FileTest) TestJsonWithUnpackedVariableBlocked(c *check.C) {
	f, err := NewFile(utils.CharacterFileFormat)
	c.Assert(err, check.IsNil)
	err = json.Unmarshal(t.unpackedVariableBlockedJson, f)
	c.Assert(err, check.IsNil)

	raw, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", "unpacked_variable_file.dat"))
	c.Assert(err, check.IsNil)

	rawStr := strings.ReplaceAll(string(raw), "\r\n", "\n")
	fileString := f.String(true)
	compare := strings.Compare(fileString, rawStr)
	c.Assert(compare, check.Equals, 0)
	c.Assert(strings.Compare(f.ConcurrentString(true, 2), rawStr), check.Equals, 0)

	buf, err := json.Marshal(f)
	c.Assert(err, check.IsNil)
	var out bytes.Buffer
	err = json.Indent(&out, buf, "", "  ")
	c.Assert(err, check.IsNil)
	jsonStr := out.String()
	jsonStr = strings.ReplaceAll(jsonStr, "\n", "")
	c.Assert(jsonStr, check.Equals, string(t.unpackedVariableBlockedJson))
}

func (t *FileTest) TestParseWithUnpackedVariableBlockedFileParse(c *check.C) {
	f, err := NewFile(utils.CharacterFileFormat)
	c.Assert(err, check.IsNil)
	err = f.Parse(t.unpackedVariableBlockedRaw, true)
	c.Assert(err, check.IsNil)
	c.Assert(f.Validate(), check.IsNil)
}

func (t *FileTest) TestJsonWithUnpackedFixedLength(c *check.C) {
	f, err := NewFile(utils.CharacterFileFormat)
	c.Assert(err, check.IsNil)
	err = json.Unmarshal(t.unpackedFixedLengthJson, f)
	c.Assert(err, check.IsNil)
	buf, err := json.Marshal(f)
	c.Assert(err, check.IsNil)
	var out bytes.Buffer
	err = json.Indent(&out, buf, "", "  ")
	c.Assert(err, check.IsNil)
	jsonStr := out.String()
	jsonStr = strings.ReplaceAll(jsonStr, "\n", "")
	c.Assert(jsonStr, check.Equals, string(t.unpackedFixedLengthJson))
}

func (t *FileTest) TestParseWithUnpackedFixedLength(c *check.C) {
	f, err := NewFile(utils.CharacterFileFormat)
	c.Assert(err, check.IsNil)
	err = f.Parse(t.unpackedFixedLengthRaw, false)
	c.Assert(err, check.IsNil)
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	trailer := f.GetDataRecords()[0]
	a, ok := trailer.(*lib.BaseSegment)
	c.Assert(ok, check.Equals, true)
	a.AccountStatus = lib.AccountStatusDF
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatusDA
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus05
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus11
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus13
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus61
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus63
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus64
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus65
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
}

func (t *FileTest) TestParseWithUnpackedFixedLength2(c *check.C) {
	f, err := NewFile(utils.CharacterFileFormat)
	c.Assert(err, check.IsNil)
	err = f.Parse(t.unpackedFixedLengthRaw, false)
	c.Assert(err, check.IsNil)
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	trailer := f.GetDataRecords()[0]
	a, ok := trailer.(*lib.BaseSegment)
	c.Assert(ok, check.Equals, true)
	a.AccountStatus = lib.AccountStatus71
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus78
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus80
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus82
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus83
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus84
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus88
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus89
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus93
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus94
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus95
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus96
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	a.AccountStatus = lib.AccountStatus97
	_, err = f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
}

func (t *FileTest) TestJsonWithPackedBlocked(c *check.C) {
	f, err := NewFile(utils.PackedFileFormat)
	c.Assert(err, check.IsNil)
	err = json.Unmarshal(t.packedJson, f)
	c.Assert(err, check.IsNil)
	buf, err := json.Marshal(f)
	c.Assert(err, check.IsNil)
	var out bytes.Buffer
	err = json.Indent(&out, buf, "", "  ")
	c.Assert(err, check.IsNil)
	jsonStr := out.String()
	jsonStr = strings.ReplaceAll(jsonStr, "\n", "")
	c.Assert(jsonStr, check.Equals, string(t.packedJson))
}

func (t *FileTest) TestParseWithPackedFileParse(c *check.C) {
	f, err := NewFile(utils.PackedFileFormat)
	c.Assert(err, check.IsNil)
	err = f.Parse(t.packedRaw, true)
	c.Assert(err, check.IsNil)
}

func (t *FileTest) TestFileSetBlock(c *check.C) {
	f, err := NewFile(utils.CharacterFileFormat)
	c.Assert(err, check.IsNil)
	jsonStr := `{
		"blockDescriptorWord": 430,
		"recordDescriptorWord": 426,
		"recordIdentifier": "HEADER",
		"transUnionProgramIdentifier": "5555555555",
		"activityDate": "2002-08-20T00:00:00Z",
		"dateCreated": "1999-05-10T00:00:00Z",
		"programDate": "1999-05-10T00:00:00Z",
		"programRevisionDate": "1999-05-10T00:00:00Z",
		"reporterName": "YOUR BUSINESS NAME HERE",
		"reporterAddress": "LINE ONE OF YOUR ADDRESS LINE TWO OF YOUR ADDRESS LINE THERE OF YOUR ADDRESS",
		"reporterTelephoneNumber": 1234567890
	  }`
	newSegment := lib.HeaderRecord{}
	err = json.Unmarshal([]byte(jsonStr), &newSegment)
	c.Assert(err, check.IsNil)
	orgHeader, err := f.GetRecord(utils.HeaderRecordName)
	c.Assert(err, check.IsNil)
	origin := orgHeader.BlockSize()
	err = f.SetRecord(&newSegment)
	c.Assert(err, check.IsNil)
	newHeader, err := f.GetRecord(utils.HeaderRecordName)
	c.Assert(err, check.IsNil)
	c.Assert(origin, check.Not(check.Equals), newHeader.BlockSize())
}

func (t *FileTest) TestFileDataRecord(c *check.C) {
	f, err := NewFile(utils.CharacterFileFormat)
	c.Assert(err, check.IsNil)
	segment := lib.NewBaseSegment()
	err = json.Unmarshal(t.baseSegmentJson, segment)
	c.Assert(err, check.IsNil)
	err = f.AddDataRecord(segment)
	c.Assert(err, check.IsNil)
	list := f.GetDataRecords()
	c.Assert(len(list), check.Equals, 1)
}

func (t *FileTest) TestGeneratorTrailer(c *check.C) {
	f, err := NewFile(utils.CharacterFileFormat)
	c.Assert(err, check.IsNil)
	err = json.Unmarshal(t.unpackedFixedLengthJson, f)
	c.Assert(err, check.IsNil)
	trailer, err := f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	err = f.SetRecord(trailer)
	c.Assert(err, check.IsNil)
	err = f.Validate()
	c.Assert(err, check.IsNil)
}

func (t *FileTest) TestGeneratorPackedTrailer(c *check.C) {
	f, err := NewFile(utils.PackedFileFormat)
	c.Assert(err, check.IsNil)
	err = json.Unmarshal(t.packedJson, f)
	c.Assert(err, check.IsNil)
	trailer, err := f.GeneratorTrailer()
	c.Assert(err, check.IsNil)
	err = f.SetRecord(trailer)
	c.Assert(err, check.IsNil)
	err = f.Validate()
	c.Assert(err, check.IsNil)
}

func TestFile__TrailerCountsK3WithAgencyIdentifier(t *testing.T) {
	// A K3 segment with agency identifier 01 or 02 reports a Fannie Mae or
	// Freddie Mac loan number, so it counts toward TotalMortgageInformationSegments
	// just like one with 00 (MIN only).
	cases := []struct {
		name    string
		format  string
		fixture string
		agency  int
	}{
		{"unpacked/fannie mae", utils.CharacterFileFormat, "unpacked_fixed_file.json", lib.AgencyIdentifierFannieMae},
		{"unpacked/freddie mac", utils.CharacterFileFormat, "unpacked_fixed_file.json", lib.AgencyIdentifierFreddieMac},
		{"packed/fannie mae", utils.PackedFileFormat, "packed_file.json", lib.AgencyIdentifierFannieMae},
		{"packed/freddie mac", utils.PackedFileFormat, "packed_file.json", lib.AgencyIdentifierFreddieMac},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", tc.fixture))
			require.NoError(t, err)
			f, err := NewFile(tc.format)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(data, f))

			bases := f.GetDataRecords()
			require.Len(t, bases, 1)
			segments := bases[0].GetSegments(lib.K3SegmentName)
			require.Len(t, segments, 1)
			k3, ok := segments[0].(*lib.K3Segment)
			require.True(t, ok)
			k3.AgencyIdentifier = tc.agency
			k3.AccountNumber = "1234567890"

			trailer, err := f.GeneratorTrailer()
			require.NoError(t, err)
			var total int
			switch r := trailer.(type) {
			case *lib.TrailerRecord:
				total = r.TotalMortgageInformationSegments
			case *lib.PackedTrailerRecord:
				total = r.TotalMortgageInformationSegments
			default:
				t.Fatalf("unexpected trailer type %T", trailer)
			}
			require.Equal(t, 1, total)

			// The fixture's trailer already reports one K3 segment.
			require.NoError(t, f.Validate())
		})
	}
}

func (t *FileTest) TestFileValidate(c *check.C) {
	f, err := NewFile(utils.PackedFileFormat)
	c.Assert(err, check.IsNil)
	err = json.Unmarshal(t.packedJson, f)
	c.Assert(err, check.IsNil)
	err = f.Validate()
	c.Assert(err, check.IsNil)
}

func (t *FileTest) TestGetRecord(c *check.C) {
	f, err := NewFile(utils.PackedFileFormat)
	c.Assert(err, check.IsNil)
	err = json.Unmarshal(t.packedJson, f)
	c.Assert(err, check.IsNil)
	_, err = f.GetRecord(lib.TrailerRecordName)
	c.Assert(err, check.IsNil)
	_, err = f.GetRecord(lib.BaseSegmentName)
	c.Assert(err, check.NotNil)
}

func (t *FileTest) TestCreateFile(c *check.C) {
	_, err := CreateFile(t.packedJson)
	c.Assert(err, check.IsNil)

	f, err := CreateFile(t.packedRaw)
	c.Assert(err, check.IsNil)

	raw, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", "packed_file.dat"))
	c.Assert(err, check.IsNil)

	c.Assert(strings.Compare(f.String(false), string(raw)), check.Equals, 0)
	c.Assert(strings.Compare(f.ConcurrentString(false, 2), string(raw)), check.Equals, 0)
}

func (t *FileTest) TestNewFileFromReader(c *check.C) {
	_, err := NewFileFromReader(t.packedJsonReader)
	c.Assert(err, check.IsNil)

	f, err := NewFileFromReader(t.packedRawReader)
	c.Assert(err, check.IsNil)

	raw, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", "packed_file.dat"))
	c.Assert(err, check.IsNil)

	c.Assert(strings.Compare(f.String(false), string(raw)), check.Equals, 0)
	c.Assert(strings.Compare(f.ConcurrentString(false, 2), string(raw)), check.Equals, 0)
}

func (t *FileTest) TestCreateFileFailed(c *check.C) {

	r1 := bytes.NewReader(t.packedRaw[8:])
	c.Assert(r1, check.NotNil)

	_, err := NewFileFromReader(r1)
	c.Assert(err, check.NotNil)

	data := `{
  "header": {
    "recordDescriptorWord": 480,
    "recordIdentifier": "error",
  }
}`
	r2 := bytes.NewReader([]byte(data))

	_, err = NewFileFromReader(r2)
	c.Assert(err, check.NotNil)
}

func (t *FileTest) TestWithUnknownFileType(c *check.C) {
	_, err := NewFile("unknown")
	c.Assert(err, check.NotNil)
}

func TestFile__Reader(t *testing.T) {
	t.Run("Read with unpacked fixed file", func(t *testing.T) {
		readUnpackedFixedFile(t)
	})

	t.Run("Read with unpacked variable file", func(t *testing.T) {
		readUnpackedVariableFile(t)
	})

	t.Run("Read with packed file", func(t *testing.T) {
		readPackedFile(t)
	})
}

func BenchmarkFile(b *testing.B) {
	cases := []struct {
		name string
		file string
	}{
		{"Read with unpacked fixed file", "unpacked_fixed_file.dat"},
		{"Read with unpacked variable file", "unpacked_variable_file.dat"},
		{"Read with packed file", "packed_file.dat"},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			data, err := os.ReadFile(filepath.Join("..", "..", "test", "testdata", tc.file))
			require.NoError(b, err)

			b.ReportAllocs()
			for b.Loop() {
				f, err := NewReader(bytes.NewReader(data)).Read()
				require.NoError(b, err)
				require.NoError(b, f.Validate())
			}
		})
	}
}

func readUnpackedFixedFile(tb testing.TB) {
	tb.Helper()

	fd, err := os.Open(filepath.Join("..", "..", "test", "testdata", "unpacked_fixed_file.dat"))
	if err != nil {
		tb.Fatalf("Can not open local file: %s: \n", err)
	}
	defer fd.Close()

	f, err := NewReader(fd).Read()
	require.NoError(tb, err)

	// ensure we have a validated file structure
	err = f.Validate()
	require.NoError(tb, err)
}

func readUnpackedVariableFile(tb testing.TB) {
	tb.Helper()

	fd, err := os.Open(filepath.Join("..", "..", "test", "testdata", "unpacked_variable_file.dat"))
	if err != nil {
		tb.Fatalf("Can not open local file: %s: \n", err)
	}
	defer fd.Close()

	f, err := NewReader(fd).Read()
	require.NoError(tb, err)

	// ensure we have a validated file structure
	err = f.Validate()
	require.NoError(tb, err)
}

func readPackedFile(tb testing.TB) {
	tb.Helper()

	fd, err := os.Open(filepath.Join("..", "..", "test", "testdata", "packed_file.dat"))
	if err != nil {
		tb.Fatalf("Can not open local file: %s: \n", err)
	}
	defer fd.Close()

	f, err := NewReader(fd).Read()
	require.NoError(tb, err)

	// ensure we have a validated file structure
	err = f.Validate()
	require.NoError(tb, err)
}
