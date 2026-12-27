package recurrence

import (
	"fmt"
	"strings"
)

// MinYear is the earliest year the library accepts.
const MinYear = 1

// MaxYear is the latest year the library accepts. Expansion stops after this year.
const MaxYear = 9999

// DateTime is a local date or date-time with no time zone, which RFC 5545 calls
// "floating" time.
type DateTime struct {
	Year   int
	Month  int
	Day    int
	Hour   int
	Minute int
	Second int
	// HasTime is false for a DATE value (no time of day) and true for a DATE-TIME value.
	HasTime bool
}

// IsLeapYear reports whether year has a February 29.
func IsLeapYear(year int) bool {
	return (year%4 == 0 && year%100 != 0) || year%400 == 0
}

// DaysInMonth returns the number of days in month (1 to 12) of year.
func DaysInMonth(year, month int) int {
	switch month {
	case 2:
		if IsLeapYear(year) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	default:
		return 31
	}
}

// DaysInYear returns 365, or 366 in a leap year.
func DaysInYear(year int) int {
	if IsLeapYear(year) {
		return 366
	}
	return 365
}

// DayNumber returns a number that grows by one each day. Day 0 is 0000-03-01, so every
// supported date has a positive day number.
func DayNumber(year, month, day int) int {
	y := year
	if month <= 2 {
		y--
	}
	era := y / 400
	yoe := y - era*400
	mp := month - 3
	if month <= 2 {
		mp = month + 9
	}
	doy := (153*mp+2)/5 + day - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe
}

// DateOfDayNumber returns the date (with no time of day) of a day number from DayNumber.
func DateOfDayNumber(n int) DateTime {
	era := n / 146097
	doe := n - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	day := doy - (153*mp+2)/5 + 1
	month := mp + 3
	if mp >= 10 {
		month = mp - 9
	}
	year := yoe + era*400
	if month <= 2 {
		year++
	}
	return DateTime{Year: year, Month: month, Day: day}
}

// WeekdayOfDayNumber returns the weekday of a day number: 0 is Monday and 6 is Sunday.
func WeekdayOfDayNumber(n int) int {
	return (n + 2) % 7
}

// Weekday returns the weekday of a date: 0 is Monday and 6 is Sunday.
func Weekday(year, month, day int) int {
	return WeekdayOfDayNumber(DayNumber(year, month, day))
}

// DayOfYear returns the day of the year, 1 for January 1.
func DayOfYear(year, month, day int) int {
	return DayNumber(year, month, day) - DayNumber(year, 1, 1) + 1
}

// Days returns the day number of d's date.
func (d DateTime) Days() int {
	return DayNumber(d.Year, d.Month, d.Day)
}

// Key returns a number that orders values by date and time: the seconds since
// 0000-03-01 00:00:00.
func (d DateTime) Key() int64 {
	return int64(d.Days())*86400 + int64(d.Hour)*3600 + int64(d.Minute)*60 + int64(d.Second)
}

// DateTimeFromKey returns the date-time at key seconds (see DateTime.Key).
func DateTimeFromKey(key int64) DateTime {
	d := DateOfDayNumber(int(key / 86400))
	s := int(key % 86400)
	d.Hour, d.Minute, d.Second = s/3600, s%3600/60, s%60
	d.HasTime = true
	return d
}

// Weekday returns the weekday of d: 0 is Monday and 6 is Sunday.
func (d DateTime) Weekday() int {
	return WeekdayOfDayNumber(d.Days())
}

// String returns ISO 8601 extended text: 2026-01-06 for a date, 2026-01-06T09:30:00 for a
// date-time.
func (d DateTime) String() string {
	if d.HasTime {
		return fmt.Sprintf("%04d-%02d-%02dT%02d:%02d:%02d", d.Year, d.Month, d.Day, d.Hour, d.Minute, d.Second)
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// FormatBasic returns RFC 5545 basic text: 20260106 for a date, 20260106T093000 for a
// date-time.
func (d DateTime) FormatBasic() string {
	if d.HasTime {
		return fmt.Sprintf("%04d%02d%02dT%02d%02d%02d", d.Year, d.Month, d.Day, d.Hour, d.Minute, d.Second)
	}
	return fmt.Sprintf("%04d%02d%02d", d.Year, d.Month, d.Day)
}

// Validate checks that the fields of d name a real date and time in a supported year.
// what names the value in the error message, such as "start".
func (d DateTime) Validate(what string) error {
	switch {
	case d.Year < MinYear || d.Year > MaxYear:
		return invalidf("%s: year %d is outside %d to %d", what, d.Year, MinYear, MaxYear)
	case d.Month < 1 || d.Month > 12:
		return invalidf("%s: month %d is not 1 to 12", what, d.Month)
	case d.Day < 1 || d.Day > DaysInMonth(d.Year, d.Month):
		return invalidf("%s: %s is not a real date (day %d of a %d-day month)", what, d, d.Day, DaysInMonth(d.Year, d.Month))
	case d.Hour < 0 || d.Hour > 23:
		return invalidf("%s: hour %d is not 0 to 23", what, d.Hour)
	case d.Minute < 0 || d.Minute > 59:
		return invalidf("%s: minute %d is not 0 to 59", what, d.Minute)
	case d.Second == 60:
		return &Error{Kind: Unsupported, Message: what + ": leap seconds (second 60) are not supported"}
	case d.Second < 0 || d.Second > 59:
		return invalidf("%s: second %d is not 0 to 59", what, d.Second)
	}
	return nil
}

// Parsed is the result of ParseDateTime: the value and whether it ended in Z (UTC).
type Parsed struct {
	Value DateTime
	UTC   bool
}

// digits reads the decimal number in s[from:from+n].
func digits(s string, from, n int, what string) (int, error) {
	if from+n > len(s) {
		return 0, invalidf("%s: \"%s\" is too short", what, s)
	}
	v := 0
	for i := from; i < from+n; i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, invalidf("%s: \"%s\" has a non-digit where a digit belongs", what, s)
		}
		v = v*10 + int(c-'0')
	}
	return v, nil
}

// ParseDateTime parses 2026-01-06, 20260106, 2026-01-06T09:30:00, 2026-01-06T09:30, or
// 20260106T093000, with an optional trailing Z. A lowercase t or z also works. what names
// the value in error messages, such as "start".
func ParseDateTime(text, what string) (Parsed, error) {
	s := asciiUpper(strings.TrimSpace(text))
	if s == "" {
		return Parsed{}, invalidf("%s: empty date", what)
	}
	body, utc := strings.CutSuffix(s, "Z")
	datePart, timePart, hasTime := strings.Cut(body, "T")

	var d DateTime
	var err error
	field := func(p string, from, n int) int {
		if err != nil {
			return 0
		}
		var v int
		v, err = digits(p, from, n, what)
		return v
	}
	switch {
	case len(datePart) == 10 && datePart[4] == '-' && datePart[7] == '-':
		d.Year, d.Month, d.Day = field(datePart, 0, 4), field(datePart, 5, 2), field(datePart, 8, 2)
	case len(datePart) == 8:
		d.Year, d.Month, d.Day = field(datePart, 0, 4), field(datePart, 4, 2), field(datePart, 6, 2)
	default:
		return Parsed{}, invalidf("%s: \"%s\" is not a date like 2026-01-06 or 20260106", what, text)
	}
	if err != nil {
		return Parsed{}, err
	}
	if hasTime {
		n := len(timePart)
		switch {
		case n == 8 && timePart[2] == ':' && timePart[5] == ':':
			d.Hour, d.Minute, d.Second = field(timePart, 0, 2), field(timePart, 3, 2), field(timePart, 6, 2)
		case n == 5 && timePart[2] == ':':
			d.Hour, d.Minute = field(timePart, 0, 2), field(timePart, 3, 2)
		case n == 6:
			d.Hour, d.Minute, d.Second = field(timePart, 0, 2), field(timePart, 2, 2), field(timePart, 4, 2)
		default:
			return Parsed{}, invalidf("%s: \"%s\" has a time that is not like 09:30:00 or 093000", what, text)
		}
		if err != nil {
			return Parsed{}, err
		}
	} else if utc {
		return Parsed{}, invalidf("%s: \"%s\" has a Z but no time", what, text)
	}
	d.HasTime = hasTime
	if err := d.Validate(what); err != nil {
		return Parsed{}, err
	}
	return Parsed{Value: d, UTC: utc}, nil
}

// asciiUpper uppercases ASCII letters only, leaving every other byte as it is.
func asciiUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'a' <= c && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return string(b)
}
