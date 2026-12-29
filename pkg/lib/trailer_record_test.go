// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package lib

import (
	"bytes"
	"testing"

	"gopkg.in/check.v1"
)

func TestTrailerRecordErr(t *testing.T) {
	record := &TrailerRecord{}
	if _, err := record.Parse([]byte("12345"), false); err == nil {
		t.Error("expected error")
	}
	packedRecord := &PackedTrailerRecord{}
	if _, err := packedRecord.Parse([]byte("12345"), false); err == nil {
		t.Error("expected error")
	}
}

func (t *SegmentTest) TestTrailerRecord(c *check.C) {
	segment := NewTrailerRecord()
	_, err := segment.Parse(t.sampleTrailerRecord, false)
	c.Assert(err, check.IsNil)
	err = segment.Validate()
	c.Assert(err, check.IsNil)
	c.Assert(0, check.Equals, bytes.Compare(segment.Bytes(), t.sampleTrailerRecord))
	c.Assert(segment.Name(), check.Equals, TrailerRecordName)
	c.Assert(segment.Length(), check.Equals, UnpackedRecordLength)
	c.Assert(segment.BlockSize(), check.Equals, UnpackedRecordLength)
	c.Assert(segment.GetSegments(K1SegmentName), check.IsNil)
	_sub := NewJ1Segment()
	c.Assert(segment.AddApplicableSegment(_sub), check.NotNil)
}

func (t *SegmentTest) TestTrailerRecordWithInvalidData(c *check.C) {
	segment := NewTrailerRecord()
	_, err := segment.Parse(append([]byte("ERROR"), t.sampleTrailerRecord...), false)
	c.Assert(err, check.Not(check.IsNil))
}

func (t *SegmentTest) TestPackedTrailerRecord(c *check.C) {
	segment := NewPackedTrailerRecord()
	_, err := segment.Parse(t.samplePackedTrailerRecord, false)
	c.Assert(err, check.IsNil)
	err = segment.Validate()
	c.Assert(err, check.IsNil)
	c.Assert(0, check.Equals, bytes.Compare(segment.Bytes(), t.samplePackedTrailerRecord))
	c.Assert(segment.Name(), check.Equals, PackedTrailerRecordName)
	c.Assert(segment.Length(), check.Equals, PackedRecordLength)
	c.Assert(segment.BlockSize(), check.Equals, PackedRecordLength)
	c.Assert(segment.GetSegments(K1SegmentName), check.IsNil)
	_sub := NewJ1Segment()
	c.Assert(segment.AddApplicableSegment(_sub), check.NotNil)
}

func (t *SegmentTest) TestPackedTrailerRecordWithInvalidData(c *check.C) {
	segment := NewPackedTrailerRecord()
	_, err := segment.Parse(append([]byte("ERROR"), t.samplePackedTrailerRecord...), false)
	c.Assert(err, check.Not(check.IsNil))
}

func (t *SegmentTest) TestPackedTrailerRecordValueDoesNotFitField(c *check.C) {
	cases := map[string]func(r *PackedTrailerRecord){
		"record_descriptor_word": func(r *PackedTrailerRecord) { r.RecordDescriptorWord = 70000 },
		"total_base_records":     func(r *PackedTrailerRecord) { r.TotalBaseRecords = 1 << 40 },
	}
	for name, change := range cases {
		record := &PackedTrailerRecord{}
		_, err := record.Parse(t.samplePackedTrailerRecord, true)
		c.Assert(err, check.IsNil)
		c.Assert(record.Validate(), check.IsNil)
		change(record)
		c.Assert(record.Validate(), check.ErrorMatches, name+" in packed trailer record .*")
	}
}
