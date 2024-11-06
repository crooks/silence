package main

import (
	"gitlab/silence/config"
	"testing"
	"time"
)

func TestBadNewExpireParams(t *testing.T) {
	_, err := newExpireParams("202a-11-05 12:34:56")
	if err == nil {
		t.Error("Unexpected nil error when parsing bad date")
	}

}

func TestDuration(t *testing.T) {
	// Create a list of test data.
	var tests = []struct {
		startDateTime  string
		duration       string
		weekday        bool
		expectedResult string
		shouldPass     bool
	}{
		{"2024-11-05 15:05:35", "1h", false, "2024-11-05 16:05:35", true},
		{"2024-11-06 10:15:00", "25h30m", false, "2024-11-07 11:45:00", true},
		{"2024-11-09 13:14:15", "1h", true, "2024-11-11 14:14:15", true}, // Saturday, weekday expiry
		{"2024-11-10 14:15:16", "1x", true, "failure", false},
	}

	// Iterate through the test data
	for _, tt := range tests {
		ep, err := newExpireParams(tt.startDateTime)
		if err != nil {
			t.Fatal(err)
		}
		end, err := ep.addDuration(tt.duration, tt.weekday)
		if err != nil && tt.shouldPass {
			t.Errorf("Unexpected failure during addDuration: %v", err)
			continue
		}
		if err == nil && !tt.shouldPass {
			t.Errorf("Bad input in %s: Failed to trigger an error", tt.startDateTime)
			continue
		}
		if err != nil && !tt.shouldPass {
			continue
		}
		t.Log(err, tt.duration, tt.shouldPass)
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
		{"2024-11-02 10:00:10", "1:0:1", 1, false},
		{"2024-11-03 00:00:01", "100:15", 1, false},
		{"2024-11-04 00:01:00", "10:61", 2, false},
		{"2024-11-05 10:10:00", "10:00", 0, true},
		{"2024-11-06 23:59:59", "00:00", 1, true},
		{"2024-11-07 10:15:15", "24:15", 1, false},
		{"2024-11-08 10:15:15", "2a:15", 1, false},
		{"2024-11-09 10:15:15", "23:1a", 1, false},
	}

	// Iterate through the test data
	for _, tt := range tests {
		ep, err := newExpireParams(tt.startDateTime)
		if err != nil {
			t.Fatal(err)
		}
		_, err = ep.nextDay(tt.expiryTime, tt.expireDays)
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

func TestFlagHandler(t *testing.T) {
	// Create a list of test data.
	var tests = []struct {
		testFlags      config.Flags
		expectedResult string
	}{
		{
			testFlags: config.Flags{
				StartTime:  "2024-11-06 09:00:00",
				ExpireTime: "10:00",
				ExpireDays: 1,
			},
			expectedResult: "2024-11-07 10:00:00",
		},
		{
			testFlags: config.Flags{
				StartTime: "2024-11-06 09:00:00",
				Duration:  "1h30m30s",
			},
			expectedResult: "2024-11-06 10:30:30",
		},
		{
			testFlags: config.Flags{
				StartTime:  "2024-11-06 09:00:00",
				ExpireTime: "10:00",
				ExpireDays: 1,
				Weekday:    true,
			},
			expectedResult: "2024-11-07 10:00:00",
		},
	}

	for _, tt := range tests {
		expire, err := flagHandler(&tt.testFlags)
		if err != nil {
			t.Fatal(err)
		}
		expectedExpire, err := time.Parse(humanDateFmt, tt.expectedResult)
		if err != nil {
			t.Fatal(err)
		}
		if expire != expectedExpire {
			t.Errorf("%s: Unexpected result. Wanted=%s, Got=%s", tt.testFlags.StartTime, tt.expectedResult, expire.Format(humanDateFmt))
		}
	}
}
