// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package utils

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestTime_MarshalJSON_Zero verifies that a zero-value Time (representing a
// not-available/zero-filled date field per the CDIA Metro2 spec) marshals to
// an empty JSON string rather than Go's zero time.Time value ("0001-01-01T00:00:00Z").
//
// See: https://github.com/moov-io/metro2/issues/196
func TestTime_MarshalJSON_Zero(t *testing.T) {
	var zero Time

	out, err := json.Marshal(zero)
	require.NoError(t, err)
	require.Equal(t, `""`, string(out))
}

// TestTime_MarshalJSON_NonZero verifies that a populated Time still marshals
// using the existing RFC3339 format, unaffected by the zero-value fix.
func TestTime_MarshalJSON_NonZero(t *testing.T) {
	tm := Time(time.Date(2020, time.January, 2, 15, 4, 5, 0, time.UTC))

	out, err := json.Marshal(tm)
	require.NoError(t, err)
	require.Equal(t, `"2020-01-02T15:04:05Z"`, string(out))
}

// TestTime_UnmarshalJSON_EmptyString verifies that an empty JSON string round
// trips back into a zero-value Time without erroring, so that Marshal/Unmarshal
// remain symmetric for not-available date fields.
func TestTime_UnmarshalJSON_EmptyString(t *testing.T) {
	var tm Time
	err := json.Unmarshal([]byte(`""`), &tm)
	require.NoError(t, err)
	require.True(t, tm.IsZero())
}

func TestParseDate(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want time.Time
	}{
		{"us dashes", "12-25-2020", time.Date(2020, 12, 25, 0, 0, 0, 0, time.UTC)},
		{"us slashes", "12/25/2020", time.Date(2020, 12, 25, 0, 0, 0, 0, time.UTC)},
		{"day first dashes", "25-12-2020", time.Date(2020, 12, 25, 0, 0, 0, 0, time.UTC)},
		{"ambiguous prefers month first", "03-04-2020", time.Date(2020, 3, 4, 0, 0, 0, 0, time.UTC)},
		{"iso date", "2020-01-02", time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)},
		{"rfc3339", "2020-01-02T15:04:05Z", time.Date(2020, 1, 2, 15, 4, 5, 0, time.UTC)},
		{"rfc3339 offset", "2020-01-02T15:04:05+02:00", time.Date(2020, 1, 2, 15, 4, 5, 0, time.FixedZone("", 2*3600))},
		{"long month", "January 2, 2020", time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)},
		{"surrounding spaces", "  2020-01-02  ", time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDate(tc.in)
			require.NoError(t, err)
			require.True(t, tc.want.Equal(got), "want %s got %s", tc.want, got)
		})
	}
}

func TestParseDate_Errors(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", "date string is not pass or not valid"},
		{"blank", "   ", "date string is not pass or not valid"},
		{"garbage", "not a date", "invalid date format: not a date"},
		{"invalid month", "13-45-2020", "invalid date format: 13-45-2020"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseDate(tc.in)
			require.EqualError(t, err, tc.want)
			require.True(t, got.IsZero())
		})
	}
}

func TestTime_UnmarshalJSON(t *testing.T) {
	var tm Time
	require.NoError(t, json.Unmarshal([]byte(`"12/25/2020"`), &tm))
	require.True(t, time.Date(2020, 12, 25, 0, 0, 0, 0, time.UTC).Equal(time.Time(tm)))
}

func TestTime_UnmarshalJSON_Invalid(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{"garbage", `"garbage"`},
		{"null", `null`},
		{"blank", `"   "`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tm := Time(time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC))
			require.Error(t, json.Unmarshal([]byte(tc.in), &tm))
			require.True(t, tm.IsZero())
		})
	}
}

func TestTime_RoundTrip(t *testing.T) {
	type payload struct {
		Date Time `json:"date"`
	}
	tests := []struct {
		name string
		in   payload
		json string
	}{
		{"zero", payload{}, `{"date":""}`},
		{"set", payload{Date: Time(time.Date(2020, 1, 2, 15, 4, 5, 0, time.UTC))}, `{"date":"2020-01-02T15:04:05Z"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := json.Marshal(tc.in)
			require.NoError(t, err)
			require.Equal(t, tc.json, string(out))

			var back payload
			require.NoError(t, json.Unmarshal(out, &back))
			require.True(t, time.Time(tc.in.Date).Equal(time.Time(back.Date)))
		})
	}
}

func TestTime_String(t *testing.T) {
	tm := Time(time.Date(2020, 1, 2, 15, 4, 5, 0, time.UTC))
	require.Equal(t, `"2020-01-02T15:04:05Z"`, tm.String())
}

func TestTime_IsZero(t *testing.T) {
	var zero Time
	set := Time(time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC))
	require.True(t, zero.IsZero())
	require.False(t, set.IsZero())
}
