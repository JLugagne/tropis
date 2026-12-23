package commands

import (
	"github.com/spf13/cobra"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// @implements(CLI-IN-017#b03b50b4)
func (r *runner) lspCmd() *cobra.Command {
	var cpuProf, memProf string
	cmd := &cobra.Command{
		Use:   "lsp",
		Short: "Run the language server over standard input and output",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			profiles, err := startProfiles(cpuProf, memProf)
			if err != nil {
				return err
			}
			code, lspErr := r.c.Lsp(cmd.Context(), domain.LspInput{
				In:  cmd.InOrStdin(),
				Out: r.out,
				Err: r.err,
			})
			finishErr := profiles.finish()
			if lspErr != nil {
				return lspErr
			}
			if finishErr != nil {
				return finishErr
			}
			if code != 0 {
				return &exitErr{code: code}
			}
			return nil
		}),
	}
	cmd.Flags().StringVar(&cpuProf, "cpuprof", "", "write a CPU profile to this file when the server exits")
	cmd.Flags().StringVar(&memProf, "memprof", "", "write a heap profile to this file when the server exits")
	return cmd
}
