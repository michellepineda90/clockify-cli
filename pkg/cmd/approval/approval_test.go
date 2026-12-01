package approval_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lucassabreu/clockify-cli/api"
	"github.com/lucassabreu/clockify-cli/internal/mocks"
	"github.com/lucassabreu/clockify-cli/pkg/cmd/approval"
	"github.com/lucassabreu/clockify-cli/pkg/cmd/approval/util"
	"github.com/lucassabreu/clockify-cli/pkg/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	ws      = "62f2af744a912b05acc7c79e"
	meID    = "aaaaaaaaaaaaaaaaaaaaaaaa"
	otherID = "bbbbbbbbbbbbbbbbbbbbbbbb"
)

// fakeUI answers Confirm with a fixed value and records the question
type fakeUI struct {
	ui.UI
	answer bool
	asked  []string
}

func (u *fakeUI) Confirm(m string, _ bool) (bool, error) {
	u.asked = append(u.asked, m)
	return u.answer, nil
}

type call struct {
	method string
	path   string
	query  string
	body   string
}

// server is a fake Clockify API. Approval requests are listed by status,
// and time entries are returned for the token owner only.
type server struct {
	t        *testing.T
	requests map[string][]map[string]interface{}
	entries  []map[string]interface{}

	mu    sync.Mutex
	calls []call
}

func (s *server) posts() []call {
	s.mu.Lock()
	defer s.mu.Unlock()
	var ps []call
	for _, c := range s.calls {
		if c.method == "POST" {
			ps = append(ps, c)
		}
	}
	return ps
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.calls = append(s.calls, call{
		r.Method, r.URL.Path, r.URL.RawQuery, string(b)})
	s.mu.Unlock()

	assert.Equal(s.t, "a-key", r.Header.Get("X-Api-Key"))

	write := func(v interface{}) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}

	switch {
	case r.Method == "GET" && r.URL.Path == "/v1/user":
		write(map[string]interface{}{
			"id": meID, "name": "Me",
			"settings": map[string]string{
				"timeZone": "Europe/Madrid", "weekStart": "MONDAY"},
		})
	case r.Method == "GET" &&
		r.URL.Path == "/v1/workspaces/"+ws+"/approval-requests":
		q := r.URL.Query()
		assert.Equal(s.t, "START", q.Get("sort-column"))
		assert.Equal(s.t, "DESCENDING", q.Get("sort-order"))
		if q.Get("page") != "1" {
			write([]interface{}{})
			return
		}
		ls := s.requests[q.Get("status")]
		if ls == nil {
			ls = []map[string]interface{}{}
		}
		write(ls)
	case r.Method == "GET" &&
		r.URL.Path == "/v1/workspaces/"+ws+"/user/"+meID+"/time-entries":
		if r.URL.Query().Get("page") != "1" {
			write([]interface{}{})
			return
		}
		write(s.entries)
	case r.Method == "POST" &&
		r.URL.Path == "/v1/workspaces/"+ws+"/approval-requests/TIMESHEET":
		w.WriteHeader(201)
		write(map[string]interface{}{
			"id":     "new",
			"owner":  map[string]string{"userId": meID},
			"status": map[string]string{"state": "PENDING"},
			"type":   "TIMESHEET",
		})
	default:
		s.t.Errorf("unexpected call %s %s", r.Method, r.URL)
		w.WriteHeader(500)
	}
}

// request builds an approval request in the shape Clockify returns, for a
// week starting on a Monday in Madrid
func request(id, owner, monday, state string) map[string]interface{} {
	loc, _ := time.LoadLocation("Europe/Madrid")
	d, _ := time.ParseInLocation("2006-01-02", monday, loc)
	return map[string]interface{}{
		"approvalRequest": map[string]interface{}{
			"id":          id,
			"workspaceId": ws,
			"dateRange": map[string]string{
				"start": d.UTC().Format(time.RFC3339),
				"end": d.AddDate(0, 0, 7).Add(-time.Second).
					UTC().Format(time.RFC3339),
			},
			"owner": map[string]string{
				"userId": owner, "userName": owner,
				"timeZone": "Europe/Madrid", "startOfWeek": "MONDAY",
			},
			"status": map[string]string{
				"state":             state,
				"updatedAt":         "2026-11-30T10:00:00Z",
				"updatedByUserName": "Boss",
			},
			"type": "TIMESHEET",
		},
		"trackedTime": "PT40H",
		"entries":     []interface{}{},
	}
}

// entry builds a finished time entry, with start in Madrid time
func entry(start string, hours float64) map[string]interface{} {
	loc, _ := time.LoadLocation("Europe/Madrid")
	s, _ := time.ParseInLocation("2006-01-02 15:04", start, loc)
	e := s.Add(time.Duration(hours * float64(time.Hour)))
	return map[string]interface{}{
		"id":     start,
		"userId": meID,
		"timeInterval": map[string]string{
			"start": s.UTC().Format(time.RFC3339),
			"end":   e.UTC().Format(time.RFC3339),
		},
	}
}

func newServer(t *testing.T) *server {
	return &server{
		t: t,
		requests: map[string][]map[string]interface{}{
			"PENDING": {
				request("p-other", otherID, "2026-11-23", "PENDING"),
				request("p-mine", meID, "2026-11-16", "PENDING"),
			},
			"APPROVED": {
				request("a-other", otherID, "2026-11-16", "APPROVED"),
				request("a-mine", meID, "2026-11-09", "APPROVED"),
			},
			"WITHDRAWN_APPROVAL": {
				request("w-mine", meID, "2026-11-02", "WITHDRAWN_APPROVAL"),
			},
		},
		entries: []map[string]interface{}{
			// current week, not ended
			entry("2026-11-30 09:00", 4),
			// last complete week, no request
			entry("2026-11-23 09:00", 8),
			entry("2026-11-27 09:00", 7.5),
			// pending
			entry("2026-11-17 09:00", 8),
			// approved
			entry("2026-11-10 09:00", 8),
			// approval withdrawn
			entry("2026-11-03 09:00", 6),
			// week with a running entry only
			{
				"id": "running", "userId": meID,
				"timeInterval": map[string]interface{}{
					"start": "2026-10-27T08:00:00Z", "end": nil},
			},
		},
	}
}

func run(t *testing.T, s *server, u *fakeUI, args ...string) (
	string, string, error) {
	hs := httptest.NewServer(s)
	t.Cleanup(hs.Close)

	loc, _ := time.LoadLocation("Europe/Madrid")
	old := util.Now
	util.Now = func() time.Time {
		return time.Date(2026, 12, 1, 10, 0, 0, 0, loc)
	}
	t.Cleanup(func() { util.Now = old })

	c, err := api.NewClientFromUrlAndKey("a-key", hs.URL)
	require.NoError(t, err)

	f := mocks.NewMockFactory(t)
	f.On("Client").Return(c, nil)
	f.On("GetWorkspaceID").Return(ws, nil)
	f.On("Config").Return(&mocks.SimpleConfig{TimeZoneLoc: time.UTC}).Maybe()
	if u != nil {
		f.On("UI").Return(u).Maybe()
	}

	cmd := approval.NewCmdApproval(f)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	cmd.SetOut(out)
	cmd.SetErr(errOut)
	cmd.SetArgs(args)

	_, err = cmd.ExecuteC()
	return out.String(), errOut.String(), err
}

func TestList(t *testing.T) {
	s := newServer(t)
	out, _, err := run(t, s, nil, "list")
	require.NoError(t, err)

	assert.Contains(t, out, "2026-11-16 to 2026-11-22")
	assert.Contains(t, out, "pending")
	assert.Contains(t, out, "2026-11-09 to 2026-11-15")
	assert.Contains(t, out, "approved")
	assert.Contains(t, out, "2026-11-02 to 2026-11-08")
	assert.Contains(t, out, "withdrawn (approval)")
	assert.Contains(t, out, "40:00")

	// requests of other users are never shown
	assert.NotContains(t, out, "2026-11-23 to 2026-11-29")
	assert.Empty(t, s.posts())
}

func TestListJSON(t *testing.T) {
	s := newServer(t)
	out, _, err := run(t, s, nil, "list", "--json")
	require.NoError(t, err)

	var rows []map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(out), &rows))
	require.Len(t, rows, 3)

	ids := []string{}
	for _, r := range rows {
		ids = append(ids, r["id"].(string))
	}
	assert.Equal(t, []string{"p-mine", "a-mine", "w-mine"}, ids)
	assert.Equal(t, "2026-11-16", rows[0]["weekStart"])
	assert.Equal(t, "2026-11-22", rows[0]["weekEnd"])
	assert.Equal(t, "pending", rows[0]["status"])
}

func TestReady(t *testing.T) {
	s := newServer(t)
	out, _, err := run(t, s, nil, "ready", "--json")
	require.NoError(t, err)

	var rows []map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(out), &rows))

	weeks := map[string]map[string]interface{}{}
	for _, r := range rows {
		weeks[r["weekStart"].(string)] = r
	}

	// the current week has not ended, pending and approved weeks are done
	assert.NotContains(t, weeks, "2026-11-30")
	assert.NotContains(t, weeks, "2026-11-16")
	assert.NotContains(t, weeks, "2026-11-09")
	// a week with only a running entry has no time logged
	assert.NotContains(t, weeks, "2026-10-26")

	require.Contains(t, weeks, "2026-11-23")
	assert.Equal(t, "15:30", weeks["2026-11-23"]["total"])
	assert.Equal(t, 15.5, weeks["2026-11-23"]["hours"])
	assert.Equal(t, float64(2), weeks["2026-11-23"]["entries"])

	require.Contains(t, weeks, "2026-11-02")
	assert.Equal(t, "withdrawn (approval)",
		weeks["2026-11-02"]["previousStatus"])

	assert.Len(t, rows, 2)
	assert.Empty(t, s.posts())
}

func TestReadyTable(t *testing.T) {
	s := newServer(t)
	s.entries = nil
	out, _, err := run(t, s, nil, "ready")
	require.NoError(t, err)
	assert.Equal(t, "No weeks ready to submit.\n", out)
}

func TestSubmit(t *testing.T) {
	tts := []struct {
		name     string
		args     []string
		answer   bool
		err      string
		posted   string
		outHas   []string
		asked    bool
		changeFn func(*server)
	}{
		{
			name:   "defaults to the last complete week and asks",
			args:   []string{"submit"},
			answer: true,
			asked:  true,
			posted: "2026-11-23T00:00:00Z",
			outHas: []string{
				"Week: 2026-11-23 to 2026-11-29 (Europe/Madrid)",
				"Total: 15:30 in 2 time entries",
				"Submitted 2026-11-23 to 2026-11-29, status: pending",
			},
		},
		{
			name:   "declined confirmation sends nothing",
			args:   []string{"submit"},
			answer: false,
			asked:  true,
			err:    "cancelled, nothing was submitted",
		},
		{
			name:   "--yes skips the question",
			args:   []string{"submit", "--yes"},
			posted: "2026-11-23T00:00:00Z",
		},
		{
			name:   "--week picks the week containing the date",
			args:   []string{"submit", "--week", "2026-11-05", "-y"},
			posted: "2026-11-02T00:00:00Z",
			outHas: []string{"Total: 6:00 in 1 time entries"},
		},
		{
			name: "refuses a week that has not ended",
			args: []string{"submit", "--week", "2026-12-01", "-y"},
			err:  "week 2026-11-30 to 2026-12-06 has not ended yet",
		},
		{
			name: "--force submits a week that has not ended",
			args: []string{
				"submit", "--week", "2026-12-01", "-y", "--force"},
			posted: "2026-11-30T00:00:00Z",
		},
		{
			name: "refuses a pending week",
			args: []string{"submit", "--week", "2026-11-18", "-y", "--force"},
			err: "week 2026-11-16 to 2026-11-22 was already submitted, " +
				"status: pending",
		},
		{
			name: "refuses an approved week",
			args: []string{"submit", "--week", "2026-11-10", "-y"},
			err:  "already submitted, status: approved",
		},
		{
			name: "pending request of another user does not block",
			args: []string{"submit", "-y"},
			// p-other is pending for 2026-11-23, but it is not mine
			posted: "2026-11-23T00:00:00Z",
		},
		{
			name: "refuses a week with no time logged",
			args: []string{"submit", "--week", "2026-10-28", "-y"},
			err:  "week 2026-10-26 to 2026-11-01 has no time logged",
		},
		{
			name: "dry run stops before the request",
			args: []string{"submit", "--dry-run"},
			outHas: []string{
				"Week: 2026-11-23 to 2026-11-29",
				"Dry run: would send POST v1/workspaces/" + ws +
					"/approval-requests/TIMESHEET with period WEEKLY and " +
					"periodStart 2026-11-23T00:00:00Z. Nothing was submitted.",
			},
		},
		{
			name: "invalid date",
			args: []string{"submit", "--week", "23/11/2026"},
			err:  "invalid date",
		},
	}

	for _, tt := range tts {
		t.Run(tt.name, func(t *testing.T) {
			s := newServer(t)
			u := &fakeUI{answer: tt.answer}
			out, _, err := run(t, s, u, tt.args...)

			if tt.asked {
				assert.Len(t, u.asked, 1)
			} else {
				assert.Empty(t, u.asked)
			}

			if tt.err != "" {
				require.Error(t, err)
				assert.Regexp(t, tt.err, err.Error())
			} else {
				require.NoError(t, err)
			}

			for _, h := range tt.outHas {
				assert.Contains(t, out, h)
			}

			ps := s.posts()
			if tt.posted == "" {
				assert.Empty(t, ps, "should not submit")
				return
			}

			require.Len(t, ps, 1)
			assert.Equal(t,
				"/v1/workspaces/"+ws+"/approval-requests/TIMESHEET",
				ps[0].path)
			assert.JSONEq(t, fmt.Sprintf(
				`{"period":"WEEKLY","periodStart":%q}`, tt.posted),
				strings.TrimSpace(ps[0].body))
		})
	}
}

func TestSubmitJSON(t *testing.T) {
	s := newServer(t)
	out, errOut, err := run(t, s, &fakeUI{}, "submit", "-y", "--json")
	require.NoError(t, err)

	var ar map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(out), &ar))
	assert.Equal(t, "new", ar["id"])
	assert.Contains(t, errOut, "Week: 2026-11-23 to 2026-11-29")
	assert.Len(t, s.posts(), 1)
}
