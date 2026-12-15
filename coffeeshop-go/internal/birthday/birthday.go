package birthday

import (
	"fmt"
	"time"
)

// Date is a birthday stored as month and day, with an optional year.
type Date struct {
	Month int  `json:"month"`
	Day   int  `json:"day"`
	Year  *int `json:"year,omitempty"`
}

// Validate rejects month/day pairs that cannot occur, and years outside 1900..current.
// February 29 is valid when the year is omitted.
func Validate(d Date) error {
	if d.Month < 1 || d.Month > 12 {
		return fmt.Errorf("invalid birthday month")
	}
	if d.Day < 1 {
		return fmt.Errorf("invalid birthday day")
	}
	if d.Year != nil {
		year := *d.Year
		if year < 1900 || year > time.Now().UTC().Year() {
			return fmt.Errorf("invalid birthday year")
		}
		candidate := time.Date(year, time.Month(d.Month), d.Day, 0, 0, 0, 0, time.UTC)
		if int(candidate.Month()) != d.Month || candidate.Day() != d.Day {
			return fmt.Errorf("invalid birthday date")
		}
		return nil
	}
	if d.Day > maxDayWithoutYear(d.Month) {
		return fmt.Errorf("invalid birthday day")
	}
	return nil
}

func maxDayWithoutYear(month int) int {
	switch month {
	case 4, 6, 9, 11:
		return 30
	case 2:
		return 29
	default:
		return 31
	}
}

// Editable reports whether a birthday change is allowed.
// A nil last-change time means the birthday has never been set, which is always allowed.
// Later changes require 365 days since that timestamp.
func Editable(changedAt *time.Time, now time.Time) bool {
	if changedAt == nil {
		return true
	}
	return !now.Before(changedAt.UTC().AddDate(0, 0, 365))
}

// Same reports whether two dates are the same month, day, and year presence.
func Same(a, b *Date) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if a.Month != b.Month || a.Day != b.Day {
		return false
	}
	if a.Year == nil || b.Year == nil {
		return a.Year == nil && b.Year == nil
	}
	return *a.Year == *b.Year
}
