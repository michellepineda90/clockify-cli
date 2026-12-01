package api_test

import (
	"testing"
	"time"

	"github.com/lucassabreu/clockify-cli/api"
	"github.com/lucassabreu/clockify-cli/api/dto"
)

func TestGetApprovalRequests(t *testing.T) {
	errPrefix := `get approval requests.*: `
	uri := "/v1/workspaces/" + exampleID + "/approval-requests"
	start := time.Date(2026, 11, 22, 23, 0, 0, 0, time.UTC)
	end := time.Date(2026, 11, 29, 22, 59, 59, 0, time.UTC)

	tts := []testCase{
		&simpleTestCase{
			name:  "requires workspace",
			param: api.GetApprovalRequestsParam{},
			err:   errPrefix + "workspace is required",
		},
		&simpleTestCase{
			name:  "valid workspace",
			param: api.GetApprovalRequestsParam{Workspace: "w"},
			err:   errPrefix + "workspace .* is not valid ID",
		},
		&simpleTestCase{
			name: "rejected is not a valid filter",
			param: api.GetApprovalRequestsParam{
				Workspace: exampleID,
				Status:    "REJECTED",
			},
			err: errPrefix + "valid options for status are PENDING, " +
				"APPROVED and WITHDRAWN_APPROVAL",
		},
		&simpleTestCase{
			name: "all parameters",
			param: api.GetApprovalRequestsParam{
				Workspace:  exampleID,
				Status:     "PENDING",
				SortColumn: api.ApprovalSortByStart,
				SortOrder:  api.SortDescending,
				PaginationParam: api.PaginationParam{
					Page: 2, PageSize: 200},
			},

			requestMethod: "get",
			requestUrl: uri + "?page=2&page-size=200" +
				"&sort-column=START&sort-order=DESCENDING&status=PENDING",

			responseStatus: 200,
			responseBody: `[{
				"approvalRequest": {
					"id": "r1",
					"workspaceId": "` + exampleID + `",
					"dateRange": {
						"start": "2026-11-22T23:00:00Z",
						"end": "2026-11-29T22:59:59Z"
					},
					"owner": {
						"userId": "u1", "userName": "Me",
						"timeZone": "Europe/Madrid", "startOfWeek": "MONDAY"
					},
					"status": {"state": "PENDING", "note": ""},
					"type": "TIMESHEET"
				},
				"trackedTime": "PT38H30M",
				"entries": [{"id": "e1"}],
				"expenses": []
			}]`,

			result: []dto.ApprovalRequestDetails{{
				ApprovalRequest: dto.ApprovalRequest{
					ID:          "r1",
					WorkspaceID: exampleID,
					DateRange: dto.ApprovalDateRange{
						Start: start, End: end},
					Owner: dto.ApprovalUser{
						UserID: "u1", UserName: "Me",
						TimeZone: "Europe/Madrid", StartOfWeek: "MONDAY",
					},
					Status: dto.ApprovalRequestStatus{
						State: dto.ApprovalStatusPending},
					Type: "TIMESHEET",
				},
				TrackedTime: "PT38H30M",
			}},
		},
		&simpleTestCase{
			name: "error response",
			param: api.GetApprovalRequestsParam{
				Workspace:       exampleID,
				PaginationParam: api.PaginationParam{Page: 1},
			},

			requestMethod: "get",
			requestUrl:    uri + "?page=1&page-size=50",

			responseStatus: 400,
			responseBody:   `{"code": 501, "message":"bad status"}`,

			err: errPrefix + `bad status \(code: 501\)`,
		},
	}

	for _, tt := range tts {
		runClient(t, tt,
			func(c api.Client, p interface{}) (interface{}, error) {
				return c.GetApprovalRequests(
					p.(api.GetApprovalRequestsParam))
			})
	}
}

func TestSubmitApprovalRequest(t *testing.T) {
	errPrefix := `submit approval request: `
	uri := "/v1/workspaces/" + exampleID + "/approval-requests/TIMESHEET"
	madrid, _ := time.LoadLocation("Europe/Madrid")
	weekStart := time.Date(2026, 11, 23, 0, 0, 0, 0, madrid)

	tts := []testCase{
		&simpleTestCase{
			name:  "requires workspace",
			param: api.SubmitApprovalRequestParam{},
			err:   errPrefix + "workspace is required",
		},
		&simpleTestCase{
			name: "requires period",
			param: api.SubmitApprovalRequestParam{
				Workspace: exampleID, PeriodStart: weekStart},
			err: errPrefix + "period is required",
		},
		&simpleTestCase{
			name: "valid period",
			param: api.SubmitApprovalRequestParam{
				Workspace: exampleID, Period: "DAILY",
				PeriodStart: weekStart},
			err: errPrefix + "valid options for period are WEEKLY, " +
				"SEMI_MONTHLY and MONTHLY",
		},
		&simpleTestCase{
			name: "requires period start",
			param: api.SubmitApprovalRequestParam{
				Workspace: exampleID, Period: "WEEKLY"},
			err: errPrefix + "period start is required",
		},
		&simpleTestCase{
			name: "sends the calendar date of the week start",
			param: api.SubmitApprovalRequestParam{
				Workspace:   exampleID,
				Period:      "WEEKLY",
				PeriodStart: weekStart,
			},

			requestMethod: "post",
			requestUrl:    uri,
			requestBody: `{"period":"WEEKLY",` +
				`"periodStart":"2026-11-23T00:00:00Z"}`,

			responseStatus: 201,
			responseBody: `{"id":"r1",` +
				`"status":{"state":"PENDING"},"type":"TIMESHEET"}`,

			result: dto.ApprovalRequest{
				ID:     "r1",
				Status: dto.ApprovalRequestStatus{State: "PENDING"},
				Type:   "TIMESHEET",
			},
		},
		&simpleTestCase{
			name: "error response",
			param: api.SubmitApprovalRequestParam{
				Workspace:   exampleID,
				Period:      "WEEKLY",
				PeriodStart: weekStart,
			},

			requestMethod: "post",
			requestUrl:    uri,
			requestBody: `{"period":"WEEKLY",` +
				`"periodStart":"2026-11-23T00:00:00Z"}`,

			responseStatus: 400,
			responseBody: `{"code": 501,` +
				`"message":"Approval request already exists"}`,

			err: errPrefix + `Approval request already exists \(code: 501\)`,
		},
	}

	for _, tt := range tts {
		runClient(t, tt,
			func(c api.Client, p interface{}) (interface{}, error) {
				return c.SubmitApprovalRequest(
					p.(api.SubmitApprovalRequestParam))
			})
	}
}
