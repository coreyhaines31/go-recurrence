package main

import (
	"strings"
	"testing"
)

func TestTextOutput(t *testing.T) {
	code, out, errOut := run([]string{"FREQ=WEEKLY;INTERVAL=2;BYDAY=TU", "--start", "2026-01-06", "--count", "5"})
	if code != 0 || out != "2026-01-06\n2026-01-20\n2026-02-03\n2026-02-17\n2026-03-03\n" || errOut != "" {
		t.Errorf("got %d %q %q", code, out, errOut)
	}
}

func TestJSONOutput(t *testing.T) {
	code, out, _ := run([]string{"FREQ=MONTHLY;BYDAY=-1FR", "--start=2026-01-01", "--until", "2026-03-31", "--json"})
	want := `{"rule":"FREQ=MONTHLY;BYDAY=-1FR","start":"2026-01-01","count":3,"occurrences":["2026-01-30","2026-02-27","2026-03-27"]}` + "\n"
	if code != 0 || out != want {
		t.Errorf("got %d %q", code, out)
	}
}

func TestExDateAndRDate(t *testing.T) {
	code, out, _ := run([]string{"RRULE:FREQ=DAILY;COUNT=4", "--start", "2026-01-01", "--exdate", "2026-01-02,2026-01-03", "--rdate", "2026-01-10"})
	if code != 0 || out != "2026-01-01\n2026-01-04\n2026-01-10\n" {
		t.Errorf("got %d %q", code, out)
	}
}

func TestHelpAndVersion(t *testing.T) {
	code, out, _ := run([]string{"--help"})
	if code != 0 || !strings.Contains(out, "Usage:") || !strings.Contains(out, "--json") {
		t.Errorf("--help: %d %q", code, out)
	}
	if code, _, _ := run([]string{"-h"}); code != 0 {
		t.Errorf("-h exited %d", code)
	}
	if code, out, _ := run([]string{"--version"}); code != 0 || out != "recur 0.1.0\n" {
		t.Errorf("--version: %d %q", code, out)
	}
}

func TestBadInputExits2(t *testing.T) {
	for _, c := range []struct {
		args []string
		msg  string
	}{
		{[]string{"FREQ=WEEKLY", "--start", "2026-01-06"}, "the rule has no COUNT or UNTIL, so give a maximum count or an end date"},
		{[]string{"FREQ=WEEKLY;COUNT=2"}, "missing --start DATE"},
		{[]string{"--start", "2026-01-06", "--count", "2"}, `missing RULE, such as "FREQ=WEEKLY;BYDAY=TU"`},
		{[]string{"FREQ=NEVER", "--start", "2026-01-06", "--count", "2"}, `FREQ: "NEVER" is not SECONDLY, MINUTELY, HOURLY, DAILY, WEEKLY, MONTHLY or YEARLY`},
		{[]string{"FREQ=DAILY", "--start", "2026-01-06", "--count", "zero"}, `--count must be a whole number of 1 or more, not "zero"`},
		{[]string{"FREQ=DAILY", "--start", "2026-01-06", "--count"}, "--count needs a value"},
		{[]string{"FREQ=DAILY", "--start", "2026-01-06", "--count", "2", "--bogus"}, "unknown option --bogus"},
		{[]string{"FREQ=DAILY", "--start", "2026-01-06T09:00:00Z", "--count", "2"}, "--start: time zones (including Z) are not supported in v1; give a local date or date-time"},
		{[]string{"FREQ=DAILY", "FREQ=WEEKLY", "--start", "2026-01-06", "--count", "2"}, `expected one RULE, but got another: "FREQ=WEEKLY" (quote the rule)`},
		{[]string{"FREQ=DAILY", "--start", "2026-01-06", "--count", "18446744073709551615"}, "a maximum count of 18446744073709551615 is more than the limit of 100000"},
	} {
		code, out, errOut := run(c.args)
		want := "recur: " + c.msg + "\nTry 'recur --help' for usage.\n"
		if code != 2 || out != "" || errOut != want {
			t.Errorf("run(%q) = %d %q %q, want stderr %q", c.args, code, out, errOut, want)
		}
	}
}

func TestErrorsAreJSONWithJSONFlag(t *testing.T) {
	code, out, errOut := run([]string{"FREQ=DAILY;BYEASTER=0", "--start", "2026-01-06", "--count", "2", "--json"})
	want := `{"error":{"kind":"unsupported","message":"BYEASTER is a non-standard extension and is not supported"}}` + "\n"
	if code != 2 || out != want || errOut != "" {
		t.Errorf("got %d %q %q", code, out, errOut)
	}
}

func TestJSONStringsAreEscaped(t *testing.T) {
	if got, want := jsonString("a\"b\\c\nd\x01é<>&"), `"a\"b\\c\nd\u0001é<>&"`; got != want {
		t.Errorf("jsonString = %s, want %s", got, want)
	}
}
