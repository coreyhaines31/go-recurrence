// Command recur lists the dates of an iCalendar (RFC 5545) recurrence rule.
package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	recurrence "github.com/coreyhaines31/go-recurrence"
)

// version is what recur --version prints.
const version = "0.1.0"

// usage is what recur --help prints. Like the Blood version, it has no final newline.
const usage = `recur: list the dates of an iCalendar (RFC 5545) recurrence rule

Usage:
  recur RULE --start DATE [--count N] [--until DATE] [options]

RULE is an RRULE value, with or without "RRULE:", such as
"FREQ=WEEKLY;INTERVAL=2;BYDAY=TU". DATE is 2026-01-06, 20260106,
2026-01-06T09:30:00 or 20260106T093000, in local time (no time zones).

Options:
  --start DATE      the first date (DTSTART); required
  --count N         list at most N dates (1 to 100000)
  --until DATE      list nothing after DATE (a date includes the whole day)
  --after DATE      list only dates strictly after DATE
  --exdate DATES    leave out these dates (EXDATE); comma list, repeatable
  --rdate DATES     add these dates (RDATE); comma list, repeatable
  --json            print JSON instead of one date per line
  -h, --help        print this help
  --version         print the version

The rule needs COUNT or UNTIL, or the command needs --count or --until,
so a rule cannot run forever.

Exit status: 0 on success, 2 on a bad rule, date or option.

Examples:
  recur "FREQ=WEEKLY;INTERVAL=2;BYDAY=TU" --start 2026-01-06 --count 5
  recur "FREQ=MONTHLY;BYDAY=-1FR" --start 2026-01-01 --until 2026-12-31
  recur "FREQ=YEARLY;BYMONTH=11;BYDAY=4TH" --start 2026-01-01 --count 3 --json`

func main() {
	code, stdout, stderr := run(os.Args[1:])
	if _, err := os.Stdout.WriteString(stdout); err != nil {
		os.Exit(1)
	}
	fmt.Fprint(os.Stderr, stderr)
	os.Exit(code)
}

type args struct {
	rule, start, until, after *string
	count                     uint64
	exdates, rdates           []string
	json, help, version       bool
}

func usageError(format string, a ...any) error {
	return &recurrence.Error{Kind: recurrence.Invalid, Message: fmt.Sprintf(format, a...)}
}

// parseCount accepts a whole number with an optional leading +, as Blood's parse_u64
// does. It returns 0 for anything else, including values past the uint64 range.
func parseCount(s string) uint64 {
	n, err := strconv.ParseUint(strings.TrimPrefix(s, "+"), 10, 64)
	if err != nil {
		return 0
	}
	return n
}

// parseArgs reads the options by hand, not with the flag package, so that options and
// the rule can come in any order and --name=value works for every option, as in Blood.
func parseArgs(list []string) (args, error) {
	var a args
	for i := 0; i < len(list); i++ {
		arg := list[i]
		name, inline, hasInline := arg, "", false
		if strings.HasPrefix(arg, "--") {
			if eq := strings.IndexByte(arg, '='); eq >= 0 {
				name, inline, hasInline = arg[:eq], arg[eq+1:], true
			}
		}
		switch name {
		case "-h", "--help":
			a.help = true
			continue
		case "--version":
			a.version = true
			continue
		case "--json":
			a.json = true
			continue
		case "--start", "--count", "--until", "--after", "--exdate", "--rdate":
			value := inline
			if !hasInline {
				if i+1 >= len(list) {
					return a, usageError("%s needs a value", name)
				}
				i++
				value = list[i]
			}
			switch name {
			case "--start":
				a.start = &value
			case "--count":
				if a.count = parseCount(value); a.count == 0 {
					return a, usageError("--count must be a whole number of 1 or more, not \"%s\"", value)
				}
			case "--until":
				a.until = &value
			case "--after":
				a.after = &value
			case "--exdate":
				for _, d := range strings.Split(value, ",") {
					a.exdates = append(a.exdates, strings.TrimSpace(d))
				}
			case "--rdate":
				for _, d := range strings.Split(value, ",") {
					a.rdates = append(a.rdates, strings.TrimSpace(d))
				}
			}
			continue
		}
		if strings.HasPrefix(arg, "-") && len(arg) > 1 {
			return a, usageError("unknown option %s", arg)
		}
		if a.rule != nil {
			return a, usageError("expected one RULE, but got another: \"%s\" (quote the rule)", arg)
		}
		a.rule = &arg
	}
	return a, nil
}

func localDate(text, what string) (recurrence.DateTime, error) {
	p, err := recurrence.ParseDateTime(text, what)
	if err != nil {
		return recurrence.DateTime{}, err
	}
	if p.UTC {
		return recurrence.DateTime{}, &recurrence.Error{Kind: recurrence.Unsupported, Message: what + ": time zones (including Z) are not supported in v1; give a local date or date-time"}
	}
	return p.Value, nil
}

func listDates(a args) (string, error) {
	if a.rule == nil {
		return "", usageError("missing RULE, such as \"FREQ=WEEKLY;BYDAY=TU\"")
	}
	if a.start == nil {
		return "", usageError("missing --start DATE")
	}
	rule, err := recurrence.Parse(*a.rule)
	if err != nil {
		return "", err
	}
	start, err := localDate(*a.start, "--start")
	if err != nil {
		return "", err
	}
	var opts recurrence.Options
	for _, o := range []struct {
		text *string
		what string
		dest **recurrence.DateTime
	}{{a.until, "--until", &opts.End}, {a.after, "--after", &opts.After}} {
		if o.text != nil {
			d, err := localDate(*o.text, o.what)
			if err != nil {
				return "", err
			}
			*o.dest = &d
		}
	}
	for _, d := range a.exdates {
		v, err := localDate(d, "--exdate")
		if err != nil {
			return "", err
		}
		opts.ExDates = append(opts.ExDates, v)
	}
	for _, d := range a.rdates {
		v, err := localDate(d, "--rdate")
		if err != nil {
			return "", err
		}
		opts.RDates = append(opts.RDates, v)
	}
	// Options.Max is an int; check here so a count past the int range still gets the
	// library's message with the number as typed.
	if a.count > recurrence.MaxOccurrences {
		return "", &recurrence.Error{Kind: recurrence.TooMany, Message: fmt.Sprintf("a maximum count of %d is more than the limit of %d", a.count, recurrence.MaxOccurrences)}
	}
	opts.Max = int(a.count)
	found, err := recurrence.Occurrences(rule, start, opts)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	if a.json {
		b.WriteString(`{"rule":` + jsonString(rule.String()))
		b.WriteString(`,"start":` + jsonString(start.String()))
		b.WriteString(`,"count":` + strconv.Itoa(len(found)) + `,"occurrences":[`)
		for i, d := range found {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(jsonString(d.String()))
		}
		b.WriteString("]}\n")
	} else {
		for _, d := range found {
			b.WriteString(d.String() + "\n")
		}
	}
	return b.String(), nil
}

// jsonString quotes s as a JSON string. Unlike encoding/json it leaves <, > and & alone,
// so the output matches the Blood version byte for byte.
func jsonString(s string) string {
	const hex = "0123456789abcdef"
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"':
			b.WriteString(`\"`)
		case c == '\\':
			b.WriteString(`\\`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\t':
			b.WriteString(`\t`)
		case c == '\r':
			b.WriteString(`\r`)
		case c < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0xf])
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// run runs recur with the arguments after the program name and returns the exit status
// and what to print. It does no I/O, so tests can call it directly.
func run(list []string) (code int, stdout, stderr string) {
	a, err := parseArgs(list)
	if err == nil {
		switch {
		case a.help:
			return 0, usage, ""
		case a.version:
			return 0, "recur " + version + "\n", ""
		}
		var out string
		if out, err = listDates(a); err == nil {
			return 0, out, ""
		}
	}
	kind, message := recurrence.Invalid, err.Error()
	var re *recurrence.Error
	if errors.As(err, &re) {
		kind = re.Kind
	}
	if slices.Contains(list, "--json") {
		return 2, `{"error":{"kind":` + jsonString(kind.String()) + `,"message":` + jsonString(message) + "}}\n", ""
	}
	return 2, "", "recur: " + message + "\nTry 'recur --help' for usage.\n"
}
