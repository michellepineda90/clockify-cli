package api

import (
	"fmt"
	"time"

	"github.com/lucassabreu/clockify-cli/api/dto"
)

// Approval request statuses that can be used to filter
// GetApprovalRequests. Clockify does not accept REJECTED or
// WITHDRAWN_SUBMISSION as filters.
var ApprovalListStatuses = []string{
	string(dto.ApprovalStatusPending),
	string(dto.ApprovalStatusApproved),
	string(dto.ApprovalStatusWithdrawnApproval),
}

// Sort options for GetApprovalRequests
const (
	ApprovalSortByStart     = "START"
	ApprovalSortByUpdatedAt = "UPDATED_AT"
	SortAscending           = "ASCENDING"
	SortDescending          = "DESCENDING"
)

// GetApprovalRequestsParam params to list approval requests
type GetApprovalRequestsParam struct {
	Workspace  string
	Status     string
	SortColumn string
	SortOrder  string

	PaginationParam
}

// GetApprovalRequests lists the approval requests of a workspace.
// Admins and managers receive the requests of other users too, so callers
// must filter by owner.
func (c *client) GetApprovalRequests(p GetApprovalRequestsParam) (
	ls []dto.ApprovalRequestDetails, err error) {
	defer wrapError(&err, "get approval requests")

	if err = checkWorkspace(p.Workspace); err != nil {
		return ls, err
	}

	if p.Status != "" {
		if err = shouldBeOneOf(
			field("status"), p.Status, ApprovalListStatuses); err != nil {
			return ls, err
		}
	}

	return paginate[dto.ApprovalRequestDetails](
		c,
		"GET",
		fmt.Sprintf("v1/workspaces/%s/approval-requests", p.Workspace),
		p.PaginationParam,
		dto.GetApprovalRequestsRequest{
			Status:     p.Status,
			SortColumn: p.SortColumn,
			SortOrder:  p.SortOrder,
		},
		"GetApprovalRequests",
	)
}

// SubmitApprovalRequestParam params to submit a period for approval
type SubmitApprovalRequestParam struct {
	Workspace string
	// Period must match the workspace setting: WEEKLY, SEMI_MONTHLY or
	// MONTHLY
	Period string
	// PeriodStart is the first day of the period. Only its calendar date
	// is sent.
	PeriodStart time.Time
}

// SubmitApprovalRequest submits a period of the token owner's timesheet for
// approval, using POST /v1/workspaces/{workspaceId}/approval-requests/TIMESHEET
func (c *client) SubmitApprovalRequest(p SubmitApprovalRequestParam) (
	ar dto.ApprovalRequest, err error) {
	defer wrapError(&err, "submit approval request")

	if err = checkWorkspace(p.Workspace); err != nil {
		return ar, err
	}

	if err = required(map[field]string{field("period"): p.Period}); err != nil {
		return ar, err
	}

	if err = shouldBeOneOf(field("period"), p.Period, []string{
		dto.ApprovalPeriodWeekly,
		dto.ApprovalPeriodSemiMonthly,
		dto.ApprovalPeriodMonthly,
	}); err != nil {
		return ar, err
	}

	if p.PeriodStart.IsZero() {
		return ar, RequiredFieldError{Field: "period start"}
	}

	r, err := c.NewRequest(
		"POST",
		fmt.Sprintf(
			"v1/workspaces/%s/approval-requests/TIMESHEET", p.Workspace),
		dto.SubmitApprovalRequest{
			Period: p.Period,
			// Clockify's documented format is yyyy-MM-ddThh:mm:ssZ; the
			// calendar date of the period start is sent at 00:00 UTC, as in
			// the documented example
			PeriodStart: p.PeriodStart.Format("2006-01-02") + "T00:00:00Z",
		},
	)
	if err != nil {
		return ar, err
	}

	_, err = c.Do(r, &ar, "SubmitApprovalRequest")
	return ar, err
}
