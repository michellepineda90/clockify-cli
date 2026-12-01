// Package util holds the week math and data gathering shared by the
// approval commands.
package util

import (
	"fmt"
	"strings"
	"time"
)

// DateFormat is the format used to read and show week dates
const DateFormat = "2006-01-02"

// Week is a timesheet period of seven days. Start is midnight of the first
// day of the week in the user's time zone; End is midnight of the day after
// the last day (exclusive).
type Week struct {
	Start time.Time
	End   time.Time
}

// LastDay is the last calendar day that belongs to the week
func (w Week) LastDay() time.Time {
	return w.End.AddDate(0, 0, -1)
}

// String shows the week as "2006-01-02 to 2006-01-08"
func (w Week) String() string {
	return w.Start.Format(DateFormat) + " to " + w.LastDay().Format(DateFormat)
}

// HasEnded tells if the whole week is in the past at the moment `now`
func (w Week) HasEnded(now time.Time) bool {
	return !now.Before(w.End)
}

// Contains tells if `t` is inside the week
func (w Week) Contains(t time.Time) bool {
	return !t.Before(w.Start) && t.Before(w.End)
}

// Previous returns the week before this one
func (w Week) Previous() Week {
	return WeekOf(w.Start.AddDate(0, 0, -1), w.Start.Location(), w.Start.Weekday())
}

// WeekOf returns the week that contains `t`, for weeks starting on
// `weekStart`, using the calendar of the location `loc`
func WeekOf(t time.Time, loc *time.Location, weekStart time.Weekday) Week {
	t = t.In(loc)
	diff := (int(t.Weekday()) - int(weekStart) + 7) % 7
	start := time.Date(t.Year(), t.Month(), t.Day()-diff, 0, 0, 0, 0, loc)
	// AddDate keeps the wall clock at midnight across DST changes
	return Week{Start: start, End: start.AddDate(0, 0, 7)}
}

// LastCompleteWeek returns the most recent week that has fully ended at `now`
func LastCompleteWeek(now time.Time, loc *time.Location, weekStart time.Weekday) Week {
	return WeekOf(now, loc, weekStart).Previous()
}

// ParseWeekday reads Clockify's weekStart setting ("MONDAY", "SUNDAY", ...)
func ParseWeekday(s string) (time.Weekday, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	for d := time.Sunday; d <= time.Saturday; d++ {
		if strings.ToUpper(d.String()) == s {
			return d, nil
		}
	}
	return time.Monday, fmt.Errorf("unknown week start day %q", s)
}

// ParseDate reads a date in the format 2006-01-02 in the location `loc`
func ParseDate(s string, loc *time.Location) (time.Time, error) {
	t, err := time.ParseInLocation(DateFormat, strings.TrimSpace(s), loc)
	if err != nil {
		return t, fmt.Errorf(
			"invalid date %q, use the format YYYY-MM-DD", s)
	}
	return t, nil
}
