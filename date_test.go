package recurrence

import "testing"

func TestDayNumbersAndWeekdays(t *testing.T) {
	// 1970-01-01 was a Thursday, 2026-01-06 a Tuesday, 2000-02-29 a Tuesday.
	for _, c := range []struct{ y, m, d, want int }{
		{1970, 1, 1, 3}, {2026, 1, 6, 1}, {2000, 2, 29, 1}, {1, 1, 1, 0},
	} {
		if got := Weekday(c.y, c.m, c.d); got != c.want {
			t.Errorf("Weekday(%d, %d, %d) = %d, want %d", c.y, c.m, c.d, got, c.want)
		}
	}
	n := DayNumber(2024, 2, 29)
	if d := DateOfDayNumber(n); d.Year != 2024 || d.Month != 2 || d.Day != 29 {
		t.Errorf("DateOfDayNumber(DayNumber(2024-02-29)) = %v", d)
	}
	if d := DateOfDayNumber(n + 1); d.Month != 3 {
		t.Errorf("the day after 2024-02-29 is %v", d)
	}
	if got := DayNumber(2025, 1, 1) - DayNumber(2024, 1, 1); got != 366 {
		t.Errorf("2024 has %d days", got)
	}
	if e := DateOfDayNumber(DayNumber(9999, 12, 31)); e.Year != 9999 || e.Month != 12 || e.Day != 31 {
		t.Errorf("round trip of 9999-12-31 gave %v", e)
	}
}

func TestLeapYears(t *testing.T) {
	if !IsLeapYear(2024) || !IsLeapYear(2000) || IsLeapYear(1900) || IsLeapYear(2026) {
		t.Error("IsLeapYear does not follow the Gregorian rule")
	}
	if DaysInMonth(2024, 2) != 29 || DaysInMonth(2026, 2) != 28 || DaysInMonth(2026, 4) != 30 {
		t.Error("DaysInMonth is wrong")
	}
	if got := DayOfYear(2024, 12, 31); got != 366 {
		t.Errorf("DayOfYear(2024-12-31) = %d", got)
	}
}

func TestParseDateTime(t *testing.T) {
	for _, c := range []struct {
		in, want, basic string
		hasTime, utc    bool
	}{
		{"2026-01-06", "2026-01-06", "20260106", false, false},
		{"20260106T093000", "2026-01-06T09:30:00", "20260106T093000", true, false},
		{"2027-03-01T00:00:00Z", "2027-03-01T00:00:00", "20270301T000000", true, true},
		{"2026-01-06T09:30", "2026-01-06T09:30:00", "20260106T093000", true, false},
		{" 2026-01-06t09:30z ", "2026-01-06T09:30:00", "20260106T093000", true, true},
	} {
		p, err := ParseDateTime(c.in, "start")
		if err != nil {
			t.Errorf("ParseDateTime(%q): %v", c.in, err)
			continue
		}
		if p.Value.String() != c.want || p.Value.FormatBasic() != c.basic || p.Value.HasTime != c.hasTime || p.UTC != c.utc {
			t.Errorf("ParseDateTime(%q) = %v %s utc=%v", c.in, p.Value, p.Value.FormatBasic(), p.UTC)
		}
	}
}

func TestParseDateTimeRejectsImpossibleDates(t *testing.T) {
	for _, c := range []struct {
		in   string
		kind ErrorKind
		msg  string
	}{
		{"2026-02-29", Invalid, "start: 2026-02-29 is not a real date (day 29 of a 28-day month)"},
		{"2026-13-01", Invalid, "start: month 13 is not 1 to 12"},
		{"2026-1-6", Invalid, `start: "2026-1-6" has a non-digit where a digit belongs`},
		{"20260106T250000", Invalid, "start: hour 25 is not 0 to 23"},
		{"hello", Invalid, `start: "hello" is not a date like 2026-01-06 or 20260106`},
		{"", Invalid, "start: empty date"},
		{"2026-01-06Z", Invalid, `start: "2026-01-06Z" has a Z but no time`},
		{"0000-01-01", Invalid, "start: year 0 is outside 1 to 9999"},
		{"2026-01-06T09:3a", Invalid, `start: "09:3A" has a non-digit where a digit belongs`},
		{"2026-01-06T0930", Invalid, `start: "2026-01-06T0930" has a time that is not like 09:30:00 or 093000`},
		{"2026-01-06T09:30:60", Unsupported, "start: leap seconds (second 60) are not supported"},
	} {
		_, err := ParseDateTime(c.in, "start")
		e, ok := err.(*Error)
		if !ok || e.Kind != c.kind || e.Message != c.msg {
			t.Errorf("ParseDateTime(%q) error = %v, want %v %q", c.in, err, c.kind, c.msg)
		}
	}
}
