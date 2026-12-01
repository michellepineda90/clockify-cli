package util

import (
	"sort"
	"time"

	"github.com/lucassabreu/clockify-cli/api"
	"github.com/lucassabreu/clockify-cli/api/dto"
	"github.com/lucassabreu/clockify-cli/pkg/cmdutil"
)

// Now is the clock used by the approval commands; tests replace it
var Now = time.Now

// PageSize used when listing approval requests
const PageSize = 200

// Context has what the approval commands need about the token owner
type Context struct {
	Client    api.Client
	Workspace string
	User      dto.User
	Location  *time.Location
	WeekStart time.Weekday
}

// Load reads the client, workspace and the token owner. The time zone and
// the first day of the week come from the user's Clockify settings, falling
// back to the CLI's time zone and Monday.
func Load(f cmdutil.Factory) (Context, error) {
	ctx := Context{}

	c, err := f.Client()
	if err != nil {
		return ctx, err
	}
	ctx.Client = c

	if ctx.Workspace, err = f.GetWorkspaceID(); err != nil {
		return ctx, err
	}

	if ctx.User, err = c.GetMe(); err != nil {
		return ctx, err
	}

	ctx.Location = f.Config().TimeZone()
	if tz := ctx.User.Settings.TimeZone; tz != "" {
		if l, err := time.LoadLocation(tz); err == nil {
			ctx.Location = l
		}
	}

	ctx.WeekStart = time.Monday
	if ws := ctx.User.Settings.WeekStart; ws != "" {
		if d, err := ParseWeekday(ws); err == nil {
			ctx.WeekStart = d
		}
	}

	return ctx, nil
}

// MyRequests lists the approval requests owned by the token owner, newest
// first. Requests of other users are dropped as each page arrives. When
// `since` is set, paging stops once requests start before it.
//
// Clockify only lists PENDING, APPROVED and WITHDRAWN_APPROVAL requests;
// REJECTED and WITHDRAWN_SUBMISSION ones are not returned by the API.
func (ctx Context) MyRequests(since *time.Time) (
	[]dto.ApprovalRequestDetails, error) {
	seen := map[string]bool{}
	ls := make([]dto.ApprovalRequestDetails, 0)

	for _, status := range api.ApprovalListStatuses {
		for page := 1; ; page++ {
			rs, err := ctx.Client.GetApprovalRequests(
				api.GetApprovalRequestsParam{
					Workspace:  ctx.Workspace,
					Status:     status,
					SortColumn: api.ApprovalSortByStart,
					SortOrder:  api.SortDescending,
					PaginationParam: api.PaginationParam{
						Page:     page,
						PageSize: PageSize,
					},
				})
			if err != nil {
				return ls, err
			}

			for _, r := range rs {
				ar := r.ApprovalRequest
				if ar.Owner.UserID != ctx.User.ID || seen[ar.ID] {
					continue
				}
				if since != nil && ar.DateRange.End.Before(*since) {
					continue
				}
				seen[ar.ID] = true
				ls = append(ls, r)
			}

			if len(rs) < PageSize {
				break
			}

			last := rs[len(rs)-1].ApprovalRequest.DateRange.End
			if since != nil && last.Before(*since) {
				break
			}
		}
	}

	sort.SliceStable(ls, func(i, j int) bool {
		return ls[i].ApprovalRequest.DateRange.Start.After(
			ls[j].ApprovalRequest.DateRange.Start)
	})

	return ls, nil
}

// Requests drops the totals and keeps only the approval requests
func Requests(ds []dto.ApprovalRequestDetails) []dto.ApprovalRequest {
	ls := make([]dto.ApprovalRequest, len(ds))
	for i := range ds {
		ls[i] = ds[i].ApprovalRequest
	}
	return ls
}

// MyTimeEntries lists the token owner's time entries between start and end
func (ctx Context) MyTimeEntries(start, end time.Time) (
	[]dto.TimeEntryImpl, error) {
	return ctx.Client.GetUserTimeEntries(api.GetUserTimeEntriesParam{
		Workspace:       ctx.Workspace,
		UserID:          ctx.User.ID,
		Start:           &start,
		End:             &end,
		PaginationParam: api.AllPages(),
	})
}
