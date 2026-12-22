// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package lib

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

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

type baseSegmentValidatorCase struct {
	name    string
	setup   func(*BaseSegment)
	wantErr bool
}

type baseSegmentValidatorSuite struct {
	field  string
	base   func(*BaseSegment) error
	packed func(*PackedBaseSegment) error
	// record name the packed validator reports in its error message
	packedRecordName string
	cases            []baseSegmentValidatorCase
}

func runBaseSegmentValidatorSuites(t *testing.T, suites []baseSegmentValidatorSuite) {
	t.Helper()
	for _, suite := range suites {
		for _, tc := range suite.cases {
			t.Run(suite.field+"/"+tc.name, func(t *testing.T) {
				base := &BaseSegment{}
				tc.setup(base)
				assertValidatorResult(t, suite.base(base), tc.wantErr, suite.field, "base segment")

				packedSource := &BaseSegment{}
				tc.setup(packedSource)
				packed := (*PackedBaseSegment)(packedSource)
				assertValidatorResult(t, suite.packed(packed), tc.wantErr, suite.field, suite.packedRecordName)
			})
		}
	}
}

func assertValidatorResult(t *testing.T, err error, wantErr bool, field, recordName string) {
	t.Helper()
	if !wantErr {
		if err != nil {
			t.Errorf("%s: unexpected error: %v", recordName, err)
		}
		return
	}
	want := field + " in " + recordName + " has an invalid value"
	if err == nil {
		t.Errorf("%s: expected error %q, got nil", recordName, want)
		return
	}
	if err.Error() != want {
		t.Errorf("%s: error = %q, want %q", recordName, err.Error(), want)
	}
}

func TestBaseSegmentFieldValidators(t *testing.T) {
	birthDate := utils.Time(time.Date(1980, time.January, 2, 0, 0, 0, 0, time.UTC))

	withSSNAndBirth := func(ssn int, dob utils.Time, ecoa string) func(*BaseSegment) {
		return func(s *BaseSegment) {
			s.SocialSecurityNumber = ssn
			s.DateBirth = dob
			s.ECOACode = ecoa
		}
	}
	withStatusAndRating := func(status, rating string) func(*BaseSegment) {
		return func(s *BaseSegment) {
			s.AccountStatus = status
			s.PaymentRating = rating
		}
	}
	withStatus := func(status string) func(*BaseSegment) {
		return func(s *BaseSegment) { s.AccountStatus = status }
	}
	withSpecialComment := func(code string) func(*BaseSegment) {
		return func(s *BaseSegment) { s.SpecialComment = code }
	}

	runBaseSegmentValidatorSuites(t, []baseSegmentValidatorSuite{
		{
			field:  "social security number",
			base:   (*BaseSegment).ValidateSocialSecurityNumber,
			packed: (*PackedBaseSegment).ValidateSocialSecurityNumber,
			// Locks in current behavior: the packed validator reports "base segment".
			packedRecordName: "base segment",
			cases: []baseSegmentValidatorCase{
				{"ssn only", withSSNAndBirth(445112877, utils.Time{}, "1"), false},
				{"birth date only", withSSNAndBirth(0, birthDate, "1"), false},
				{"ssn and birth date", withSSNAndBirth(445112877, birthDate, "1"), false},
				{"neither, ecoa 2 business", withSSNAndBirth(0, utils.Time{}, "2"), false},
				{"neither, ecoa 5 business", withSSNAndBirth(0, utils.Time{}, "5"), false},
				{"neither, ecoa 1 individual", withSSNAndBirth(0, utils.Time{}, "1"), true},
				{"neither, ecoa 3 authorized user", withSSNAndBirth(0, utils.Time{}, "3"), true},
				{"neither, ecoa blank", withSSNAndBirth(0, utils.Time{}, ""), true},
			},
		},
		{
			field:            "payment rating",
			base:             (*BaseSegment).ValidatePaymentRating,
			packed:           (*PackedBaseSegment).ValidatePaymentRating,
			packedRecordName: "packed base segment",
			cases: []baseSegmentValidatorCase{
				{"status 05 rating current", withStatusAndRating(AccountStatus05, PaymentRatingCurrent), false},
				{"status 13 rating 30 days", withStatusAndRating(AccountStatus13, PaymentRatingPast30), false},
				{"status 65 rating collection", withStatusAndRating(AccountStatus65, PaymentRatingCollection), false},
				{"status 88 rating charge-off", withStatusAndRating(AccountStatus88, PaymentRatingChargeOff), false},
				{"status 89 rating 180 days", withStatusAndRating(AccountStatus89, PaymentRatingPast180), false},
				{"status 94 rating 90 days", withStatusAndRating(AccountStatus94, PaymentRatingPast90), false},
				{"status 95 rating 60 days", withStatusAndRating(AccountStatus95, PaymentRatingPast60), false},
				{"status 11 rating blank", withStatusAndRating(AccountStatus11, ""), false},
				{"status 97 rating blank", withStatusAndRating(AccountStatus97, ""), false},
				{"status 05 rating blank", withStatusAndRating(AccountStatus05, ""), true},
				{"status 13 rating unknown", withStatusAndRating(AccountStatus13, "Z"), true},
				{"status 95 rating lowercase", withStatusAndRating(AccountStatus95, "g"), true},
				{"status 11 rating present", withStatusAndRating(AccountStatus11, PaymentRatingCurrent), true},
				{"status 97 rating present", withStatusAndRating(AccountStatus97, PaymentRatingChargeOff), true},
			},
		},
		{
			field:            "account status",
			base:             (*BaseSegment).ValidateAccountStatus,
			packed:           (*PackedBaseSegment).ValidateAccountStatus,
			packedRecordName: "packed base segment",
			cases: []baseSegmentValidatorCase{
				{"11 current", withStatus(AccountStatus11), false},
				{"DA delete", withStatus(AccountStatusDA), false},
				{"DF delete fraud", withStatus(AccountStatusDF), false},
				{"05 transferred", withStatus(AccountStatus05), false},
				{"97 unpaid charge-off", withStatus(AccountStatus97), false},
				{"95 voluntary surrender", withStatus(AccountStatus95), false},
				{"blank", withStatus(""), true},
				{"unknown code", withStatus("FF"), true},
				{"unlisted numeric code", withStatus("12"), true},
				{"single digit", withStatus("5"), true},
				{"lowercase", withStatus("da"), true},
			},
		},
		{
			field:            "special comment",
			base:             (*BaseSegment).ValidateSpecialComment,
			packed:           (*PackedBaseSegment).ValidateSpecialComment,
			packedRecordName: "packed base segment",
			cases: []baseSegmentValidatorCase{
				{"blank", withSpecialComment(SpecialCommentCodeBlank), false},
				{"single letter B", withSpecialComment(SpecialCommentCodeB), false},
				{"two letters AB", withSpecialComment(SpecialCommentCodeAB), false},
				{"two letters DE", withSpecialComment(SpecialCommentCodeDE), false},
				{"unknown code", withSpecialComment("FF"), true},
				{"lowercase", withSpecialComment("ab"), true},
				{"too long", withSpecialComment("ABC"), true},
				{"whitespace", withSpecialComment(" "), true},
			},
		},
	})
}
