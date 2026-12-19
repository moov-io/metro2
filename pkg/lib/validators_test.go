// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package lib

import (
	"testing"

	"gopkg.in/check.v1"
)

func TestValidatorUpperAlpha(t *testing.T) {
	v := &validator{}
	if err := v.isUpperAlphanumeric("ab91", "", ""); err == nil {
		t.Error("expected error")
	}
	if err := v.isUpperAlphanumeric("AB91", "", ""); err != nil {
		t.Error(err)
	}
}

func TestValidatorFilledString(t *testing.T) {
	if !validFilledString("9") {
		t.Error("expected error")
	}
	if !validFilledString(" ") {
		t.Error("expected error")
	}
}

func TestValidatorAlphanumeric(t *testing.T) {
	v := &validator{}
	if err := v.isAlphanumeric("Ϡϛβ123", "", ""); err == nil {
		t.Error("expected error")
	}
}

func TestValidatorNumeric(t *testing.T) {
	v := &validator{}
	for _, valid := range []string{"0", "0123456789"} {
		if err := v.isNumeric(valid, "CurrentBalance", "base segment"); err != nil {
			t.Errorf("expected %q to be valid, got %v", valid, err)
		}
	}
	for _, invalid := range []string{"", "   ", "12ab", "deadbeef", "12xyz", " 12", "12 ", "-12", "+12"} {
		if err := v.isNumeric(invalid, "CurrentBalance", "base segment"); err == nil {
			t.Errorf("expected error for non-numeric %q", invalid)
		}
	}
}

func TestIsValidType(t *testing.T) {
	v := &validator{}
	test1 := field{
		Required: required,
		Type:     alphanumeric,
		Length:   9,
	}
	if err := v.isValidType(test1, "", "", ""); err == nil {
		t.Error("expected error")
	}
	test1.Type = date
	if err := v.isValidType(test1, "999999999", "", ""); err == nil {
		t.Error("expected error")
	}
	test1.Type = 1 << 15
	if err := v.isValidType(test1, "999999999", "", ""); err == nil {
		t.Error("expected error")
	}
}

func (t *SegmentTest) TestBaseSegmentNumericValidation(c *check.C) {
	// Bytes [158:167] hold CurrentBalance (spec offset 154, len 9, plus 4-byte BDW).
	valid := append([]byte(nil), t.sampleBaseSegment...)
	copy(valid[158:167], "000000000")
	segment := NewBaseSegment()
	_, err := segment.Parse(valid, true)
	c.Assert(err, check.IsNil)

	for _, signed := range []string{"-00000050", "+00000050"} {
		bad := append([]byte(nil), t.sampleBaseSegment...)
		copy(bad[158:167], signed)
		_, err = NewBaseSegment().Parse(bad, true)
		c.Assert(err, check.Not(check.IsNil), check.Commentf("input %q", signed))
	}
}
