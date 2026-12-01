package ready

import (
	"github.com/MakeNowJust/heredoc"
	"github.com/lucassabreu/clockify-cli/pkg/cmd/approval/util"
	"github.com/lucassabreu/clockify-cli/pkg/cmdutil"
	output "github.com/lucassabreu/clockify-cli/pkg/output/approval"
	"github.com/spf13/cobra"
)

// NewCmdReady lists past weeks with time logged and no submission
func NewCmdReady(f cmdutil.Factory) *cobra.Command {
	var (
		asJSON bool
		weeks  int
		since  string
	)

	cmd := &cobra.Command{
		Use:   "ready",
		Short: "List past weeks with time logged that were not submitted",
		Long: heredoc.Doc(`
			Lists weeks that have fully ended, have time logged, and have no
			pending or approved request, with the total time of each.

			A week whose last request was rejected or withdrawn is listed too,
			with that status in the "Previous status" column.

			By default the last 8 complete weeks are checked; use --weeks or
			--since to look further back.
		`),
		Example: heredoc.Doc(`
			$ clockify-cli approval ready
			+--------------------------+-------+---------+-----------------+
			|           WEEK           | TOTAL | ENTRIES | PREVIOUS STATUS |
			+--------------------------+-------+---------+-----------------+
			| 2026-11-23 to 2026-11-29 | 38:30 |      13 |                 |
			+--------------------------+-------+---------+-----------------+

			$ clockify-cli approval ready --weeks 4 --json
		`),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, err := util.Load(f)
			if err != nil {
				return err
			}

			now := util.Now()
			last := util.LastCompleteWeek(now, ctx.Location, ctx.WeekStart)
			first := last
			if since != "" {
				t, err := util.ParseDate(since, ctx.Location)
				if err != nil {
					return err
				}
				first = util.WeekOf(t, ctx.Location, ctx.WeekStart)
			} else {
				for i := 1; i < weeks; i++ {
					first = first.Previous()
				}
			}

			tes, err := ctx.MyTimeEntries(first.Start, last.End)
			if err != nil {
				return err
			}

			ds, err := ctx.MyRequests(&first.Start)
			if err != nil {
				return err
			}

			rws := util.ReadyWeeks(
				util.SumByWeek(tes, ctx.Location, ctx.WeekStart),
				util.Requests(ds),
				now, ctx.Location, ctx.WeekStart,
			)

			rows := make([]output.ReadyRow, len(rws))
			for i, r := range rws {
				rows[i] = output.ReadyRow{
					WeekStart: r.Week.Start.Format(util.DateFormat),
					WeekEnd:   r.Week.LastDay().Format(util.DateFormat),
					Hours:     roundHours(r.Total.Hours()),
					Total:     util.FormatHours(r.Total),
					Entries:   r.Entries,
				}
				if r.LastRequest != nil {
					rows[i].PreviousStatus =
						output.StatusLabel(r.LastRequest.Status.State)
				}
			}

			if asJSON {
				return output.PrintJSON(rows, cmd.OutOrStdout())
			}
			return output.PrintReady(rows, cmd.OutOrStdout())
		},
	}

	cmd.Flags().BoolVarP(&asJSON, "json", "j", false, "print as json")
	cmd.Flags().IntVar(&weeks, "weeks", 8,
		"how many complete weeks to check, counting back from the last one")
	cmd.Flags().StringVar(&since, "since", "",
		"check every week from the one containing this date (YYYY-MM-DD)")

	return cmd
}

func roundHours(h float64) float64 {
	return float64(int64(h*100+0.5)) / 100
}
