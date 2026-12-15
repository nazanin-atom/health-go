package reports

import (
	"testing"
	"time"
)

func TestJalaliDate(t *testing.T) {
	cases := []struct {
		gregorian time.Time
		want      string
	}{
		{time.Date(2024, time.March, 20, 0, 0, 0, 0, time.UTC), "1403/01/01"},
		{time.Date(2025, time.March, 21, 0, 0, 0, 0, time.UTC), "1404/01/01"},
		{time.Date(2025, time.September, 27, 0, 0, 0, 0, time.UTC), "1404/07/05"},
	}

	for _, tc := range cases {
		if got := jalaliDate(tc.gregorian); got != tc.want {
			t.Errorf("jalaliDate(%s) = %q, want %q", tc.gregorian.Format(time.DateOnly), got, tc.want)
		}
	}
}
