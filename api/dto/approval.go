package dto

import (
	"net/url"
	"time"
)

// ApprovalStatus is the state of an approval request
type ApprovalStatus string

// Approval request states
const (
	ApprovalStatusPending             ApprovalStatus = "PENDING"
	ApprovalStatusApproved            ApprovalStatus = "APPROVED"
	ApprovalStatusRejected            ApprovalStatus = "REJECTED"
	ApprovalStatusWithdrawnSubmission ApprovalStatus = "WITHDRAWN_SUBMISSION"
	ApprovalStatusWithdrawnApproval   ApprovalStatus = "WITHDRAWN_APPROVAL"
)

// ApprovalDateRange is the period covered by an approval request
type ApprovalDateRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// ApprovalUser identifies who owns or created an approval request
type ApprovalUser struct {
	UserID      string `json:"userId"`
	UserName    string `json:"userName"`
	UserEmail   string `json:"userEmail,omitempty"`
	TimeZone    string `json:"timeZone,omitempty"`
	StartOfWeek string `json:"startOfWeek,omitempty"`
}

// ApprovalRequestStatus is the current state of an approval request
type ApprovalRequestStatus struct {
	State             ApprovalStatus `json:"state"`
	Note              string         `json:"note"`
	UpdatedAt         *time.Time     `json:"updatedAt"`
	UpdatedBy         string         `json:"updatedBy"`
	UpdatedByUserName string         `json:"updatedByUserName"`
}

// ApprovalRequest DTO
type ApprovalRequest struct {
	ID          string                `json:"id"`
	WorkspaceID string                `json:"workspaceId"`
	DateRange   ApprovalDateRange     `json:"dateRange"`
	Owner       ApprovalUser          `json:"owner"`
	Creator     ApprovalUser          `json:"creator"`
	Status      ApprovalRequestStatus `json:"status"`
	Type        string                `json:"type,omitempty"`
}

// ApprovalRequestDetails is one item of the approval requests list, with
// the request and its totals. Time entries and expenses are not kept.
type ApprovalRequestDetails struct {
	ApprovalRequest ApprovalRequest `json:"approvalRequest"`
	TrackedTime     string          `json:"trackedTime"`
	BillableTime    string          `json:"billableTime"`
	PendingTime     string          `json:"pendingTime"`
	ApprovedTime    string          `json:"approvedTime"`
}

// GetApprovalRequestsRequest to list approval requests of a workspace
type GetApprovalRequestsRequest struct {
	Status     string
	SortColumn string
	SortOrder  string

	pagination
}

// WithPagination add pagination to the GetApprovalRequestsRequest
func (r GetApprovalRequestsRequest) WithPagination(page, size int) PaginatedRequest {
	r.pagination = newPagination(page, size)
	return r
}

// AppendToQuery decorates the URL with the query string needed for this Request
func (r GetApprovalRequestsRequest) AppendToQuery(u *url.URL) *url.URL {
	u = r.pagination.AppendToQuery(u)

	v := u.Query()
	if r.Status != "" {
		v.Add("status", r.Status)
	}
	if r.SortColumn != "" {
		v.Add("sort-column", r.SortColumn)
	}
	if r.SortOrder != "" {
		v.Add("sort-order", r.SortOrder)
	}
	u.RawQuery = v.Encode()

	return u
}

// Approval periods accepted by Clockify
const (
	ApprovalPeriodWeekly      = "WEEKLY"
	ApprovalPeriodSemiMonthly = "SEMI_MONTHLY"
	ApprovalPeriodMonthly     = "MONTHLY"
)

// SubmitApprovalRequest is the body to submit a period for approval
type SubmitApprovalRequest struct {
	Period      string `json:"period"`
	PeriodStart string `json:"periodStart"`
}
