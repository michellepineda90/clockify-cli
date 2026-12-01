// Package approval has the commands to submit timesheets for approval
package approval

import (
	"github.com/MakeNowJust/heredoc"
	"github.com/lucassabreu/clockify-cli/pkg/cmd/approval/list"
	"github.com/lucassabreu/clockify-cli/pkg/cmd/approval/ready"
	"github.com/lucassabreu/clockify-cli/pkg/cmd/approval/submit"
	"github.com/lucassabreu/clockify-cli/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// NewCmdApproval represents the approval command group
func NewCmdApproval(f cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "approval",
		Aliases: []string{"approvals", "timesheet"},
		Short:   "List and submit your weekly timesheets for approval",
		Long: heredoc.Doc(`
			List and submit your own timesheets for approval, the same as
			"Submit for approval" in Clockify's web app.

			Weeks use the time zone and first day of the week from your
			Clockify profile settings.

			These commands only read and submit the timesheet of the user who
			owns the token. Requests of other users are never shown.
		`),
	}

	cmd.AddCommand(
		list.NewCmdList(f),
		ready.NewCmdReady(f),
		submit.NewCmdSubmit(f),
	)

	return cmd
}
