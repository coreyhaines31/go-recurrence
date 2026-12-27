package recurrence

import (
	"strings"
	"testing"
)

// Expected values come from python-dateutil 2.9 and the RFC 5545 examples (by way of the
// Blood version's tests), not from this code.

func joined(v []DateTime) string {
	s := make([]string, len(v))
	for i, d := range v {
		s[i] = d.String()
	}
	return strings.Join(s, " ")
}

func mustDate(t *testing.T, s string) DateTime {
	t.Helper()
	p, err := ParseDateTime(s, "test")
	if err != nil {
		t.Fatal(err)
	}
	return p.Value
}

func ptr(d DateTime) *DateTime { return &d }

func TestExpand(t *testing.T) {
	for _, c := range []struct {
		name, rule, start string
		max               int
		want              string
	}{
		{"every second Tuesday", "FREQ=WEEKLY;INTERVAL=2;BYDAY=TU", "2026-01-06", 5,
			"2026-01-06 2026-01-20 2026-02-03 2026-02-17 2026-03-03"},
		{"second Tuesday of the month", "FREQ=MONTHLY;BYDAY=2TU;COUNT=4", "2026-01-01", 0,
			"2026-01-13 2026-02-10 2026-03-10 2026-04-14"},
		{"fourth Thursday of November", "FREQ=YEARLY;BYMONTH=11;BYDAY=4TH", "2026-01-01", 3,
			"2026-11-26 2027-11-25 2028-11-23"},
		{"COUNT limits the rule", "FREQ=DAILY;COUNT=10", "2026-01-30", 0,
			"2026-01-30 2026-01-31 2026-02-01 2026-02-02 2026-02-03 2026-02-04 2026-02-05 2026-02-06 2026-02-07 2026-02-08"},
		{"max smaller than COUNT wins", "FREQ=DAILY;COUNT=10", "2026-01-30", 2, "2026-01-30 2026-01-31"},
		{"COUNT smaller than max wins", "FREQ=DAILY;COUNT=3", "2026-01-30", 50, "2026-01-30 2026-01-31 2026-02-01"},
		{"UNTIL compares the time of day at midnight", "FREQ=WEEKLY;UNTIL=20270301T000000Z", "2027-02-01T00:00:00", 0,
			"2027-02-01T00:00:00 2027-02-08T00:00:00 2027-02-15T00:00:00 2027-02-22T00:00:00 2027-03-01T00:00:00"},
		{"UNTIL compares the time of day at nine", "FREQ=WEEKLY;UNTIL=20270301T000000Z", "2027-02-01T09:00:00", 0,
			"2027-02-01T09:00:00 2027-02-08T09:00:00 2027-02-15T09:00:00 2027-02-22T09:00:00"},
		{"a date UNTIL includes the whole day", "FREQ=WEEKLY;UNTIL=20270301", "2027-02-01T09:00:00", 0,
			"2027-02-01T09:00:00 2027-02-08T09:00:00 2027-02-15T09:00:00 2027-02-22T09:00:00 2027-03-01T09:00:00"},
		{"monthly on the 31st skips short months", "FREQ=MONTHLY;COUNT=7", "2026-01-31", 0,
			"2026-01-31 2026-03-31 2026-05-31 2026-07-31 2026-08-31 2026-10-31 2026-12-31"},
		{"BYMONTHDAY=31 skips short months", "FREQ=MONTHLY;BYMONTHDAY=31", "2026-01-01", 3, "2026-01-31 2026-03-31 2026-05-31"},
		{"the last day of the month includes February 29", "FREQ=MONTHLY;BYMONTHDAY=-1", "2024-01-31", 3,
			"2024-01-31 2024-02-29 2024-03-31"},
		{"February 29 yearly", "FREQ=YEARLY", "2024-02-29", 3, "2024-02-29 2028-02-29 2032-02-29"},
		{"February 29 yearly skips 2100", "FREQ=YEARLY", "2096-02-29", 3, "2096-02-29 2104-02-29 2108-02-29"},
		// RFC 5545 section 3.8.5.3: the same rule with WKST=MO and WKST=SU.
		{"WKST=MO", "FREQ=WEEKLY;INTERVAL=2;COUNT=4;BYDAY=TU,SU;WKST=MO", "1997-08-05", 0,
			"1997-08-05 1997-08-10 1997-08-19 1997-08-24"},
		{"WKST=SU", "FREQ=WEEKLY;INTERVAL=2;COUNT=4;BYDAY=TU,SU;WKST=SU", "1997-08-05", 0,
			"1997-08-05 1997-08-17 1997-08-19 1997-08-31"},
		{"BYSETPOS picks the last weekday of the month", "FREQ=MONTHLY;BYDAY=MO,TU,WE,TH,FR;BYSETPOS=-1", "2026-01-01", 3,
			"2026-01-30 2026-02-27 2026-03-31"},
		{"BYWEEKNO", "FREQ=YEARLY;BYWEEKNO=20;BYDAY=MO", "1997-01-01", 3, "1997-05-12 1998-05-11 1999-05-17"},
		{"BYWEEKNO first and last weeks", "FREQ=YEARLY;BYWEEKNO=1,-1;BYDAY=MO,SU", "2026-01-01", 8,
			"2026-01-04 2026-12-28 2027-01-03 2027-01-04 2027-01-10 2027-12-27 2028-01-02 2028-01-03"},
		{"BYYEARDAY", "FREQ=YEARLY;INTERVAL=3;BYYEARDAY=1,100,200", "1997-01-01", 5,
			"1997-01-01 1997-04-10 1997-07-19 2000-01-01 2000-04-09"},
		{"yearly -1SU counts within the year", "FREQ=YEARLY;BYDAY=-1SU", "2026-01-01", 2, "2026-12-27 2027-12-26"},
		{"yearly 20MO counts within the year", "FREQ=YEARLY;BYDAY=20MO", "2026-01-01", 2, "2026-05-18 2027-05-17"},
		{"Tuesday the 13th every other month", "FREQ=MONTHLY;INTERVAL=2;BYDAY=TU;BYMONTHDAY=13", "2026-01-01", 3,
			"2026-01-13 2027-07-13 2029-03-13"},
		{"hourly", "FREQ=HOURLY;INTERVAL=3", "2026-01-01T22:00:00", 3,
			"2026-01-01T22:00:00 2026-01-02T01:00:00 2026-01-02T04:00:00"},
		{"minutely with BYHOUR", "FREQ=MINUTELY;INTERVAL=20;BYHOUR=9,10", "2026-01-01T09:00:00", 7,
			"2026-01-01T09:00:00 2026-01-01T09:20:00 2026-01-01T09:40:00 2026-01-01T10:00:00 2026-01-01T10:20:00 2026-01-01T10:40:00 2026-01-02T09:00:00"},
		{"daily with BYHOUR and BYMINUTE", "FREQ=DAILY;BYHOUR=9,17;BYMINUTE=30", "2026-01-01T00:00:00", 3,
			"2026-01-01T09:30:00 2026-01-01T17:30:00 2026-01-02T09:30:00"},
		{"secondly with BYMINUTE", "FREQ=SECONDLY;INTERVAL=45;BYMINUTE=0", "2026-01-01T09:00:00", 4,
			"2026-01-01T09:00:00 2026-01-01T09:00:45 2026-01-01T10:00:00 2026-01-01T10:00:45"},
		{"a rule that never matches stops after year 9999", "FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=30", "2026-01-01", 1, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Expand(c.rule, c.start, Options{Max: c.max})
			if err != nil {
				t.Fatal(err)
			}
			if joined(got) != c.want {
				t.Errorf("got  %s\nwant %s", joined(got), c.want)
			}
		})
	}
}

func TestLastFridayThroughEndDate(t *testing.T) {
	r, err := Parse("FREQ=MONTHLY;BYDAY=-1FR")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Occurrences(r, mustDate(t, "2026-01-01"), Options{End: ptr(mustDate(t, "2026-12-31"))})
	if err != nil {
		t.Fatal(err)
	}
	want := "2026-01-30 2026-02-27 2026-03-27 2026-04-24 2026-05-29 2026-06-26 2026-07-31 2026-08-28 2026-09-25 2026-10-30 2026-11-27 2026-12-25"
	if joined(got) != want {
		t.Errorf("got %s", joined(got))
	}
}

func TestExDateAndRDate(t *testing.T) {
	r, err := Parse("FREQ=WEEKLY;BYDAY=TU")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Occurrences(r, mustDate(t, "2026-01-06"), Options{
		Max:     4,
		ExDates: []DateTime{mustDate(t, "2026-01-13")},
		RDates:  []DateTime{mustDate(t, "2026-01-08"), mustDate(t, "2025-12-01")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "2026-01-06 2026-01-08 2026-01-20 2026-01-27"; joined(got) != want {
		t.Errorf("got %s, want %s", joined(got), want)
	}
}

func TestAfterStillCountsFromTheStart(t *testing.T) {
	r, err := Parse("FREQ=DAILY;COUNT=5")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Occurrences(r, mustDate(t, "2026-03-01"), Options{After: ptr(mustDate(t, "2026-03-03"))})
	if err != nil {
		t.Fatal(err)
	}
	if want := "2026-03-04 2026-03-05"; joined(got) != want {
		t.Errorf("got %s, want %s", joined(got), want)
	}
}

func TestExpandErrors(t *testing.T) {
	for _, c := range []struct {
		name, rule, start string
		opts              Options
		want              ErrorKind
	}{
		{"no limit", "FREQ=WEEKLY;BYDAY=TU", "2026-01-06", Options{}, MissingLimit},
		{"no limit, secondly", "FREQ=SECONDLY", "2026-01-06T00:00:00", Options{}, MissingLimit},
		{"never matches", "FREQ=MONTHLY;BYMONTH=2;BYMONTHDAY=30", "2026-01-01", Options{Max: 1, ScanLimit: 1000}, ScanLimit},
		{"max too large", "FREQ=DAILY", "2026-01-01", Options{Max: MaxOccurrences + 1}, TooMany},
		{"more than the limit after EXDATE", "FREQ=DAILY;UNTIL=99991231", "2026-01-06", Options{ExDates: []DateTime{{Year: 2026, Month: 1, Day: 6}}}, TooMany},
		{"hourly from a date", "FREQ=HOURLY;COUNT=2", "2026-01-01", Options{}, Invalid},
		{"BYHOUR from a date", "FREQ=DAILY;BYHOUR=9;COUNT=2", "2026-01-01", Options{}, Invalid},
		{"UTC start", "FREQ=DAILY;COUNT=2", "2026-01-01T09:00:00Z", Options{}, Unsupported},
		{"impossible start", "FREQ=DAILY;COUNT=2", "2026-02-30", Options{}, Invalid},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := Expand(c.rule, c.start, c.opts)
			if k, ok := kindOf(err); !ok || k != c.want {
				t.Errorf("error = %v, want kind %v", err, c.want)
			}
		})
	}
}
