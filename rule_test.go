package recurrence

import (
	"errors"
	"testing"
)

func kindOf(err error) (ErrorKind, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e.Kind, true
	}
	return 0, false
}

func TestParseEverySecondTuesday(t *testing.T) {
	a, err := Parse("FREQ=WEEKLY;INTERVAL=2;BYDAY=TU")
	if err != nil {
		t.Fatal(err)
	}
	if a.Freq != Weekly || a.Interval != 2 || len(a.ByDay) != 1 || a.ByDay[0] != (WeekdayNum{Weekday: 1}) {
		t.Errorf("Parse gave %+v", a)
	}
	b, err := Parse("RRULE:freq=weekly;interval=2;byday=tu")
	if err != nil {
		t.Fatal(err)
	}
	if got := b.String(); got != "FREQ=WEEKLY;INTERVAL=2;BYDAY=TU" {
		t.Errorf("String() = %q", got)
	}
}

func TestParseOrdinalsMonthDaysAndUntil(t *testing.T) {
	a, err := Parse("FREQ=MONTHLY;BYDAY=-1FR")
	if err != nil || a.ByDay[0] != (WeekdayNum{Ordinal: -1, Weekday: 4}) {
		t.Errorf("-1FR: %+v %v", a.ByDay, err)
	}
	b, err := Parse("FREQ=YEARLY;BYMONTH=11;BYDAY=4TH")
	if err != nil || b.ByMonth[0] != 11 || b.ByDay[0] != (WeekdayNum{Ordinal: 4, Weekday: 3}) {
		t.Errorf("4TH: %+v %v", b, err)
	}
	c, err := Parse("FREQ=WEEKLY;UNTIL=20270301T000000Z")
	if err != nil {
		t.Fatal(err)
	}
	if u := c.Until; u == nil || !c.UntilUTC || u.Year != 2027 || u.Month != 3 || !u.HasTime {
		t.Errorf("UNTIL: %+v", c)
	}
	if got := c.String(); got != "FREQ=WEEKLY;UNTIL=20270301T000000Z" {
		t.Errorf("String() = %q", got)
	}
	d, err := Parse("FREQ=MONTHLY;BYMONTHDAY=-1,1,15,1;WKST=SU")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.ByMonthDay) != 3 || d.ByMonthDay[0] != -1 || d.Wkst != 6 {
		t.Errorf("BYMONTHDAY: %+v", d)
	}
	if got := d.String(); got != "FREQ=MONTHLY;BYMONTHDAY=-1,1,15;WKST=SU" {
		t.Errorf("String() = %q", got)
	}
	e, err := Parse("FREQ=MONTHLY;BYDAY=+2TU,-1MO,2TU,MO")
	if err != nil {
		t.Fatal(err)
	}
	if got := e.String(); got != "FREQ=MONTHLY;BYDAY=-1MO,MO,2TU" {
		t.Errorf("String() = %q", got)
	}
}

func TestParseRejectsInvalidRules(t *testing.T) {
	for _, r := range []string{
		"",
		"INTERVAL=2",
		"FREQ=FORTNIGHTLY",
		"FREQ=DAILY;INTERVAL=0",
		"FREQ=DAILY;COUNT=0",
		"FREQ=DAILY;COUNT=ten",
		"FREQ=DAILY;COUNT=3;UNTIL=20270101",
		"FREQ=DAILY;FREQ=WEEKLY",
		"FREQ=WEEKLY;BYDAY=XX",
		"FREQ=WEEKLY;BYDAY=2TU",
		"FREQ=MONTHLY;BYDAY=0TU",
		"FREQ=MONTHLY;BYMONTHDAY=32",
		"FREQ=MONTHLY;BYMONTHDAY=0",
		"FREQ=YEARLY;BYMONTH=13",
		"FREQ=DAILY;BYHOUR=24",
		"FREQ=MONTHLY;BYWEEKNO=1",
		"FREQ=WEEKLY;BYMONTHDAY=1",
		"FREQ=MONTHLY;BYYEARDAY=1",
		"FREQ=YEARLY;BYWEEKNO=1;BYDAY=1MO",
		"FREQ=DAILY;BYSETPOS=1",
		"FREQ=DAILY;UNTIL=20270230",
		"FREQ=DAILY;BOGUS=1",
		"FREQ=DAILY;INTERVAL",
		"FREQ=DAILY;WKST=XY",
	} {
		_, err := Parse(r)
		if k, ok := kindOf(err); !ok || k != Invalid {
			t.Errorf("Parse(%q) error = %v, want an Invalid error", r, err)
		}
	}
}

func TestParseErrorMessages(t *testing.T) {
	for _, c := range []struct{ in, msg string }{
		{"", "empty rule: expected something like FREQ=WEEKLY;BYDAY=TU"},
		{"INTERVAL=2", "FREQ is required"},
		{"freq=fortnightly", `FREQ: "FORTNIGHTLY" is not SECONDLY, MINUTELY, HOURLY, DAILY, WEEKLY, MONTHLY or YEARLY`},
		{"FREQ=DAILY;COUNT=3;UNTIL=20270101", "COUNT and UNTIL cannot both be given"},
		{"FREQ=DAILY;freq=WEEKLY", "FREQ appears more than once"},
		{"FREQ=MONTHLY;BYMONTHDAY=32", "BYMONTHDAY: 32 is out of range (1 to 31 or -31 to -1)"},
		{"FREQ=DAILY;BYHOUR=24", "BYHOUR: 24 is out of range (0 to 23)"},
		{"FREQ=DAILY;INTERVAL=10000000000", "INTERVAL: 10000000000 is too large"},
		{"FREQ=DAILY;;COUNT=2", `"" is not NAME=VALUE`},
		{"FREQ=MONTHLY;BYDAY=54TU", `BYDAY: ordinal 54 in "54TU" must be 1 to 53 or -53 to -1`},
		{"FREQ=MONTHLY;BYYEARDAY=1", "BYYEARDAY is not allowed with FREQ=MONTHLY"},
	} {
		_, err := Parse(c.in)
		if err == nil || err.Error() != c.msg {
			t.Errorf("Parse(%q) error = %v, want %q", c.in, err, c.msg)
		}
	}
}

func TestParseRejectsUnsupportedParts(t *testing.T) {
	for _, r := range []string{
		"RSCALE=HEBREW;FREQ=YEARLY",
		"FREQ=MONTHLY;SKIP=FORWARD",
		"FREQ=YEARLY;BYEASTER=0",
		"FREQ=DAILY;X-NAME=1",
		"FREQ=MINUTELY;BYSECOND=60",
		"FREQ=YEARLY;BYMONTH=5L",
	} {
		_, err := Parse(r)
		if k, ok := kindOf(err); !ok || k != Unsupported {
			t.Errorf("Parse(%q) error = %v, want an Unsupported error", r, err)
		}
	}
}
