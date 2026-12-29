// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package lib

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/check.v1"

	"github.com/moov-io/metro2/pkg/utils"
)

func TestBaseSegmentErr(t *testing.T) {
	record := &BaseSegment{}
	if _, err := record.Parse([]byte("12345"), false); err == nil {
		t.Error("expected error")
	}
}

func (t *SegmentTest) TestBaseSegment(c *check.C) {
	segment := NewBaseSegment()
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	err = segment.Validate()
	c.Assert(err, check.IsNil)
	c.Assert(0, check.Equals, bytes.Compare(segment.Bytes(), t.sampleBaseSegment))
	c.Assert(segment.Name(), check.Equals, BaseSegmentName)
	c.Assert(segment.Length(), check.Equals, 1264)
	c.Assert(segment.BlockSize(), check.Equals, 1268)

	list := segment.GetSegments(J1SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = segment.GetSegments(J2SegmentName)
	c.Assert(len(list), check.Equals, 2)
	list = segment.GetSegments(K1SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = segment.GetSegments(K2SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = segment.GetSegments(K3SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = segment.GetSegments(K4SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = segment.GetSegments(L1SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = segment.GetSegments(N1SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = segment.GetSegments("unknown")
	c.Assert(len(list), check.Equals, 0)

	record, ok := segment.(*BaseSegment)
	c.Assert(ok, check.Equals, true)
	c.Assert(record, check.NotNil)

	record.CurrentBalance = 0

	err = record.Validate()
	c.Assert(err, check.IsNil)

	err = segment.Validate()
	c.Assert(err, check.IsNil)
}

func (t *SegmentTest) TestBaseSegmentBlockSize(c *check.C) {
	segment := NewBaseSegment()
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	c.Assert(segment.Length(), check.Equals, 1264)
	c.Assert(segment.BlockSize(), check.Equals, 1268)

	// Without the N1 segment the record is padded with blanks to the size in its
	// Block Descriptor Word, which the reader uses to find the next record.
	base, ok := segment.(*BaseSegment)
	c.Assert(ok, check.Equals, true)
	base.n1Segment = nil
	raw := base.Bytes()
	c.Assert(len(raw), check.Equals, 1268)

	read, err := NewBaseSegment().Parse(raw, true)
	c.Assert(err, check.IsNil)
	c.Assert(read, check.Equals, len(raw))
}

func (t *SegmentTest) TestBaseSegmentWithInvalidData(c *check.C) {
	segment := NewBaseSegment()
	_, err := segment.Parse(append([]byte("ERROR"), t.sampleBaseSegment...), false)
	c.Assert(err, check.Not(check.IsNil))
}

func (t *SegmentTest) TestBaseSegmentWithIdentificationNumber(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.IdentificationNumber = ""
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
}

func (t *SegmentTest) TestBaseSegmentWithInvalidPortfolioType(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.PortfolioType = "A"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "portfolio type in base segment has an invalid value")
}

func (t *SegmentTest) TestBaseSegmentWithInvalidTermsDuration(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.TermsDuration = "AAA"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "terms duration in base segment has an invalid value")
}

func (t *SegmentTest) TestBaseSegmentWithInvalidPaymentHistoryProfile(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.PaymentHistoryProfile = "Z"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "payment history profile in base segment has an invalid value")
}

func (t *SegmentTest) TestBaseSegmentWithInvalidInterestTypeIndicator(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.InterestTypeIndicator = "Z"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "interest type indicator in base segment has an invalid value")
}

func (t *SegmentTest) TestBaseSegmentWithInvalidTelephoneNumber(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.TelephoneNumber = 0
	err = segment.Validate()
	c.Assert(err, check.IsNil)
}

func (t *SegmentTest) TestPackedBaseSegment(c *check.C) {
	segment := NewPackedBaseSegment()
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	err = segment.Validate()
	c.Assert(err, check.IsNil)
	c.Assert(0, check.Equals, bytes.Compare(segment.Bytes(), t.samplePackedBaseSegment))
	c.Assert(segment.Name(), check.Equals, PackedBaseSegmentName)
	c.Assert(segment.Length(), check.Equals, 1106)
	c.Assert(segment.BlockSize(), check.Equals, 1110)

	list := segment.GetSegments(J1SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = segment.GetSegments(J2SegmentName)
	c.Assert(len(list), check.Equals, 2)
	list = segment.GetSegments(K1SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = segment.GetSegments(K2SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = segment.GetSegments(K3SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = segment.GetSegments(K4SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = segment.GetSegments(L1SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = segment.GetSegments(N1SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = segment.GetSegments("unknown")
	c.Assert(len(list), check.Equals, 0)

	record, ok := segment.(*PackedBaseSegment)
	c.Assert(ok, check.Equals, true)
	c.Assert(record, check.NotNil)

	record.CurrentBalance = 0

	err = record.Validate()
	c.Assert(err, check.IsNil)

	err = segment.Validate()
	c.Assert(err, check.IsNil)
}

func (t *SegmentTest) TestPackedBaseSegmentWithInvalidData(c *check.C) {
	segment := NewPackedBaseSegment()
	_, err := segment.Parse(append([]byte("ERROR"), t.samplePackedBaseSegment...), false)
	c.Assert(err, check.Not(check.IsNil))
}

func (t *SegmentTest) TestPackedBaseSegmentWithIdentificationNumber(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.IdentificationNumber = ""
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
}

func (t *SegmentTest) TestPackedBaseSegmentWithInvalidPortfolioType(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.PortfolioType = "A"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "portfolio type in packed base segment has an invalid value")
}

func (t *SegmentTest) TestPackedBaseSegmentWithInvalidTermsDuration(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.TermsDuration = "AAA"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "terms duration in packed base segment has an invalid value")
}

func (t *SegmentTest) TestPackedBaseSegmentWithInvalidPaymentHistoryProfile(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.PaymentHistoryProfile = "Z"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "payment history profile in packed base segment has an invalid value")
}

func (t *SegmentTest) TestPackedBaseSegmentWithInvalidInterestTypeIndicator(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.InterestTypeIndicator = "Z"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "interest type indicator in packed base segment has an invalid value")
}

func (t *SegmentTest) TestPackedBaseSegmentWithInvalidTelephoneNumber(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.TelephoneNumber = 0
	err = segment.Validate()
	c.Assert(err, check.IsNil)
}

func (t *SegmentTest) TestBaseRecordApplicableSegment(c *check.C) {
	f := NewBaseSegment()
	jsonStr := `{
		  "segmentIdentifier": "J1",
		  "surname": "BEAUCHAMP",
		  "firstName": "KEVIN",
		  "generationCode": "S",
		  "socialSecurityNumber": 445112877,
		  "dateBirth": "2020-01-02T00:00:00Z",
		  "telephoneNumber": 4335552333,
		  "ecoaCode": "2",
		  "consumerInformationIndicator": "R"
		}`
	newSegment := NewJ1Segment()
	err := json.Unmarshal([]byte(jsonStr), &newSegment)
	c.Assert(err, check.IsNil)
	err = f.AddApplicableSegment(newSegment)
	c.Assert(err, check.IsNil)
	err = f.AddApplicableSegment(NewK1Segment())
	c.Assert(err, check.NotNil)
	err = f.AddApplicableSegment(NewK2Segment())
	c.Assert(err, check.NotNil)
	err = f.AddApplicableSegment(NewK4Segment())
	c.Assert(err, check.NotNil)
	list := f.GetSegments(J1SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = f.GetSegments(J2SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(K1SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(K2SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(K3SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(K4SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(L1SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(N1SegmentName)
	c.Assert(len(list), check.Equals, 0)
}

func (t *SegmentTest) TestBaseRecordApplicableSingleSegment(c *check.C) {
	f := NewBaseSegment()
	jsonStr := `{
		"segmentIdentifier": "K3",
		"mortgageIdentificationNumber": "Mortgage Number"
	  }`
	newSegment := NewK3Segment()
	err := json.Unmarshal([]byte(jsonStr), &newSegment)
	c.Assert(err, check.IsNil)
	err = f.AddApplicableSegment(newSegment)
	c.Assert(err, check.IsNil)
	list := f.GetSegments(K3SegmentName)
	c.Assert(len(list), check.Equals, 1)
}

func (t *SegmentTest) TestBaseSegmentJson(c *check.C) {
	segment := NewBaseSegment()
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	err = segment.Validate()
	c.Assert(err, check.IsNil)
	buf, err := json.Marshal(segment)
	c.Assert(err, check.IsNil)
	err = json.Unmarshal(buf, segment)
	c.Assert(err, check.IsNil)
	c.Assert(0, check.Equals, bytes.Compare(segment.Bytes(), t.sampleBaseSegment))
	c.Assert(segment.Name(), check.Equals, BaseSegmentName)
}

func (t *SegmentTest) TestPackedBaseRecordApplicableSegment(c *check.C) {
	f := NewPackedBaseSegment()
	jsonStr := `{
		  "segmentIdentifier": "J1",
		  "surname": "BEAUCHAMP",
		  "firstName": "KEVIN",
		  "generationCode": "S",
		  "socialSecurityNumber": 445112877,
		  "dateBirth": "2020-01-02T00:00:00Z",
		  "telephoneNumber": 4335552333,
		  "ecoaCode": "2",
		  "consumerInformationIndicator": "R"
		}`
	newSegment := NewJ1Segment()
	err := json.Unmarshal([]byte(jsonStr), &newSegment)
	c.Assert(err, check.IsNil)
	err = f.AddApplicableSegment(newSegment)
	c.Assert(err, check.IsNil)
	list := f.GetSegments(J1SegmentName)
	c.Assert(len(list), check.Equals, 1)
	list = f.GetSegments(J2SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(K1SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(K2SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(K3SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(K4SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(L1SegmentName)
	c.Assert(len(list), check.Equals, 0)
	list = f.GetSegments(N1SegmentName)
	c.Assert(len(list), check.Equals, 0)
}

func (t *SegmentTest) TestPackedBaseRecordApplicableSingleSegment(c *check.C) {
	f := NewPackedBaseSegment()
	jsonStr := `{
		"segmentIdentifier": "K3",
		"mortgageIdentificationNumber": "Mortgage Number"
	  }`
	newSegment := NewK3Segment()
	err := json.Unmarshal([]byte(jsonStr), &newSegment)
	c.Assert(err, check.IsNil)
	err = f.AddApplicableSegment(newSegment)
	c.Assert(err, check.IsNil)
	list := f.GetSegments(K3SegmentName)
	c.Assert(len(list), check.Equals, 1)
}

func (t *SegmentTest) TestPackedBaseSegmentJson(c *check.C) {
	segment := NewPackedBaseSegment()
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	err = segment.Validate()
	c.Assert(err, check.IsNil)
	buf, err := json.Marshal(segment)
	c.Assert(err, check.IsNil)
	err = json.Unmarshal(buf, segment)
	c.Assert(err, check.IsNil)
	c.Assert(0, check.Equals, bytes.Compare(segment.Bytes(), t.samplePackedBaseSegment))
	c.Assert(segment.Name(), check.Equals, PackedBaseSegmentName)
}

func (t *SegmentTest) TestBaseSegmentWithSocialSecurityNumber(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)

	segment.SocialSecurityNumber = 0
	err = segment.Validate()
	c.Assert(err, check.Equals, nil)

	segment.DateBirth = utils.Time{}
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
}

func (t *SegmentTest) TestBaseSegmentWithDateBirth(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)

	segment.DateBirth = utils.Time{}
	err = segment.Validate()
	c.Assert(err, check.Equals, nil)

	segment.SocialSecurityNumber = 0
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
}

func (t *SegmentTest) TestBaseSegmentWithInvalidAccountStatus(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.AccountStatus = "FF"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "account status in base segment has an invalid value")
}

func (t *SegmentTest) TestPackedBaseSegmentWithInvalidAccountStatus(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.AccountStatus = "FF"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "account status in packed base segment has an invalid value")
}

func (t *SegmentTest) TestBaseSegmentWithInvalidAccountType(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.AccountType = "FF"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "account type in base segment has an invalid value")
}

func (t *SegmentTest) TestPackedBaseSegmentWithInvalidAccountType(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.AccountType = "FF"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "account type in packed base segment has an invalid value")
}

func (t *SegmentTest) TestPackedBaseSegmentWithSocialSecurityNumber(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)

	segment.SocialSecurityNumber = 0
	err = segment.Validate()
	c.Assert(err, check.Equals, nil)

	segment.DateBirth = utils.Time{}
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
}

func (t *SegmentTest) TestPackedBaseSegmentWithDateBirth(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)

	segment.DateBirth = utils.Time{}
	err = segment.Validate()
	c.Assert(err, check.Equals, nil)

	segment.SocialSecurityNumber = 0
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
}

func (t *SegmentTest) TestBaseSegmentWithInvalidSpecialComment(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.SpecialComment = "FF"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "special comment in base segment has an invalid value")
}

func (t *SegmentTest) TestPackedBaseSegmentWithInvalidSpecialComment(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.SpecialComment = "FF"
	err = segment.Validate()
	c.Assert(err, check.Not(check.IsNil))
	c.Assert(err.Error(), check.DeepEquals, "special comment in packed base segment has an invalid value")
}

func (t *SegmentTest) TestBaseSegmentPortfolioTypeLease(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.PortfolioType = PortfolioTypeLease
	c.Assert(segment.ValidatePortfolioType(), check.IsNil)
}

func (t *SegmentTest) TestBaseSegmentCorrectionIndicator(c *check.C) {
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	c.Assert(segment.CorrectionIndicator, check.Equals, CorrectionIndicatorOriginal)

	segment.CorrectionIndicator = CorrectionIndicatorCorrection
	c.Assert(segment.ValidateCorrectionIndicator(), check.IsNil)

	segment.CorrectionIndicator = 2
	err = segment.ValidateCorrectionIndicator()
	c.Assert(err, check.Not(check.IsNil))
}

func (t *SegmentTest) TestPackedBaseSegmentZeroDates(c *check.C) {
	segment := &PackedBaseSegment{}
	_, err := segment.Parse(t.samplePackedBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.DateClosed = utils.Time{}
	segment.TimeStamp = utils.Time{}

	// The sample has a block descriptor word, which moves each field by 4 bytes.
	out := segment.Bytes()
	c.Assert(out[158:163], check.DeepEquals, make([]byte, packedDateSize))
	c.Assert(out[9:17], check.DeepEquals, make([]byte, packedTimestampSize))

	read := &PackedBaseSegment{}
	_, err = read.Parse(out, true)
	c.Assert(err, check.IsNil)
	c.Assert(read.DateClosed, check.Equals, utils.Time{})
	c.Assert(read.TimeStamp, check.Equals, utils.Time{})
}

func (t *SegmentTest) TestBaseSegmentValueDoesNotFitField(c *check.C) {
	cases := map[string]func(s *BaseSegment){
		"current_balance":         func(s *BaseSegment) { s.CurrentBalance = 1234567890 },
		"credit_limit":            func(s *BaseSegment) { s.CreditLimit = 1234567890 },
		"telephone_number":        func(s *BaseSegment) { s.TelephoneNumber = 13195551234 },
		"consumer_account_number": func(s *BaseSegment) { s.ConsumerAccountNumber = strings.Repeat("1", 31) },
		"surname":                 func(s *BaseSegment) { s.Surname = "MUÑOZ" },
	}
	for name, change := range cases {
		segment := &BaseSegment{}
		_, err := segment.Parse(t.sampleBaseSegment, true)
		c.Assert(err, check.IsNil)
		change(segment)
		c.Assert(segment.Validate(), check.ErrorMatches, name+" in base segment .*")
	}

	// the widest values that fit
	segment := &BaseSegment{}
	_, err := segment.Parse(t.sampleBaseSegment, true)
	c.Assert(err, check.IsNil)
	segment.CurrentBalance = 999999999
	segment.ConsumerAccountNumber = strings.Repeat("1", 30)
	c.Assert(segment.Validate(), check.IsNil)
}

func (t *SegmentTest) TestPackedBaseSegmentValueDoesNotFitField(c *check.C) {
	cases := map[string]func(s *PackedBaseSegment){
		"current_balance":         func(s *PackedBaseSegment) { s.CurrentBalance = 1 << 40 },
		"record_descriptor_word":  func(s *PackedBaseSegment) { s.RecordDescriptorWord = 70000 },
		"block_descriptor_word":   func(s *PackedBaseSegment) { s.BlockDescriptorWord = -1 },
		"consumer_account_number": func(s *PackedBaseSegment) { s.ConsumerAccountNumber = strings.Repeat("1", 31) },
		"surname":                 func(s *PackedBaseSegment) { s.Surname = "MUÑOZ" },
	}
	for name, change := range cases {
		segment := &PackedBaseSegment{}
		_, err := segment.Parse(t.samplePackedBaseSegment, true)
		c.Assert(err, check.IsNil)
		change(segment)
		c.Assert(segment.Validate(), check.ErrorMatches, name+" in packed base segment .*")
	}
}
