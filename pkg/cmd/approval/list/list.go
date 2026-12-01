package list

import (
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/lucassabreu/clockify-cli/api/dto"
	"github.com/lucassabreu/clockify-cli/pkg/cmd/approval/util"
	"github.com/lucassabreu/clockify-cli/pkg/cmdutil"
	output "github.com/lucassabreu/clockify-cli/pkg/output/approval"
	"github.com/spf13/cobra"
)

// NewCmdList lists the token owner's submitted weeks
func NewCmdList(f cmdutil.Factory) *cobra.Command {
	var (
		asJSON bool
		since  string
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List your weeks submitted for approval",
		Long: heredoc.Doc(`
			Lists your timesheets that were submitted for approval, with the
			week and its status: pending, approved or withdrawn (approval).

			Only your own requests are shown, even if your role can see the
			requests of other users.

			Clockify's API does not list rejected requests, or requests the
			submitter withdrew, so those weeks do not appear here. They show
			up in "approval ready" instead.
		`),
		Example: heredoc.Doc(`
			$ clockify-cli approval list
			+--------------------------+----------+-----------+------------+----------+
			|           WEEK           |  STATUS  |  TRACKED  |  UPDATED   |    BY    |
			+--------------------------+----------+-----------+------------+----------+
			| 2026-11-23 to 2026-11-29 | pending  | 40:00     | 2026-11-30 | John Due |
			+--------------------------+----------+-----------+------------+----------+

			$ clockify-cli approval list --since 2026-10-01 --json
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, err := util.Load(f)
			if err != nil {
				return err
			}

			var sinceTime *time.Time
			if since != "" {
				t, err := util.ParseDate(since, ctx.Location)
				if err != nil {
					return err
				}
				sinceTime = &t
			}

			ds, err := ctx.MyRequests(sinceTime)
			if err != nil {
				return err
			}

			rows := make([]output.RequestRow, len(ds))
			for i, d := range ds {
				rows[i] = row(ctx, d)
			}

			if asJSON {
				return output.PrintJSON(rows, cmd.OutOrStdout())
			}
			return output.PrintRequests(rows, cmd.OutOrStdout())
		},
	}

	cmd.Flags().BoolVarP(&asJSON, "json", "j", false, "print as json")
	cmd.Flags().StringVar(&since, "since", "",
		"only weeks ending on or after this date (YYYY-MM-DD)")

	return cmd
}

func row(ctx util.Context, d dto.ApprovalRequestDetails) output.RequestRow {
	ar := d.ApprovalRequest
	w := util.WeekOfRequest(ar, ctx.Location, ctx.WeekStart)

	tracked := d.TrackedTime
	if dur, err := dto.StringToDuration(d.TrackedTime); err == nil {
		tracked = util.FormatHours(dur)
	}

	return output.RequestRow{
		ID:        ar.ID,
		WeekStart: w.Start.Format(util.DateFormat),
		WeekEnd:   w.LastDay().Format(util.DateFormat),
		Status:    output.StatusLabel(ar.Status.State),
		State:     ar.Status.State,
		Tracked:   tracked,
		UpdatedAt: ar.Status.UpdatedAt,
		UpdatedBy: ar.Status.UpdatedByUserName,
		Note:      ar.Status.Note,
	}
}
