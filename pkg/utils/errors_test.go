// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"lowercase", "account", "account"},
		{"camel", "AccountNumber", "account_number"},
		{"lower camel", "accountNumber", "account_number"},
		{"digits", "Address2Line", "address2_line"},
		{"acronym", "ECOACode", "ecoa_code"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, toSnakeCase(tc.in))
		})
	}
}

func TestErrors_Messages(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"invalid metro file", ErrInvalidMetroFile, "the file isn't metro file"},
		{"non header record", ErrNonHeaderRecord, "the file must have header record"},
		{"applicable segment", NewErrApplicableSegment("BaseSegment", "J1"), "BaseSegment has not applicable segment (J1)"},
		{"invalid segment", NewErrInvalidSegment("K2"), "has an invalid segment (K2)"},
		{"failed parsing", NewErrFailedParsing(), "is failed parsing raw data"},
		{"block descriptor word", NewErrBlockDescriptorWord(), "should be block descriptor word"},
		{"invalid record", NewErrInvalidRecord("trailer"), "is an invalid record (trailer)"},
		{"invalid value", NewErrInvalidValueOfField("AccountNumber", "base"), "account_number in base has an invalid value"},
		{"non alphanumeric", NewErrNonAlphanumeric("ConsumerName", "base"), "consumer_name in base has not alphanumeric characters"},
		{"upper alpha", NewErrUpperAlpha("ConsumerName", "base"), "consumer_name in base has not uppercase A-Z or 0-9"},
		{"numeric", NewErrNumeric("CreditLimit", "base"), "credit_limit in base has not numeric characters"},
		{"valid date", NewErrValidDate("DateOpened", "base"), "date_opened in base has an invalid date"},
		{"field required", NewErrFieldRequired("Surname", "base"), "surname in base is a required field"},
		{"phone number", NewErrPhoneNumber("base"), "telephone number in base has an invalid phone number"},
		{"segment length", NewErrSegmentLength("J1"), "J1 has an invalid length"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.EqualError(t, tc.err, tc.want)
		})
	}
}
