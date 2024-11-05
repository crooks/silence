package main

import (
	"testing"
	"time"
)

func TestDuration(t *testing.T) {
	// Create a list of test data.
	var tests = []struct {
		startDateTime  string
		duration       string
		weekday        bool
		expectedResult string
	}{
		{"2024-11-05 15:05:35", "1h", false, "2024-11-05 16:05:35"},
		{"2024-11-06 10:15:00", "25h30m", false, "2024-11-07 11:45:00"},
		{"2024-11-09 13:14:15", "1h", true, "2024-11-11 14:14:15"}, // Saturday, weekday expiry
	}

	// Iterate through the test data
	for _, tt := range tests {
		ep, err := newExpireParams(tt.startDateTime)
		if err != nil {
			t.Fatal(err)
		}
		end, err := ep.addDuration(tt.duration, tt.weekday)
		if err != nil {
			t.Fatal(err)
		}
		expected, err := time.Parse(humanDateFmt, tt.expectedResult)
		if err != nil {
			t.Fatal(err)
		}
		if end != expected {
			t.Errorf("Unexpected timestamp: Expected=%s, Got=%s", tt.expectedResult, end.Format(humanDateFmt))
		}
	}
}

func TestBadExpire(t *testing.T) {
	// Create a list of test data.
	var tests = []struct {
		startDateTime string
		expiryTime    string
		expireDays    int
		shouldPass    bool
	}{
		{"2024-11-01 15:05:35", "09::00", 1, false},
		{"2024-11-02 00:00:01", "100:15", 1, false},
		{"2024-11-02 00:01:00", "10:61", 2, false},
		{"2024-12-01 10:10:00", "10:00", 0, false},
		{"2024-11-04 23:59:59", "00:00", 1, true},
	}

	// Iterate through the test data
	for _, tt := range tests {
		ep, err := newExpireParams(tt.startDateTime)
		if err != nil {
			t.Fatal(err)
		}
		_, err = ep.nextDay(tt.expiryTime, tt.expireDays)
		// An unexpected error occurred
		if err != nil && err != errInvalidTimestamp {
			t.Fatalf("Test \"%s\": Unexpectedly failed with: %v", tt.startDateTime, err)
		}
		// No error occurred but the test should not pass
		if err == nil && !tt.shouldPass {
			t.Fatalf("Test \"%s\": No error was returned but it should have failed.", tt.startDateTime)
		}
		if err != nil && tt.shouldPass {
			t.Errorf("Test \"%s\": Failed with %v but was expected to pass.", tt.startDateTime, err)
		}
	}
}

func TestNextDay(t *testing.T) {
	// Create a list of test data.
	var tests = []struct {
		startDateTime  string
		expiryTime     string
		expiryDays     int
		expectedResult string
	}{
		{"2024-11-01 15:05:35", "09:00", 1, "2024-11-02 09:00:00"}, // Friday to Saturday
		{"2024-11-02 00:00:01", "10:15", 1, "2024-11-03 10:15:00"}, // Saturday to Sunday
		{"2024-11-04 23:59:59", "00:00", 2, "2024-11-06 00:00:00"}, // Monday to Wednesday (at midnight)
		{"2025-04-04 00:00:00", "00:00", 1, "2025-04-05 00:00:00"}, // Friday to Saturday (at midnight)
		{"2024-12-31 21:01:01", "09:00", 1, "2025-01-01 09:00:00"}, // Tuesday to Wednesday (New Year)
		{"2023-12-29 09:00:00", "15:15", 2, "2023-12-31 15:15:00"}, // Friday to Sunday (New Year)
		{"2032-02-28 00:00:01", "23:59", 2, "2032-03-01 23:59:00"}, // Saturday to Monday (Leap Year)
		{"2033-01-02 15:00:00", "14:00", 0, "2033-01-03 14:00:00"}, // Same day (in the past)
	}

	// Iterate through the test data
	for _, tt := range tests {
		ep, err := newExpireParams(tt.startDateTime)
		if err != nil {
			t.Fatal(err)
		}
		expectedResult, err := time.Parse(humanDateFmt, tt.expectedResult)
		if err != nil {
			t.Fatal(err)
		}
		nd, err := ep.nextDay(tt.expiryTime, tt.expiryDays)
		if err != nil {
			t.Fatal(err)
		}
		if nd != expectedResult {
			t.Errorf("Unexpected next morning: Expected=%s, Got=%s", expectedResult.Format(humanDateFmt), nd.Format(humanDateFmt))
		}
	}
}

func TestNextWeekday(t *testing.T) {
	// Create a list of test data.
	var tests = []struct {
		startDateTime  string
		expiryTime     string
		expiryDays     int
		expectedResult string
	}{
		{"2024-11-01 15:05:35", "09:00", 1, "2024-11-04 09:00:00"}, // Friday to Monday
		{"2024-11-02 00:00:01", "10:15", 1, "2024-11-04 10:15:00"}, // Saturday to Monday
		{"2024-11-04 23:59:59", "00:00", 2, "2024-11-06 00:00:00"}, // Monday to Wednesday (at midnight)
		{"2024-12-01 09:10:10", "10:00", 0, "2024-12-02 10:00:00"}, // Zero days but on a Sunday
		{"2024-12-02 09:20:10", "10:00", 0, "2024-12-02 10:00:00"}, // Zero days on a Monday
		{"2024-11-30 10:20:10", "10:00", 0, "2024-12-02 10:00:00"}, // Zero days Saurday (in the past)
		{"2025-04-04 00:00:00", "00:00", 2, "2025-04-07 00:00:00"}, // Friday to Monday (at midnight)
		{"2025-04-04 00:10:10", "00:00", 5, "2025-04-09 00:00:00"}, // Friday to Monday (at midnight)
		{"2024-12-31 21:01:01", "09:00", 1, "2025-01-01 09:00:00"}, // Tuesday to Wednesday (New Year)
		{"2023-12-29 09:00:00", "15:15", 1, "2024-01-01 15:15:00"}, // Friday to Monday (New Year)
		{"2032-02-28 00:00:01", "23:59", 1, "2032-03-01 23:59:00"}, // Saturday to Monday (Leap Year)
	}

	// Iterate through the test data
	for _, tt := range tests {
		ep, err := newExpireParams(tt.startDateTime)
		if err != nil {
			t.Fatal(err)
		}
		expectedResult, err := time.Parse(humanDateFmt, tt.expectedResult)
		if err != nil {
			t.Fatal(err)
		}
		nwd, err := ep.nextWeekday(tt.expiryTime, tt.expiryDays)
		if err != nil {
			t.Fatal(err)
		}
		if nwd != expectedResult {
			t.Errorf("Unexpected result using input \"%s\": Wanted=%s, Got=%s", tt.startDateTime, tt.expectedResult, nwd.Format(humanDateFmt))
		}
	}
}
