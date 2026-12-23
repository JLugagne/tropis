package commands

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// @implements(CLI-IN-017#b03b50b4)
func (r *runner) lspCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "lsp",
		Short: "Run the language server over standard input and output",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			code, err := r.c.Lsp(cmd.Context(), domain.LspInput{
				In:  os.Stdin,
				Out: r.out,
				Err: r.err,
			})
			if err != nil {
				return err
			}
			if code != 0 {
				return &exitErr{code: code}
			}
			return nil
		}),
	}
}
