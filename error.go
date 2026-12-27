package recurrence

import "fmt"

// ErrorKind says what went wrong, so callers can react without reading the message.
type ErrorKind int

const (
	// Invalid means the rule, date, or option is malformed or breaks an RFC 5545 rule.
	Invalid ErrorKind = iota
	// Unsupported means the input is valid RFC 5545 (or a known extension) that v1 does
	// not implement.
	Unsupported
	// MissingLimit means nothing bounds the rule: no COUNT, no UNTIL, no maximum count
	// and no end date.
	MissingLimit
	// TooMany means the expansion would return more than MaxOccurrences values.
	TooMany
	// ScanLimit means the expansion scanned more periods than its scan limit allows.
	ScanLimit
)

// String returns the lowercase name of the kind, as the CLI prints it, such as
// "missing_limit".
func (k ErrorKind) String() string {
	switch k {
	case Invalid:
		return "invalid"
	case Unsupported:
		return "unsupported"
	case MissingLimit:
		return "missing_limit"
	case TooMany:
		return "too_many"
	case ScanLimit:
		return "scan_limit"
	}
	return fmt.Sprintf("ErrorKind(%d)", int(k))
}

// Error is the one failure type of this library. Every error the package returns is a
// *Error; use errors.As to read its Kind.
type Error struct {
	Kind    ErrorKind
	Message string
}

func (e *Error) Error() string { return e.Message }

func invalidf(format string, args ...any) *Error {
	return &Error{Kind: Invalid, Message: fmt.Sprintf(format, args...)}
}

func unsupportedf(format string, args ...any) *Error {
	return &Error{Kind: Unsupported, Message: fmt.Sprintf(format, args...)}
}
