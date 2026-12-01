package util

import (
	"fmt"
	"sort"
	"time"

	"github.com/lucassabreu/clockify-cli/api/dto"
)

// WeekOfRequest returns the week covered by an approval request. Clockify
// stores the range as the owner's local midnight expressed in UTC, so the
// start is read in the owner's time zone when the request carries one.
func WeekOfRequest(
	r dto.ApprovalRequest, loc *time.Location, weekStart time.Weekday,
) Week {
	if r.Owner.TimeZone != "" {
		if l, err := time.LoadLocation(r.Owner.TimeZone); err == nil {
			loc = l
		}
	}
	if r.Owner.StartOfWeek != "" {
		if d, err := ParseWeekday(r.Owner.StartOfWeek); err == nil {
			weekStart = d
		}
	}
	return WeekOf(r.DateRange.Start, loc, weekStart)
}

// IsBlocking tells if a request in this state means the week does not need
// to be submitted again
func IsBlocking(s dto.ApprovalStatus) bool {
	return s == dto.ApprovalStatusPending || s == dto.ApprovalStatusApproved
}

// FindRequestForWeek returns the most relevant request for the week: a
// pending or approved one if any, otherwise the most recently updated one.
func FindRequestForWeek(
	w Week,
	rs []dto.ApprovalRequest,
	loc *time.Location,
	weekStart time.Weekday,
) *dto.ApprovalRequest {
	var found *dto.ApprovalRequest
	for i := range rs {
		r := rs[i]
		if !WeekOfRequest(r, loc, weekStart).Start.Equal(w.Start) {
			continue
		}

		switch {
		case found == nil:
			found = &r
		case IsBlocking(r.Status.State) && !IsBlocking(found.Status.State):
			found = &r
		case IsBlocking(r.Status.State) == IsBlocking(found.Status.State) &&
			updatedAt(r).After(updatedAt(*found)):
			found = &r
		}
	}
	return found
}

func updatedAt(r dto.ApprovalRequest) time.Time {
	if r.Status.UpdatedAt == nil {
		return time.Time{}
	}
	return *r.Status.UpdatedAt
}

// WeekTotal is the time logged in a week
type WeekTotal struct {
	Week    Week
	Total   time.Duration
	Entries int
}

// SumByWeek groups finished time entries by the week of their start and adds
// their durations. Entries still running and breaks are ignored.
func SumByWeek(
	tes []dto.TimeEntryImpl, loc *time.Location, weekStart time.Weekday,
) []WeekTotal {
	byStart := map[time.Time]*WeekTotal{}
	for _, te := range tes {
		if te.TimeInterval.End == nil || te.Type == "BREAK" {
			continue
		}
		w := WeekOf(te.TimeInterval.Start, loc, weekStart)
		wt, ok := byStart[w.Start]
		if !ok {
			wt = &WeekTotal{Week: w}
			byStart[w.Start] = wt
		}
		wt.Total += te.TimeInterval.End.Sub(te.TimeInterval.Start)
		wt.Entries++
	}

	ls := make([]WeekTotal, 0, len(byStart))
	for _, wt := range byStart {
		ls = append(ls, *wt)
	}
	sort.Slice(ls, func(i, j int) bool {
		return ls[i].Week.Start.Before(ls[j].Week.Start)
	})
	return ls
}

// ReadyWeek is a week with time logged that can be submitted for approval
type ReadyWeek struct {
	WeekTotal
	// LastRequest is a previous request for the week that was rejected or
	// withdrawn, if any
	LastRequest *dto.ApprovalRequest
}

// ReadyWeeks returns the weeks that have fully ended at `now`, have time
// logged, and have no pending or approved request
func ReadyWeeks(
	totals []WeekTotal,
	rs []dto.ApprovalRequest,
	now time.Time,
	loc *time.Location,
	weekStart time.Weekday,
) []ReadyWeek {
	ls := make([]ReadyWeek, 0)
	for _, wt := range totals {
		if wt.Total <= 0 || !wt.Week.HasEnded(now) {
			continue
		}

		r := FindRequestForWeek(wt.Week, rs, loc, weekStart)
		if r != nil && IsBlocking(r.Status.State) {
			continue
		}

		ls = append(ls, ReadyWeek{WeekTotal: wt, LastRequest: r})
	}
	return ls
}

// FormatHours shows a duration as hours and minutes, like "41:05"
func FormatHours(d time.Duration) string {
	d = d.Round(time.Minute)
	h := d / time.Hour
	m := (d - h*time.Hour) / time.Minute
	return fmt.Sprintf("%d:%02d", h, m)
}
