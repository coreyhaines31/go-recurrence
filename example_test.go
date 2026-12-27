package recurrence_test

import (
	"errors"
	"fmt"

	recurrence "github.com/coreyhaines31/go-recurrence"
)

func Example() {
	rule, err := recurrence.Parse("FREQ=MONTHLY;BYDAY=2TU")
	if err != nil {
		panic(err)
	}
	start, err := recurrence.ParseDateTime("2026-01-01T18:00:00", "start")
	if err != nil {
		panic(err)
	}
	dates, err := recurrence.Occurrences(rule, start.Value, recurrence.Options{Max: 3})
	if err != nil {
		panic(err)
	}
	for _, d := range dates {
		fmt.Println(d)
	}
	// Output:
	// 2026-01-13T18:00:00
	// 2026-02-10T18:00:00
	// 2026-03-10T18:00:00
}

func ExampleExpand() {
	end := recurrence.DateTime{Year: 2026, Month: 4, Day: 30}
	dates, err := recurrence.Expand("FREQ=MONTHLY;BYDAY=-1FR", "2026-01-01", recurrence.Options{End: &end})
	if err != nil {
		panic(err)
	}
	fmt.Println(dates)
	// Output: [2026-01-30 2026-02-27 2026-03-27 2026-04-24]
}

func ExampleError() {
	_, err := recurrence.Expand("FREQ=WEEKLY;BYDAY=TU", "2026-01-06", recurrence.Options{})
	var e *recurrence.Error
	if errors.As(err, &e) {
		fmt.Println(e.Kind, "-", e.Message)
	}
	// Output: missing_limit - the rule has no COUNT or UNTIL, so give a maximum count or an end date
}
