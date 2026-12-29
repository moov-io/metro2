// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package lib

import (
	"strings"

	"gopkg.in/check.v1"
)

func (t *SegmentTest) TestK3SegmentIdentifierDoesNotFitField(c *check.C) {
	segment := &K3Segment{}
	_, err := segment.Parse(t.sampleK3Segment, true)
	c.Assert(err, check.IsNil)
	segment.AgencyIdentifier = AgencyIdentifierFannieMae

	// the widest values that fit
	segment.AccountNumber = strings.Repeat("1", 18)
	segment.MortgageIdentificationNumber = strings.Repeat("2", 18)
	c.Assert(segment.Validate(), check.IsNil)

	segment.AccountNumber = strings.Repeat("1", 19)
	c.Assert(segment.Validate(), check.ErrorMatches, "account_number in k3 segment .*")

	segment.AccountNumber = strings.Repeat("1", 18)
	segment.MortgageIdentificationNumber = strings.Repeat("2", 19)
	c.Assert(segment.Validate(), check.ErrorMatches, "mortgage_identification_number in k3 segment .*")
}

func (t *SegmentTest) TestL1SegmentIdentifierDoesNotFitField(c *check.C) {
	segment := &L1Segment{}
	_, err := segment.Parse(t.sampleL1Segment, true)
	c.Assert(err, check.IsNil)
	segment.ChangeIndicator = ChangeIndicatorBothNumber

	// the widest value that fits
	segment.NewIdentificationNumber = strings.Repeat("1", 20)
	c.Assert(segment.Validate(), check.IsNil)

	segment.NewIdentificationNumber = strings.Repeat("1", 21)
	c.Assert(segment.Validate(), check.ErrorMatches, "new_identification_number in l1 segment .*")
}
