// Package commands implements the Cobra command tree of the tropis CLI.
package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/usecases/cliuc"
)

type usageErr struct{ msg string }

func (e *usageErr) Error() string { return e.msg }

func usagef(format string, args ...any) error {
	return &usageErr{msg: fmt.Sprintf(format, args...)}
}

type exitErr struct{ code int }

func (e *exitErr) Error() string { return fmt.Sprintf("exit %d", e.code) }

type opErr struct{ err error }

func (e *opErr) Error() string { return e.err.Error() }
func (e *opErr) Unwrap() error { return e.err }

func run(fn func(cmd *cobra.Command, args []string) error) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		err := fn(cmd, args)
		if err == nil {
			return nil
		}
		var u *usageErr
		var x *exitErr
		if errors.As(err, &u) || errors.As(err, &x) {
			return err
		}
		return &opErr{err: err}
	}
}

type runner struct {
	q   cliuc.Queries
	c   cliuc.Commands
	out io.Writer
	err io.Writer
}

func (r *runner) writeJSON(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(r.out, "%s\n", data)
	return err
}

func (r *runner) writeText(s string) error {
	if s == "" {
		return nil
	}
	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	_, err := io.WriteString(r.out, s)
	return err
}

func parseFormat(format string, allowed ...string) error {
	if slices.Contains(allowed, format) {
		return nil
	}
	return usagef("unsupported format %q: accepted formats are %s", format, strings.Join(allowed, ", "))
}

// Root builds the tropis command tree.
func Root(q cliuc.Queries, c cliuc.Commands, out, errw io.Writer) *cobra.Command {
	r := &runner{q: q, c: c, out: out, err: errw}
	root := &cobra.Command{
		Use:           "tropis",
		Short:         "Manage the YAML specification referential",
		Version:       q.Version(context.Background()).Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetVersionTemplate("{{.Version}}\n")
	root.SetOut(out)
	root.SetErr(errw)
	root.AddCommand(r.describeCmd())
	root.AddCommand(r.listCmd())
	root.AddCommand(r.glossaryCmd())
	root.AddCommand(r.checkCmd())
	root.AddCommand(r.readyCmd())
	root.AddCommand(r.verifyCmd())
	root.AddCommand(r.reportCmd())
	root.AddCommand(r.hashCmd())
	root.AddCommand(r.validateCmd())
	root.AddCommand(r.rejectCmd())
	root.AddCommand(r.ackCmd())
	root.AddCommand(r.syncCmd())
	root.AddCommand(r.newCmd())
	root.AddCommand(r.inboxCmd())
	root.AddCommand(r.commentCmd())
	root.AddCommand(r.skillCmd())
	root.AddCommand(r.initCmd())
	root.AddCommand(r.serveCmd())
	root.AddCommand(r.pagesCmd())
	root.AddCommand(r.lspCmd())
	root.AddCommand(r.upgradeCmd())
	root.AddCommand(r.versionCmd())
	return root
}

// Execute runs the CLI with args and returns the process exit code: 0 on
// success, 1 on a failed check, gate or operation, and 2 on bad usage.
// @implements(CLI-ACCESS-001#942ae33d, CLI-OUT-001#94bcf28d)
func Execute(ctx context.Context, q cliuc.Queries, c cliuc.Commands, out, errw io.Writer, args []string) int {
	root := Root(q, c, out, errw)
	return executeRoot(ctx, root, errw, args)
}

// ExecuteWithInput runs the CLI with an explicit standard input reader.
func ExecuteWithInput(ctx context.Context, q cliuc.Queries, c cliuc.Commands, in io.Reader, out, errw io.Writer, args []string) int {
	root := Root(q, c, out, errw)
	if in != nil {
		root.SetIn(in)
	}
	return executeRoot(ctx, root, errw, args)
}

func executeRoot(ctx context.Context, root *cobra.Command, errw io.Writer, args []string) int {
	root.SetArgs(args)
	err := root.ExecuteContext(ctx)
	if err == nil {
		return 0
	}
	if exit, ok := errors.AsType[*exitErr](err); ok {
		return exit.code
	}
	if usage, ok := errors.AsType[*usageErr](err); ok {
		_, _ = fmt.Fprintf(errw, "tropis: %s; run 'tropis --help' for usage\n", usage.msg)
		return 2
	}
	if op, ok := errors.AsType[*opErr](err); ok {
		_, _ = fmt.Fprintf(errw, "tropis: %v\n", op.err)
		return 1
	}
	_, _ = fmt.Fprintf(errw, "tropis: %v; run 'tropis --help' for usage\n", err)
	return 2
}

// requireString returns a usage error when the flag value is empty.
func requireString(value, flag string) error {
	if strings.TrimSpace(value) == "" {
		return usagef("flag --%s is required", flag)
	}
	return nil
}

func (r *runner) formatValue(cmd *cobra.Command, def string, allowed ...string) (string, error) {
	v, err := cmd.Flags().GetString("format")
	if err != nil {
		return "", err
	}
	if v == "" {
		v = def
	}
	if err := parseFormat(v, allowed...); err != nil {
		return "", err
	}
	return v, nil
}

func outputDescriptions(r *runner, format string, ds []*domain.Description, withHashes bool) error {
	if format == "json" {
		if len(ds) == 1 {
			return r.writeJSON(descriptionToDTO(ds[0]))
		}
		out := make([]descriptionDTO, 0, len(ds))
		for _, d := range ds {
			out = append(out, descriptionToDTO(d))
		}
		return r.writeJSON(out)
	}
	if len(ds) == 1 {
		return r.writeText(renderDescriptionWithHashes(ds[0], withHashes))
	}
	var b strings.Builder
	for i, d := range ds {
		if i > 0 {
			b.WriteString("\n---\n\n")
		}
		b.WriteString(strings.TrimRight(renderDescriptionWithHashes(d, withHashes), "\n"))
		b.WriteString("\n")
	}
	return r.writeText(b.String())
}

func outputHashes(r *runner, format string, hs []*domain.HashView) error {
	if format == "json" {
		if len(hs) == 1 {
			return r.writeJSON(hashToDTO(hs[0]))
		}
		out := make([]hashDTO, 0, len(hs))
		for _, h := range hs {
			out = append(out, hashToDTO(h))
		}
		return r.writeJSON(out)
	}
	if len(hs) == 1 {
		return r.writeText(renderHash(hs[0]))
	}
	var b strings.Builder
	for i, h := range hs {
		if i > 0 {
			b.WriteString("\n---\n\n")
		}
		b.WriteString(strings.TrimRight(renderHash(h), "\n"))
		b.WriteString("\n")
	}
	return r.writeText(b.String())
}

// ensure domain is referenced for documentation.
var _ = domain.ErrUsage
