package submit

import (
	"errors"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/lucassabreu/clockify-cli/api"
	"github.com/lucassabreu/clockify-cli/api/dto"
	"github.com/lucassabreu/clockify-cli/pkg/cmd/approval/util"
	"github.com/lucassabreu/clockify-cli/pkg/cmdutil"
	output "github.com/lucassabreu/clockify-cli/pkg/output/approval"
	"github.com/spf13/cobra"
)

// NewCmdSubmit submits one week of the token owner's timesheet
func NewCmdSubmit(f cmdutil.Factory) *cobra.Command {
	var (
		week   string
		yes    bool
		force  bool
		dryRun bool
		asJSON bool
	)

	cmd := &cobra.Command{
		Use:   "submit",
		Short: "Submit one week of your timesheet for approval",
		Long: heredoc.Doc(`
			Submits one week of your timesheet for approval, the same as
			"Submit for approval" in Clockify's web app.

			Without --week, the last complete week is submitted. With --week,
			the week containing that date is submitted.

			The week and its total are shown, and you are asked to confirm
			unless --yes is set. A week that has not ended yet, or that has
			no time logged, is refused unless --force is set. A week that is
			already pending or approved is always refused.

			Use --dry-run to see what would be submitted without sending it.
		`),
		Example: heredoc.Doc(`
			$ clockify-cli approval submit
			Week: 2026-11-23 to 2026-11-29 (Europe/Madrid)
			Total: 38:30 in 13 time entries
			? Submit this week for approval? Yes
			Submitted 2026-11-23 to 2026-11-29, status: pending

			$ clockify-cli approval submit --week 2026-11-18 --yes
			$ clockify-cli approval submit --dry-run
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, err := util.Load(f)
			if err != nil {
				return err
			}

			now := util.Now()
			w := util.LastCompleteWeek(now, ctx.Location, ctx.WeekStart)
			if week != "" {
				t, err := util.ParseDate(week, ctx.Location)
				if err != nil {
					return err
				}
				w = util.WeekOf(t, ctx.Location, ctx.WeekStart)
			}

			if !w.HasEnded(now) && !force {
				return fmt.Errorf(
					"week %s has not ended yet, use --force to submit it anyway",
					w)
			}

			ds, err := ctx.MyRequests(&w.Start)
			if err != nil {
				return err
			}
			if r := util.FindRequestForWeek(
				w, util.Requests(ds), ctx.Location, ctx.WeekStart,
			); r != nil && util.IsBlocking(r.Status.State) {
				return fmt.Errorf("week %s was already submitted, status: %s",
					w, output.StatusLabel(r.Status.State))
			}

			tes, err := ctx.MyTimeEntries(w.Start, w.End)
			if err != nil {
				return err
			}

			var total util.WeekTotal
			for _, wt := range util.SumByWeek(
				tes, ctx.Location, ctx.WeekStart) {
				if wt.Week.Start.Equal(w.Start) {
					total = wt
				}
			}

			if total.Total <= 0 && !force {
				return fmt.Errorf(
					"week %s has no time logged, use --force to submit it anyway",
					w)
			}

			// with --json the summary goes to stderr so stdout stays valid JSON
			info := cmd.OutOrStdout()
			if asJSON {
				info = cmd.ErrOrStderr()
			}
			fmt.Fprintf(info, "Week: %s (%s)\nTotal: %s in %d time entries\n",
				w, ctx.Location, util.FormatHours(total.Total), total.Entries)

			if dryRun {
				fmt.Fprintf(info,
					"Dry run: would send POST v1/workspaces/%s/"+
						"approval-requests/TIMESHEET with period %s and "+
						"periodStart %sT00:00:00Z. Nothing was submitted.\n",
					ctx.Workspace, dto.ApprovalPeriodWeekly,
					w.Start.Format(util.DateFormat))
				return nil
			}

			if !yes {
				ok, err := f.UI().Confirm(
					"Submit this week for approval?", false)
				if err != nil {
					return err
				}
				if !ok {
					return errors.New("cancelled, nothing was submitted")
				}
			}

			ar, err := ctx.Client.SubmitApprovalRequest(
				api.SubmitApprovalRequestParam{
					Workspace:   ctx.Workspace,
					Period:      dto.ApprovalPeriodWeekly,
					PeriodStart: w.Start,
				})
			if err != nil {
				return err
			}

			if asJSON {
				return output.PrintJSON(ar, cmd.OutOrStdout())
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(),
				"Submitted %s, status: %s\n",
				w, output.StatusLabel(ar.Status.State))
			return err
		},
	}

	cmd.Flags().StringVar(&week, "week", "",
		"any date (YYYY-MM-DD) inside the week to submit "+
			"(default: the last complete week)")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false,
		"submit without asking for confirmation")
	cmd.Flags().BoolVar(&force, "force", false,
		"submit even if the week has not ended or has no time logged")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false,
		"show what would be submitted and stop before sending it")
	cmd.Flags().BoolVarP(&asJSON, "json", "j", false,
		"print the created approval request as json")

	return cmd
}
