package recurrence

import (
	"fmt"
	"math"
	"slices"
)

// MaxOccurrences is the most occurrences one call returns.
const MaxOccurrences = 100_000

// DefaultScanLimit is how many periods (years, months, weeks, days, hours, minutes or
// seconds, by FREQ) a call scans before it gives up with ScanLimit.
const DefaultScanLimit = 5_000_000

// Options says what to list besides the rule itself. At least one of the rule's COUNT or
// UNTIL, Max, or End must be set, or Occurrences fails with MissingLimit. The zero value
// sets nothing.
type Options struct {
	// Max returns at most this many occurrences (after EXDATE and RDATE are applied).
	// 0 means no maximum.
	Max int
	// End returns nothing later than this. A date with no time includes that whole day.
	End *DateTime
	// After returns only occurrences strictly later than this. COUNT still counts from
	// the start.
	After *DateTime
	// ExDates are EXDATE values to remove. A date with no time removes every occurrence
	// on that day.
	ExDates []DateTime
	// RDates are RDATE values to add. Values before the start or past the limits are
	// left out.
	RDates []DateTime
	// ScanLimit fails the call with ScanLimit after scanning this many periods.
	// 0 means DefaultScanLimit.
	ScanLimit int
}

// plan is the rule, filled in with the defaults RFC 5545 takes from the start.
type plan struct {
	freq      Freq
	interval  int64
	hasTime   bool
	months    []int
	weeknos   []int
	weekdays  []int
	nth       []WeekdayNum
	nthInYear bool
	monthdays []int
	yeardays  []int
	hours     []int
	minutes   []int
	seconds   []int
	setpos    []int
	wkst      int
}

// orDefault returns given, or [fallback] when given is empty and useDefault is set.
func orDefault(given []int, useDefault bool, fallback int) []int {
	if len(given) == 0 && useDefault {
		return []int{fallback}
	}
	return slices.Clone(given)
}

func newPlan(r Rule, start DateTime) (plan, error) {
	rank := r.Freq.Rank()
	if !start.HasTime && rank < Daily.Rank() {
		return plan{}, invalidf("FREQ=%s needs a start with a time of day, such as 2026-01-06T09:00:00", r.Freq)
	}
	if !start.HasTime && (len(r.ByHour) > 0 || len(r.ByMinute) > 0 || len(r.BySecond) > 0) {
		return plan{}, invalidf("BYHOUR, BYMINUTE and BYSECOND need a start with a time of day")
	}
	p := plan{
		freq:      r.Freq,
		interval:  int64(max(r.Interval, 1)),
		hasTime:   start.HasTime,
		months:    slices.Clone(r.ByMonth),
		weeknos:   slices.Clone(r.ByWeekNo),
		nthInYear: r.Freq == Yearly && len(r.ByMonth) == 0,
		monthdays: slices.Clone(r.ByMonthDay),
		yeardays:  slices.Clone(r.ByYearDay),
		hours:     orDefault(r.ByHour, rank > Hourly.Rank(), start.Hour),
		minutes:   orDefault(r.ByMinute, rank > Minutely.Rank(), start.Minute),
		seconds:   orDefault(r.BySecond, rank > Secondly.Rank(), start.Second),
		setpos:    slices.Clone(r.BySetPos),
		wkst:      r.Wkst,
	}
	for _, d := range r.ByDay {
		if d.Ordinal == 0 {
			p.weekdays = append(p.weekdays, d.Weekday)
		} else {
			p.nth = append(p.nth, d)
		}
	}
	if len(r.ByWeekNo) == 0 && len(r.ByYearDay) == 0 && len(r.ByMonthDay) == 0 && len(r.ByDay) == 0 {
		switch r.Freq {
		case Yearly:
			if len(p.months) == 0 {
				p.months = append(p.months, start.Month)
			}
			p.monthdays = append(p.monthdays, start.Day)
		case Monthly:
			p.monthdays = append(p.monthdays, start.Day)
		case Weekly:
			p.weekdays = append(p.weekdays, start.Weekday())
		}
	}
	return p, nil
}

// weekOneStart returns the day number where week 1 of year starts: the first week,
// starting on wkst, with at least four days in the year.
func weekOneStart(year, wkst int) int {
	jan1 := DayNumber(year, 1, 1)
	off := (7 - WeekdayOfDayNumber(jan1) + wkst) % 7
	if off >= 4 {
		return jan1 + off - 7
	}
	return jan1 + off
}

// inWeekNo reports whether day z (in calendar year year) falls in one of the BYWEEKNO
// weeks.
func (p *plan) inWeekNo(z, year int) bool {
	wy := year
	if z < weekOneStart(year, p.wkst) {
		wy = year - 1
	} else if z >= weekOneStart(year+1, p.wkst) {
		wy = year + 1
	}
	first := weekOneStart(wy, p.wkst)
	n := (z-first)/7 + 1
	total := (weekOneStart(wy+1, p.wkst) - first) / 7
	return slices.Contains(p.weeknos, n) || slices.Contains(p.weeknos, n-total-1)
}

// dayMatches reports whether day z passes every date filter of the plan.
func (p *plan) dayMatches(z int) bool {
	d := DateOfDayNumber(z)
	if len(p.months) > 0 && !slices.Contains(p.months, d.Month) {
		return false
	}
	if len(p.weeknos) > 0 && !p.inWeekNo(z, d.Year) {
		return false
	}
	if len(p.weekdays) > 0 || len(p.nth) > 0 {
		wd := WeekdayOfDayNumber(z)
		hit := slices.Contains(p.weekdays, wd)
		if !hit && len(p.nth) > 0 {
			var pos, neg int
			if p.nthInYear {
				yday := DayOfYear(d.Year, d.Month, d.Day)
				pos = (yday-1)/7 + 1
				neg = -((DaysInYear(d.Year)-yday)/7 + 1)
			} else {
				pos = (d.Day-1)/7 + 1
				neg = -((DaysInMonth(d.Year, d.Month)-d.Day)/7 + 1)
			}
			hit = slices.ContainsFunc(p.nth, func(n WeekdayNum) bool {
				return n.Weekday == wd && (n.Ordinal == pos || n.Ordinal == neg)
			})
		}
		if !hit {
			return false
		}
	}
	if len(p.monthdays) > 0 {
		dim := DaysInMonth(d.Year, d.Month)
		if !slices.Contains(p.monthdays, d.Day) && !slices.Contains(p.monthdays, d.Day-dim-1) {
			return false
		}
	}
	if len(p.yeardays) > 0 {
		yday := DayOfYear(d.Year, d.Month, d.Day)
		if !slices.Contains(p.yeardays, yday) && !slices.Contains(p.yeardays, yday-DaysInYear(d.Year)-1) {
			return false
		}
	}
	return true
}

// appendTimes appends day z at every BYHOUR, BYMINUTE and BYSECOND time, in order.
func (p *plan) appendTimes(out []DateTime, z int) []DateTime {
	date := DateOfDayNumber(z)
	date.HasTime = p.hasTime
	for _, h := range p.hours {
		for _, mi := range p.minutes {
			for _, s := range p.seconds {
				date.Hour, date.Minute, date.Second = h, mi, s
				out = append(out, date)
			}
		}
	}
	return out
}

// appendMatchingDays appends the matching days among the n days starting at day first.
func (p *plan) appendMatchingDays(out []DateTime, first, n int) []DateTime {
	for z := first; z < first+n; z++ {
		if p.dayMatches(z) {
			out = p.appendTimes(out, z)
		}
	}
	return out
}

// selectPositions keeps only the BYSETPOS positions of one period's candidates.
func selectPositions(cands []DateTime, setpos []int) []DateTime {
	if len(setpos) == 0 {
		return cands
	}
	n := len(cands)
	var idx []int
	for _, pos := range setpos {
		i := n + pos
		if pos > 0 {
			i = pos - 1
		}
		if i >= 0 && i < n {
			idx = append(idx, i)
		}
	}
	slices.Sort(idx)
	idx = slices.Compact(idx)
	out := make([]DateTime, 0, len(idx))
	for _, i := range idx {
		out = append(out, cands[i])
	}
	return out
}

// limitKey returns the latest key a limit allows: the value itself, or the end of the
// day for a date.
func limitKey(d DateTime) int64 {
	if d.HasTime {
		return d.Key()
	}
	return d.Key() + 86399
}

// expandRule returns the rule's own occurrences from start, in order. count caps how
// many the rule produces (COUNT); keep caps how many are returned; values at or before
// afterKey count toward count but are not returned.
func expandRule(p *plan, start DateTime, count, keep int, bound, afterKey int64, scanLimit int) ([]DateTime, error) {
	var out []DateTime
	if count == 0 || keep == 0 {
		return out, nil
	}
	startKey := start.Key()
	y, m := start.Year, start.Month
	day := int64(start.Days())
	t := startKey
	lastDay := int64(DayNumber(MaxYear, 12, 31))
	produced, scanned := 0, 0
	var cands []DateTime
	for {
		scanned++
		if scanned > scanLimit {
			return nil, &Error{Kind: ScanLimit, Message: fmt.Sprintf("scanned %d periods without reaching a limit; the rule may never match, or needs a closer end date", scanLimit)}
		}
		cands = cands[:0]
		var periodStart int64
		switch p.freq {
		case Yearly:
			if y > MaxYear {
				return out, nil
			}
			periodStart = int64(DayNumber(y, 1, 1)) * 86400
			for mo := 1; mo <= 12; mo++ {
				if len(p.months) == 0 || slices.Contains(p.months, mo) {
					cands = p.appendMatchingDays(cands, DayNumber(y, mo, 1), DaysInMonth(y, mo))
				}
			}
			y += int(p.interval)
		case Monthly:
			if y > MaxYear {
				return out, nil
			}
			first := DayNumber(y, m, 1)
			periodStart = int64(first) * 86400
			cands = p.appendMatchingDays(cands, first, DaysInMonth(y, m))
			m += int(p.interval)
			y += (m - 1) / 12
			m = (m-1)%12 + 1
		case Weekly:
			if day > lastDay {
				return out, nil
			}
			periodStart = day * 86400
			// The first period runs from the start to the end of its week; later ones
			// are whole weeks that begin on WKST.
			for z, k := day, 0; k < 7 && z <= lastDay; k++ {
				if p.dayMatches(int(z)) {
					cands = p.appendTimes(cands, int(z))
				}
				z++
				if WeekdayOfDayNumber(int(z)) == p.wkst {
					break
				}
			}
			day = day - int64((WeekdayOfDayNumber(int(day))-p.wkst+7)%7) + p.interval*7
		case Daily:
			if day > lastDay {
				return out, nil
			}
			periodStart = day * 86400
			if p.dayMatches(int(day)) {
				cands = p.appendTimes(cands, int(day))
			}
			day += p.interval
		default:
			if t >= (lastDay+1)*86400 {
				return out, nil
			}
			periodStart = t
			unit := int64(1)
			switch p.freq {
			case Hourly:
				unit = 3600
			case Minutely:
				unit = 60
			}
			step := p.interval * unit
			z := int(t / 86400)
			sod := int(t % 86400)
			h, mi, se := sod/3600, sod%3600/60, sod%60
			// skipTo is the earliest time that could match; t jumps to the first step
			// at or after it.
			skipTo := t + 1
			switch {
			case !p.dayMatches(z):
				skipTo = int64(z+1) * 86400
			case len(p.hours) > 0 && !slices.Contains(p.hours, h):
				skipTo = (t/3600 + 1) * 3600
			case p.freq != Hourly && len(p.minutes) > 0 && !slices.Contains(p.minutes, mi):
				skipTo = (t/60 + 1) * 60
			case p.freq == Secondly && len(p.seconds) > 0 && !slices.Contains(p.seconds, se):
			case p.freq == Hourly:
				date := DateOfDayNumber(z)
				date.HasTime, date.Hour = true, h
				for _, mm := range p.minutes {
					for _, ss := range p.seconds {
						date.Minute, date.Second = mm, ss
						cands = append(cands, date)
					}
				}
			case p.freq == Minutely:
				date := DateOfDayNumber(z)
				date.HasTime, date.Hour, date.Minute = true, h, mi
				for _, ss := range p.seconds {
					date.Second = ss
					cands = append(cands, date)
				}
			default:
				cands = append(cands, DateTimeFromKey(t))
			}
			t += (skipTo - t + step - 1) / step * step
		}
		if periodStart > bound {
			return out, nil
		}
		for _, c := range selectPositions(cands, p.setpos) {
			k := c.Key()
			if k < startKey {
				continue
			}
			if k > bound {
				return out, nil
			}
			produced++
			if k > afterKey {
				out = append(out, c)
				if len(out) > MaxOccurrences {
					return nil, &Error{Kind: TooMany, Message: fmt.Sprintf("the rule has more than %d occurrences in range; set a smaller count or a closer end date", MaxOccurrences)}
				}
			}
			if produced >= count || len(out) >= keep {
				return out, nil
			}
		}
	}
}

func excluded(c DateTime, exdates []DateTime) bool {
	for _, e := range exdates {
		if e.HasTime && e.Key() == c.Key() || !e.HasTime && e.Days() == c.Days() {
			return true
		}
	}
	return false
}

// Occurrences lists the occurrences of rule starting at start (DTSTART), in order, with
// EXDATE and RDATE applied. The start is included only when it matches the rule, as most
// calendar libraries do. It fails with MissingLimit when nothing bounds the rule.
func Occurrences(rule Rule, start DateTime, opts Options) ([]DateTime, error) {
	if err := start.Validate("start"); err != nil {
		return nil, err
	}
	if rule.Count <= 0 && rule.Until == nil && opts.Max <= 0 && opts.End == nil {
		return nil, &Error{Kind: MissingLimit, Message: "the rule has no COUNT or UNTIL, so give a maximum count or an end date"}
	}
	maxOut := MaxOccurrences
	if opts.Max > 0 {
		maxOut = opts.Max
	}
	if maxOut > MaxOccurrences {
		return nil, &Error{Kind: TooMany, Message: fmt.Sprintf("a maximum count of %d is more than the limit of %d", maxOut, MaxOccurrences)}
	}
	bound := int64(math.MaxInt64)
	if rule.Until != nil {
		bound = limitKey(*rule.Until)
	}
	if opts.End != nil {
		if err := opts.End.Validate("end"); err != nil {
			return nil, err
		}
		bound = min(bound, limitKey(*opts.End))
	}
	afterKey := int64(-1)
	if opts.After != nil {
		if err := opts.After.Validate("after"); err != nil {
			return nil, err
		}
		afterKey = opts.After.Key()
	}
	for _, e := range opts.ExDates {
		if err := e.Validate("EXDATE"); err != nil {
			return nil, err
		}
	}
	for _, r := range opts.RDates {
		if err := r.Validate("RDATE"); err != nil {
			return nil, err
		}
	}
	p, err := newPlan(rule, start)
	if err != nil {
		return nil, err
	}
	count := math.MaxInt
	if rule.Count > 0 {
		count = rule.Count
	}
	scanLimit := DefaultScanLimit
	if opts.ScanLimit > 0 {
		scanLimit = opts.ScanLimit
	}
	found, err := expandRule(&p, start, count, maxOut+len(opts.ExDates), bound, afterKey, scanLimit)
	if err != nil {
		return nil, err
	}
	startKey := start.Key()
	for _, r := range opts.RDates {
		if k := r.Key(); k >= startKey && k <= bound && k > afterKey {
			found = append(found, r)
		}
	}
	// Stable, so on equal times the rule's own occurrence stays ahead of an RDATE.
	slices.SortStableFunc(found, func(a, b DateTime) int {
		ka, kb := a.Key(), b.Key()
		switch {
		case ka < kb:
			return -1
		case ka > kb:
			return 1
		}
		return 0
	})
	out := make([]DateTime, 0, len(found))
	for _, c := range found {
		if excluded(c, opts.ExDates) {
			continue
		}
		if len(out) > 0 && out[len(out)-1].Key() == c.Key() {
			continue
		}
		if len(out) >= maxOut {
			break
		}
		out = append(out, c)
	}
	return out, nil
}

// Expand parses rule and start and lists the occurrences: the one-call form of Parse,
// ParseDateTime and Occurrences.
func Expand(rule, start string, opts Options) ([]DateTime, error) {
	r, err := Parse(rule)
	if err != nil {
		return nil, err
	}
	s, err := ParseDateTime(start, "start")
	if err != nil {
		return nil, err
	}
	if s.UTC {
		return nil, unsupportedf("start: time zones (including Z) are not supported in v1; give a local date or date-time")
	}
	return Occurrences(r, s.Value, opts)
}
