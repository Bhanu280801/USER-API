package models

import (
	"testing"
	"time"
)

func TestCalculateAgeAt(t *testing.T) {
	tests := []struct {
		name     string
		dob      time.Time
		now      time.Time
		expected int
	}{
		{
			name:     "birthday already passed this year",
			dob:      time.Date(1990, 1, 15, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
			expected: 36,
		},
		{
			name:     "birthday not yet passed this year",
			dob:      time.Date(1990, 12, 25, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
			expected: 35,
		},
		{
			name:     "birthday is today",
			dob:      time.Date(1990, 6, 16, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
			expected: 36,
		},
		{
			name:     "leap year born on Feb 29 - after birthday",
			dob:      time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
			expected: 26,
		},
		{
			name:     "leap year born on Feb 29 - before birthday in non-leap year",
			dob:      time.Date(2000, 2, 29, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC),
			expected: 25,
		},
		{
			name:     "newborn - born today",
			dob:      time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
			expected: 0,
		},
		{
			name:     "one year old - exactly one year",
			dob:      time.Date(2025, 6, 16, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
			expected: 1,
		},
		{
			name:     "one day before first birthday",
			dob:      time.Date(2025, 6, 17, 0, 0, 0, 0, time.UTC),
			now:      time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
			expected: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateAgeAt(tc.dob, tc.now)
			if got != tc.expected {
				t.Errorf("CalculateAgeAt(%v, %v) = %d, want %d",
					tc.dob.Format("2006-01-02"),
					tc.now.Format("2006-01-02"),
					got, tc.expected,
				)
			}
		})
	}
}
