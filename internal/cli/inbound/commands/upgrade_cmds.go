package commands

import (
	"github.com/spf13/cobra"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// @implements(CLI-UPGRADE-001#ecd7f4e1, CLI-IN-019#19909296)
func (r *runner) upgradeCmd() *cobra.Command {
	var check bool
	var version string
	var force bool
	cmd := &cobra.Command{
		Use:   "upgrade",
		Short: "Update the tropis executable from GitHub Releases",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			format, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			if cmd.Flags().Changed("version") {
				if err := requireString(version, "version"); err != nil {
					return err
				}
			}
			report, err := r.c.Upgrade(cmd.Context(), domain.UpgradeInput{
				Check:   check,
				Version: version,
				Force:   force,
			})
			if err != nil {
				return err
			}
			if format == "md" {
				return r.writeText(renderUpgrade(report))
			}
			return r.writeJSON(upgradeToDTO(report))
		}),
	}
	cmd.Flags().BoolVar(&check, "check", false, "check for a newer release without installing")
	cmd.Flags().StringVar(&version, "version", "", "install a specific release tag (for example v0.2.0)")
	cmd.Flags().BoolVar(&force, "force", false, "reinstall even when the current version matches the target")
	cmd.Flags().String("format", "json", "output format (json or md)")
	return cmd
}

// @implements(CLI-IN-020#405ebf58)
func (r *runner) versionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the current tropis version",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			format, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			info := r.q.Version(cmd.Context())
			if format == "md" {
				return r.writeText(info.Version)
			}
			return r.writeJSON(versionToDTO(info))
		}),
	}
	cmd.Flags().String("format", "json", "output format (json or md)")
	return cmd
}
