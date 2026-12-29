package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// @implements(CLI-INIT-001#f1557a7f, CLI-IN-001#c2d48018)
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

// @implements(CLI-SKILL-001#562f3515, CLI-IN-011#4b15274f)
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

// @implements(CLI-PAGES-001#70b87df2, CLI-IN-018#f6a481ea)
func (r *runner) pagesCmd() *cobra.Command {
	var out string
	cmd := &cobra.Command{
		Use:   "pages",
		Short: "Generate a static documentation site for static hosts",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireString(out, "out"); err != nil {
				return err
			}
			report, err := r.c.Pages(cmd.Context(), domain.PagesInput{Out: out})
			if err != nil {
				return err
			}
			return r.writeJSON(pagesToDTO(report))
		}),
	}
	cmd.Flags().StringVar(&out, "out", "public", "output directory for the static site")
	return cmd
}

// @implements(CLI-IN-012#1888ae60)
func (r *runner) serveCmd() *cobra.Command {
	var addr, token string
	var noToken bool
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the review web interface and API",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			return r.c.Serve(cmd.Context(), domain.ServeInput{
				Addr:    addr,
				Token:   token,
				NoToken: noToken,
				OnReady: func(url, token string) {
					switch {
					case noToken:
						_, _ = fmt.Fprintf(r.out, "listening on %s\nreview token: disabled (--no-token)\n", url)
					case token != "":
						_, _ = fmt.Fprintf(r.out, "listening on %s\nreview token: %s\n", url, token)
					default:
						_, _ = fmt.Fprintf(r.out, "listening on %s\n", url)
					}
				},
			})
		}),
	}
	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8080", "listen address")
	cmd.Flags().StringVar(&token, "token", "", "review terminal token")
	cmd.Flags().BoolVar(&noToken, "no-token", false, "explicitly disable review token authentication on loopback (default)")
	return cmd
}
