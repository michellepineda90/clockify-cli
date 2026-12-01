package util_test

import (
	"testing"
	"time"

	"github.com/lucassabreu/clockify-cli/pkg/cmd/approval/util"
	"github.com/stretchr/testify/assert"
)

func madrid(t *testing.T) *time.Location {
	l, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestWeekOf(t *testing.T) {
	loc := madrid(t)

	tts := []struct {
		name      string
		ref       time.Time
		weekStart time.Weekday
		start     string
		lastDay   string
	}{
		{
			name:      "tuesday, monday start",
			ref:       time.Date(2026, 12, 1, 10, 0, 0, 0, loc),
			weekStart: time.Monday,
			start:     "2026-11-30",
			lastDay:   "2026-12-06",
		},
		{
			name:      "monday itself",
			ref:       time.Date(2026, 11, 30, 0, 0, 0, 0, loc),
			weekStart: time.Monday,
			start:     "2026-11-30",
			lastDay:   "2026-12-06",
		},
		{
			name:      "sunday, monday start",
			ref:       time.Date(2026, 12, 6, 23, 59, 0, 0, loc),
			weekStart: time.Monday,
			start:     "2026-11-30",
			lastDay:   "2026-12-06",
		},
		{
			name:      "sunday start",
			ref:       time.Date(2026, 12, 1, 10, 0, 0, 0, loc),
			weekStart: time.Sunday,
			start:     "2026-11-29",
			lastDay:   "2026-12-05",
		},
		{
			name: "utc time that is already the next day in madrid",
			// 2026-11-29 23:30 UTC is Monday 2026-11-30 00:30 in Madrid
			ref:       time.Date(2026, 11, 29, 23, 30, 0, 0, time.UTC),
			weekStart: time.Monday,
			start:     "2026-11-30",
			lastDay:   "2026-12-06",
		},
		{
			name:      "week crossing the DST change keeps midnight",
			ref:       time.Date(2026, 10, 25, 12, 0, 0, 0, loc),
			weekStart: time.Monday,
			start:     "2026-10-19",
			lastDay:   "2026-10-25",
		},
	}

	for _, tt := range tts {
		t.Run(tt.name, func(t *testing.T) {
			w := util.WeekOf(tt.ref, loc, tt.weekStart)
			assert.Equal(t, tt.start, w.Start.Format(util.DateFormat))
			assert.Equal(t, tt.lastDay, w.LastDay().Format(util.DateFormat))
			assert.Equal(t, 0, w.Start.Hour())
			assert.Equal(t, 0, w.End.Hour())
			assert.True(t, w.Contains(tt.ref))
		})
	}
}

func TestWeekHasEnded(t *testing.T) {
	loc := madrid(t)
	w := util.WeekOf(time.Date(2026, 11, 25, 0, 0, 0, 0, loc), loc, time.Monday)

	assert.False(t, w.HasEnded(time.Date(2026, 11, 29, 23, 59, 59, 0, loc)))
	assert.True(t, w.HasEnded(time.Date(2026, 11, 30, 0, 0, 0, 0, loc)))
}

func TestLastCompleteWeek(t *testing.T) {
	loc := madrid(t)
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, loc)

	w := util.LastCompleteWeek(now, loc, time.Monday)
	assert.Equal(t, "2026-11-23 to 2026-11-29", w.String())
	assert.True(t, w.HasEnded(now))

	// on the first day of a week, the week before it is the last complete one
	now = time.Date(2026, 11, 30, 0, 0, 1, 0, loc)
	w = util.LastCompleteWeek(now, loc, time.Monday)
	assert.Equal(t, "2026-11-23 to 2026-11-29", w.String())
}

func TestParseWeekday(t *testing.T) {
	d, err := util.ParseWeekday("MONDAY")
	assert.NoError(t, err)
	assert.Equal(t, time.Monday, d)

	d, err = util.ParseWeekday("sunday")
	assert.NoError(t, err)
	assert.Equal(t, time.Sunday, d)

	_, err = util.ParseWeekday("")
	assert.Error(t, err)
}

func TestParseDate(t *testing.T) {
	loc := madrid(t)
	d, err := util.ParseDate("2026-11-24", loc)
	assert.NoError(t, err)
	assert.Equal(t, time.Date(2026, 11, 24, 0, 0, 0, 0, loc), d)

	_, err = util.ParseDate("24/11/2026", loc)
	assert.Error(t, err)
}
