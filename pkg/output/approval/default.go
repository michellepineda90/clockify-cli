// Package approval prints approval requests and weeks ready to submit
package approval

import (
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/lucassabreu/clockify-cli/api/dto"
	"github.com/olekukonko/tablewriter"
)

const dateFormat = "2006-01-02"

// StatusLabel turns a Clockify state into a short lower case label
func StatusLabel(s dto.ApprovalStatus) string {
	switch s {
	case dto.ApprovalStatusPending:
		return "pending"
	case dto.ApprovalStatusApproved:
		return "approved"
	case dto.ApprovalStatusRejected:
		return "rejected"
	case dto.ApprovalStatusWithdrawnSubmission:
		return "withdrawn"
	case dto.ApprovalStatusWithdrawnApproval:
		return "withdrawn (approval)"
	default:
		return strings.ToLower(string(s))
	}
}

// RequestRow is one submitted week, as shown by `approval list`
type RequestRow struct {
	ID        string             `json:"id"`
	WeekStart string             `json:"weekStart"`
	WeekEnd   string             `json:"weekEnd"`
	Status    string             `json:"status"`
	State     dto.ApprovalStatus `json:"state"`
	Tracked   string             `json:"trackedTime"`
	UpdatedAt *time.Time         `json:"updatedAt,omitempty"`
	UpdatedBy string             `json:"updatedBy,omitempty"`
	Note      string             `json:"note,omitempty"`
}

// ReadyRow is one week ready to submit, as shown by `approval ready`
type ReadyRow struct {
	WeekStart      string  `json:"weekStart"`
	WeekEnd        string  `json:"weekEnd"`
	Hours          float64 `json:"hours"`
	Total          string  `json:"total"`
	Entries        int     `json:"entries"`
	PreviousStatus string  `json:"previousStatus,omitempty"`
}

// PrintRequests prints the submitted weeks as a table
func PrintRequests(rs []RequestRow, w io.Writer) error {
	if len(rs) == 0 {
		_, err := io.WriteString(w, "No submitted weeks found.\n")
		return err
	}

	tw := tablewriter.NewWriter(w)
	tw.SetHeader([]string{"Week", "Status", "Tracked", "Updated", "By"})
	for _, r := range rs {
		updated := ""
		if r.UpdatedAt != nil {
			updated = r.UpdatedAt.Format(dateFormat)
		}
		tw.Append([]string{
			r.WeekStart + " to " + r.WeekEnd,
			r.Status,
			r.Tracked,
			updated,
			r.UpdatedBy,
		})
	}
	tw.Render()
	return nil
}

// PrintReady prints the weeks ready to submit as a table
func PrintReady(rs []ReadyRow, w io.Writer) error {
	if len(rs) == 0 {
		_, err := io.WriteString(w, "No weeks ready to submit.\n")
		return err
	}

	tw := tablewriter.NewWriter(w)
	tw.SetHeader([]string{"Week", "Total", "Entries", "Previous status"})
	for _, r := range rs {
		tw.Append([]string{
			r.WeekStart + " to " + r.WeekEnd,
			r.Total,
			strconv.Itoa(r.Entries),
			r.PreviousStatus,
		})
	}
	tw.Render()
	return nil
}

// PrintJSON prints any value as indented JSON
func PrintJSON(v interface{}, w io.Writer) error {
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(v)
}
