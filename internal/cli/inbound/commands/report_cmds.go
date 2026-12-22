package commands

import (
	"github.com/spf13/cobra"
)

// @implements(CLI-REP-001#20f4fc3e, CLI-IN-016#571896e3)
func (r *runner) reportCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "report [<id>]",
		Short: "List rules, units, ingress points and their tag locations",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return usagef("report accepts at most one document identifier")
			}
			f, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			id := ""
			if len(args) == 1 {
				id = args[0]
			}
			report, err := r.q.Report(cmd.Context(), id)
			if err != nil {
				return err
			}
			if f == "md" {
				return r.writeText(renderMappingReport(report))
			}
			return r.writeJSON(mappingReportToDTO(report))
		}),
	}
	cmd.Flags().StringVar(&format, "format", "json", "output format: json or md")
	return cmd
}
