package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

func (r *runner) initCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init [dir]",
		Short: "Scaffold a new specification repository",
		Args:  cobra.MaximumNArgs(1),
		RunE: run(func(cmd *cobra.Command, args []string) error {
			dir := "."
			if len(args) == 1 {
				dir = args[0]
			}
			report, err := r.c.Init(cmd.Context(), domain.InitInput{Dir: dir})
			if err != nil {
				if report != nil {
					_ = r.writeJSON(initToDTO(report))
				}
				return err
			}
			return r.writeJSON(initToDTO(report))
		}),
	}
}

func (r *runner) skillCmd() *cobra.Command {
	var install bool
	var path string
	var force bool
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Print or install the embedded agent skill",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if !install {
				return r.writeText(r.q.SkillText(cmd.Context()))
			}
			report, err := r.c.InstallSkill(cmd.Context(), domain.InstallSkillInput{
				Path: path, Force: force,
			})
			if err != nil {
				return err
			}
			return r.writeJSON(skillToDTO(report))
		}),
	}
	cmd.Flags().BoolVar(&install, "install", false, "write the skill into the agent skill directory")
	cmd.Flags().StringVar(&path, "path", "", "custom skill directory")
	cmd.Flags().BoolVar(&force, "force", false, "overwrite an existing skill file")
	return cmd
}

func (r *runner) serveCmd() *cobra.Command {
	var addr, token string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the review web interface and API",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			return r.c.Serve(cmd.Context(), domain.ServeInput{
				Addr:  addr,
				Token: token,
				OnReady: func(url, token string) {
					if token != "" {
						_, _ = fmt.Fprintf(r.out, "listening on %s\nreview token: %s\n", url, token)
					} else {
						_, _ = fmt.Fprintf(r.out, "listening on %s\n", url)
					}
				},
			})
		}),
	}
	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8080", "listen address")
	cmd.Flags().StringVar(&token, "token", "", "review terminal token")
	return cmd
}
