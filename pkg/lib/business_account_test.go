// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package lib

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/moov-io/metro2/pkg/utils"
)

type businessAccountCase struct {
	name        string
	ecoaCode    string
	firstName   string
	hasIdentity bool
	expectedErr string
}

func sampleRecord(t *testing.T, name string) []byte {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "..", "test", "testdata", name))
	require.NoError(t, err)
	return utils.ReadFile(f)
}

func requireValidation(t *testing.T, tc businessAccountCase, err error) {
	t.Helper()
	if tc.expectedErr == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, tc.expectedErr)
}

func TestBusinessAccount_Validate(t *testing.T) {
	cases := []businessAccountCase{
		{name: "business without first name or identity", ecoaCode: "W"},
		{name: "business with lowercase code", ecoaCode: "w"},
		{name: "business with identity", ecoaCode: "W", hasIdentity: true},
		{name: "individual", ecoaCode: "1", firstName: "KEVIN", hasIdentity: true},
		{name: "individual without identity", ecoaCode: "1", firstName: "KEVIN", expectedErr: "social security number"},
	}

	for _, tc := range cases {
		t.Run("base/"+tc.name, func(t *testing.T) {
			segment := &BaseSegment{}
			_, err := segment.Parse(sampleRecord(t, "base_segment.dat"), true)
			require.NoError(t, err)
			segment.Surname, segment.FirstName, segment.ECOACode = "ACME WIDGETS LLC", tc.firstName, tc.ecoaCode
			if !tc.hasIdentity {
				segment.SocialSecurityNumber, segment.DateBirth = 0, utils.Time{}
			}
			requireValidation(t, tc, segment.Validate())
		})
		t.Run("packed base/"+tc.name, func(t *testing.T) {
			segment := &PackedBaseSegment{}
			_, err := segment.Parse(sampleRecord(t, "packed_base_segment.dat"), true)
			require.NoError(t, err)
			segment.Surname, segment.FirstName, segment.ECOACode = "ACME WIDGETS LLC", tc.firstName, tc.ecoaCode
			if !tc.hasIdentity {
				segment.SocialSecurityNumber, segment.DateBirth = 0, utils.Time{}
			}
			requireValidation(t, tc, segment.Validate())
		})
		t.Run("j2/"+tc.name, func(t *testing.T) {
			segment := &J2Segment{}
			_, err := segment.Parse(sampleRecord(t, "j2_segment.dat"), false)
			require.NoError(t, err)
			segment.Surname, segment.FirstName, segment.ECOACode = "ACME WIDGETS LLC", tc.firstName, tc.ecoaCode
			if !tc.hasIdentity {
				segment.SocialSecurityNumber, segment.DateBirth = 0, utils.Time{}
			}
			requireValidation(t, tc, segment.Validate())
		})
	}
}

func TestBaseSegment_FirstNameRequired(t *testing.T) {
	segment := &BaseSegment{}
	_, err := segment.Parse(sampleRecord(t, "base_segment.dat"), true)
	require.NoError(t, err)
	segment.FirstName, segment.ECOACode = "", "1"
	require.EqualError(t, segment.Validate(), "first_name in base segment is a required field")

	packed := &PackedBaseSegment{}
	_, err = packed.Parse(sampleRecord(t, "packed_base_segment.dat"), true)
	require.NoError(t, err)
	packed.FirstName, packed.ECOACode = "", "1"
	require.EqualError(t, packed.Validate(), "first_name in packed base segment is a required field")
}

func TestBusinessAccount_RoundTrip(t *testing.T) {
	segment := &BaseSegment{}
	_, err := segment.Parse(sampleRecord(t, "base_segment.dat"), true)
	require.NoError(t, err)
	segment.Surname, segment.FirstName, segment.MiddleName, segment.GenerationCode = "ACME WIDGETS LLC", "", "", ""
	segment.SocialSecurityNumber, segment.DateBirth, segment.ECOACode = 0, utils.Time{}, ECOACodeW

	read := &BaseSegment{}
	_, err = read.Parse(segment.Bytes(), true)
	require.NoError(t, err)
	require.NoError(t, read.Validate())
	require.Equal(t, "ACME WIDGETS LLC", read.Surname)
	require.Empty(t, read.FirstName)
	require.Equal(t, segment.Bytes(), read.Bytes())

	packed := &PackedBaseSegment{}
	_, err = packed.Parse(sampleRecord(t, "packed_base_segment.dat"), true)
	require.NoError(t, err)
	packed.Surname, packed.FirstName, packed.MiddleName, packed.GenerationCode = "ACME WIDGETS LLC", "", "", ""
	packed.SocialSecurityNumber, packed.DateBirth, packed.ECOACode = 0, utils.Time{}, ECOACodeW

	readPacked := &PackedBaseSegment{}
	_, err = readPacked.Parse(packed.Bytes(), true)
	require.NoError(t, err)
	require.NoError(t, readPacked.Validate())
	require.Equal(t, packed.Bytes(), readPacked.Bytes())
}
