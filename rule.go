package recurrence

import (
	"slices"
	"strconv"
	"strings"
)

// Freq is how often a rule repeats (the FREQ part).
type Freq int

// The frequencies, from the shortest period to the longest.
const (
	Secondly Freq = iota
	Minutely
	Hourly
	Daily
	Weekly
	Monthly
	Yearly
)

var freqNames = [...]string{"SECONDLY", "MINUTELY", "HOURLY", "DAILY", "WEEKLY", "MONTHLY", "YEARLY"}

// String returns the RFC 5545 spelling, such as "WEEKLY".
func (f Freq) String() string {
	if f < Secondly || f > Yearly {
		return "Freq(" + strconv.Itoa(int(f)) + ")"
	}
	return freqNames[f]
}

// Rank returns 0 for Secondly up to 6 for Yearly, so a larger rank is a longer period.
func (f Freq) Rank() int { return int(f) }

// WeekdayCodes are the two-letter RFC 5545 weekday codes, Monday first.
var WeekdayCodes = [7]string{"MO", "TU", "WE", "TH", "FR", "SA", "SU"}

// WeekdayNum is one BYDAY entry: a weekday (0 is Monday) and an optional ordinal such as
// 2 in 2TU or -1 in -1FR. An ordinal of 0 means every such weekday.
type WeekdayNum struct {
	Ordinal int
	Weekday int
}

// Rule is a parsed recurrence rule. Parse returns every list sorted and without
// duplicates.
type Rule struct {
	Freq Freq
	// Interval is the INTERVAL part. Parse sets it to 1 when the rule has none; a value
	// below 1 is treated as 1.
	Interval int
	// Count is the COUNT part, or 0 when the rule has none.
	Count int
	// Until is the UNTIL part, or nil when the rule has none.
	Until *DateTime
	// UntilUTC is true when UNTIL was written with a trailing Z. v1 compares it as
	// local time.
	UntilUTC   bool
	BySecond   []int
	ByMinute   []int
	ByHour     []int
	ByDay      []WeekdayNum
	ByMonthDay []int
	ByYearDay  []int
	ByWeekNo   []int
	ByMonth    []int
	BySetPos   []int
	// Wkst is the week start (WKST), 0 for Monday (the default) to 6 for Sunday.
	Wkst int
}

// parseInt reads an optionally signed decimal integer.
func parseInt(text, part string) (int, error) {
	if text == "" {
		return 0, invalidf("%s: empty number", part)
	}
	digits, neg := text, false
	if c := text[0]; c == '+' || c == '-' {
		digits, neg = text[1:], c == '-'
	}
	if digits == "" {
		return 0, invalidf("%s: \"%s\" is not a number", part, text)
	}
	v := 0
	for i := 0; i < len(digits); i++ {
		c := digits[i]
		if c < '0' || c > '9' {
			return 0, invalidf("%s: \"%s\" is not a number", part, text)
		}
		if v > 100_000_000 {
			return 0, invalidf("%s: %s is too large", part, text)
		}
		v = v*10 + int(c-'0')
	}
	if neg {
		return -v, nil
	}
	return v, nil
}

// parseIntList parses a comma list of integers, each in lo..hi and, when nonzero, not 0.
// The result is sorted and has no duplicates.
func parseIntList(text, part string, lo, hi int, nonzero bool) ([]int, error) {
	var out []int
	for _, item := range strings.Split(text, ",") {
		v, err := parseInt(strings.TrimSpace(item), part)
		if err != nil {
			return nil, err
		}
		if v < lo || v > hi || (nonzero && v == 0) {
			if nonzero {
				return nil, invalidf("%s: %d is out of range (1 to %d or -%d to -1)", part, v, hi, hi)
			}
			return nil, invalidf("%s: %d is out of range (%d to %d)", part, v, lo, hi)
		}
		out = append(out, v)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

func parseWeekday(text, part string) (int, error) {
	if i := slices.Index(WeekdayCodes[:], text); i >= 0 {
		return i, nil
	}
	return 0, invalidf("%s: \"%s\" is not a weekday (MO, TU, WE, TH, FR, SA or SU)", part, text)
}

func parseByDay(text string) ([]WeekdayNum, error) {
	var out []WeekdayNum
	for _, raw := range strings.Split(text, ",") {
		item := strings.TrimSpace(raw)
		if len(item) < 2 {
			return nil, invalidf("BYDAY: \"%s\" is not a weekday like TU, 2TU or -1FR", item)
		}
		num, code := item[:len(item)-2], item[len(item)-2:]
		wd, err := parseWeekday(code, "BYDAY")
		if err != nil {
			return nil, err
		}
		wn := WeekdayNum{Weekday: wd}
		if num != "" {
			if wn.Ordinal, err = parseInt(num, "BYDAY"); err != nil {
				return nil, err
			}
			if wn.Ordinal == 0 || wn.Ordinal < -53 || wn.Ordinal > 53 {
				return nil, invalidf("BYDAY: ordinal %d in \"%s\" must be 1 to 53 or -53 to -1", wn.Ordinal, item)
			}
		}
		if !slices.Contains(out, wn) {
			out = append(out, wn)
		}
	}
	slices.SortFunc(out, func(a, b WeekdayNum) int {
		return (a.Weekday*200 + a.Ordinal) - (b.Weekday*200 + b.Ordinal)
	})
	return out, nil
}

// Parse parses an RRULE value such as FREQ=MONTHLY;BYDAY=-1FR, with or without a leading
// RRULE:. Part names and values are case-insensitive. Unknown parts, repeated parts,
// out-of-range values and combinations RFC 5545 forbids fail with Invalid; known parts
// that v1 does not implement fail with Unsupported.
func Parse(text string) (Rule, error) {
	s := asciiUpper(strings.TrimSpace(text))
	s = strings.TrimPrefix(s, "RRULE:")
	s = strings.TrimSuffix(s, ";")
	if s == "" {
		return Rule{}, invalidf("empty rule: expected something like FREQ=WEEKLY;BYDAY=TU")
	}
	rule := Rule{Freq: Daily, Interval: 1}
	var seen []string
	hasFreq := false
	for _, part := range strings.Split(s, ";") {
		name, value, ok := strings.Cut(part, "=")
		if !ok {
			return Rule{}, invalidf("\"%s\" is not NAME=VALUE", part)
		}
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if name == "" {
			return Rule{}, invalidf("\"%s\" has no part name", part)
		}
		if slices.Contains(seen, name) {
			return Rule{}, invalidf("%s appears more than once", name)
		}
		seen = append(seen, name)
		if value == "" {
			return Rule{}, invalidf("%s has an empty value", name)
		}
		var err error
		switch {
		case name == "FREQ":
			i := slices.Index(freqNames[:], value)
			if i < 0 {
				return Rule{}, invalidf("FREQ: \"%s\" is not SECONDLY, MINUTELY, HOURLY, DAILY, WEEKLY, MONTHLY or YEARLY", value)
			}
			rule.Freq, hasFreq = Freq(i), true
		case name == "INTERVAL":
			if rule.Interval, err = parseInt(value, "INTERVAL"); err == nil && rule.Interval < 1 {
				err = invalidf("INTERVAL must be 1 or more, not %d", rule.Interval)
			}
		case name == "COUNT":
			if rule.Count, err = parseInt(value, "COUNT"); err == nil && rule.Count < 1 {
				err = invalidf("COUNT must be 1 or more, not %d", rule.Count)
			}
		case name == "UNTIL":
			var p Parsed
			if p, err = ParseDateTime(value, "UNTIL"); err == nil {
				rule.Until, rule.UntilUTC = &p.Value, p.UTC
			}
		case name == "BYSECOND":
			if rule.BySecond, err = parseIntList(value, "BYSECOND", 0, 60, false); err == nil && slices.Contains(rule.BySecond, 60) {
				err = unsupportedf("BYSECOND=60 (a leap second) is not supported")
			}
		case name == "BYMINUTE":
			rule.ByMinute, err = parseIntList(value, "BYMINUTE", 0, 59, false)
		case name == "BYHOUR":
			rule.ByHour, err = parseIntList(value, "BYHOUR", 0, 23, false)
		case name == "BYDAY":
			rule.ByDay, err = parseByDay(value)
		case name == "BYMONTHDAY":
			rule.ByMonthDay, err = parseIntList(value, "BYMONTHDAY", -31, 31, true)
		case name == "BYYEARDAY":
			rule.ByYearDay, err = parseIntList(value, "BYYEARDAY", -366, 366, true)
		case name == "BYWEEKNO":
			rule.ByWeekNo, err = parseIntList(value, "BYWEEKNO", -53, 53, true)
		case name == "BYMONTH":
			if strings.HasSuffix(value, "L") {
				return Rule{}, unsupportedf("BYMONTH leap months (RFC 7529) are not supported")
			}
			rule.ByMonth, err = parseIntList(value, "BYMONTH", 1, 12, false)
		case name == "BYSETPOS":
			rule.BySetPos, err = parseIntList(value, "BYSETPOS", -366, 366, true)
		case name == "WKST":
			rule.Wkst, err = parseWeekday(value, "WKST")
		case name == "RSCALE" || name == "SKIP":
			return Rule{}, unsupportedf("%s (RFC 7529 non-Gregorian calendars) is not supported", name)
		case name == "BYEASTER":
			return Rule{}, unsupportedf("BYEASTER is a non-standard extension and is not supported")
		case strings.HasPrefix(name, "X-"):
			return Rule{}, unsupportedf("experimental part %s is not supported", name)
		default:
			return Rule{}, invalidf("unknown rule part %s", name)
		}
		if err != nil {
			return Rule{}, err
		}
	}
	if !hasFreq {
		return Rule{}, invalidf("FREQ is required")
	}
	if err := rule.check(); err != nil {
		return Rule{}, err
	}
	return rule, nil
}

// check returns an error for the combinations RFC 5545 forbids.
func (r Rule) check() error {
	f := r.Freq
	if r.Count > 0 && r.Until != nil {
		return invalidf("COUNT and UNTIL cannot both be given")
	}
	if len(r.ByWeekNo) > 0 && f != Yearly {
		return invalidf("BYWEEKNO is only allowed with FREQ=YEARLY")
	}
	if len(r.ByYearDay) > 0 && (f == Daily || f == Weekly || f == Monthly) {
		return invalidf("BYYEARDAY is not allowed with FREQ=%s", f)
	}
	if len(r.ByMonthDay) > 0 && f == Weekly {
		return invalidf("BYMONTHDAY is not allowed with FREQ=WEEKLY")
	}
	hasOrdinal := slices.ContainsFunc(r.ByDay, func(d WeekdayNum) bool { return d.Ordinal != 0 })
	if hasOrdinal && f != Monthly && f != Yearly {
		return invalidf("BYDAY with an ordinal (such as 2TU) is only allowed with FREQ=MONTHLY or FREQ=YEARLY")
	}
	if hasOrdinal && f == Yearly && len(r.ByWeekNo) > 0 {
		return invalidf("BYDAY with an ordinal cannot be combined with BYWEEKNO")
	}
	if len(r.BySetPos) > 0 {
		other := len(r.BySecond) + len(r.ByMinute) + len(r.ByHour) + len(r.ByDay) +
			len(r.ByMonthDay) + len(r.ByYearDay) + len(r.ByWeekNo) + len(r.ByMonth)
		if other == 0 {
			return invalidf("BYSETPOS needs another BYxxx part to select from")
		}
	}
	return nil
}

func writeList(b *strings.Builder, name string, v []int) {
	if len(v) == 0 {
		return
	}
	b.WriteString(";" + name + "=")
	for i, x := range v {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.Itoa(x))
	}
}

// String returns the rule in canonical RFC 5545 form, without the RRULE: prefix.
func (r Rule) String() string {
	var b strings.Builder
	b.WriteString("FREQ=" + r.Freq.String())
	if r.Until != nil {
		b.WriteString(";UNTIL=" + r.Until.FormatBasic())
		if r.UntilUTC {
			b.WriteByte('Z')
		}
	}
	if r.Count > 0 {
		b.WriteString(";COUNT=" + strconv.Itoa(r.Count))
	}
	if r.Interval > 1 {
		b.WriteString(";INTERVAL=" + strconv.Itoa(r.Interval))
	}
	writeList(&b, "BYMONTH", r.ByMonth)
	writeList(&b, "BYWEEKNO", r.ByWeekNo)
	writeList(&b, "BYYEARDAY", r.ByYearDay)
	writeList(&b, "BYMONTHDAY", r.ByMonthDay)
	if len(r.ByDay) > 0 {
		b.WriteString(";BYDAY=")
		for i, d := range r.ByDay {
			if i > 0 {
				b.WriteByte(',')
			}
			if d.Ordinal != 0 {
				b.WriteString(strconv.Itoa(d.Ordinal))
			}
			b.WriteString(WeekdayCodes[d.Weekday])
		}
	}
	writeList(&b, "BYHOUR", r.ByHour)
	writeList(&b, "BYMINUTE", r.ByMinute)
	writeList(&b, "BYSECOND", r.BySecond)
	writeList(&b, "BYSETPOS", r.BySetPos)
	if r.Wkst != 0 {
		b.WriteString(";WKST=" + WeekdayCodes[r.Wkst])
	}
	return b.String()
}
