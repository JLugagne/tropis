package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

func requireOne(args []string, usage string) error {
	if len(args) != 1 {
		return usagef("%s", usage)
	}
	return nil
}

// @implements(CLI-DESC-001#afe6513f, CLI-IN-002#932c4d6e)
func (r *runner) describeCmd() *cobra.Command {
	var format string
	var withHashes bool
	cmd := &cobra.Command{
		Use:   "describe <id> [<id> ...]",
		Short: "Show one or more documents and their context",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return usagef("describe needs at least one document identifier")
			}
			f, err := r.formatValue(cmd, "md", "md", "json")
			if err != nil {
				return err
			}
			ds := make([]*domain.Description, 0, len(args))
			for _, id := range args {
				d, err := r.q.Describe(cmd.Context(), id)
				if err != nil {
					return err
				}
				ds = append(ds, d)
			}
			return outputDescriptions(r, f, ds, withHashes)
		}),
	}
	cmd.Flags().StringVar(&format, "format", "md", "output format: md or json")
	cmd.Flags().BoolVar(&withHashes, "with-hashes", false, "include semantic, glossary and unit hashes in Markdown output")
	return cmd
}

// @implements(CLI-DESC-001#afe6513f)
func (r *runner) listCmd() *cobra.Command {
	var kind, format string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List documents in the referential",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			switch kind {
			case "", "rule", "decision", "ingress", "domain":
			default:
				return usagef("unsupported kind %q: accepted kinds are rule, decision, ingress, domain", kind)
			}
			f, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			items, err := r.q.List(cmd.Context(), kind)
			if err != nil {
				return err
			}
			if f == "md" {
				return r.writeText(renderList(items))
			}
			return r.writeJSON(listItemsToDTO(items))
		}),
	}
	cmd.Flags().StringVar(&kind, "kind", "", "filter by kind: rule, decision, ingress or domain")
	cmd.Flags().StringVar(&format, "format", "json", "output format: json or md")
	return cmd
}

// @implements(CLI-DESC-001#afe6513f)
func (r *runner) glossaryCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "glossary [<domain>]",
		Short: "Show one or all domain glossaries",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return usagef("glossary accepts at most one domain name")
			}
			f, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			domainName := ""
			if len(args) == 1 {
				domainName = args[0]
			}
			views, err := r.q.Glossaries(cmd.Context(), domainName)
			if err != nil {
				return err
			}
			if f == "md" {
				return r.writeText(renderGlossaries(views))
			}
			if domainName != "" && len(views) == 1 {
				return r.writeJSON(glossaryToDTO(views[0]))
			}
			return r.writeJSON(glossariesToDTO(views))
		}),
	}
	cmd.Flags().StringVar(&format, "format", "json", "output format: json or md")
	return cmd
}

// @implements(CLI-CHK-001#a7b95778, CLI-IN-003#16493e99)
func (r *runner) checkCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Validate each tropis document and reference",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			f, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			report, err := r.q.Check(cmd.Context())
			if err != nil {
				return err
			}
			if f == "md" {
				if err := r.writeText(renderCheck(report)); err != nil {
					return err
				}
			} else if err := r.writeJSON(checkToDTO(report)); err != nil {
				return err
			}
			if !report.OK {
				return &exitErr{code: 1}
			}
			return nil
		}),
	}
	cmd.Flags().StringVar(&format, "format", "json", "output format: json or md")
	return cmd
}

// @implements(CLI-RDY-001#7d805af8, CLI-IN-004#3225c50c)
func (r *runner) readyCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "ready [<id>]",
		Short: "Report whether the referential is clear for implementation",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return usagef("ready accepts at most one rule identifier")
			}
			f, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			id := ""
			if len(args) == 1 {
				id = args[0]
			}
			report, err := r.q.Ready(cmd.Context(), id)
			if err != nil {
				return err
			}
			if f == "md" {
				if err := r.writeText(renderReady(report)); err != nil {
					return err
				}
			} else if err := r.writeJSON(readyToDTO(report)); err != nil {
				return err
			}
			if !report.Ready {
				return &exitErr{code: 1}
			}
			return nil
		}),
	}
	cmd.Flags().StringVar(&format, "format", "json", "output format: json or md")
	return cmd
}

// @implements(CLI-IN-005#9ad85aa2, TRC-SARIF-001#9f05523e)
func (r *runner) verifyCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "verify",
		Short: "Check code and test tags against the referential",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			f, err := r.formatValue(cmd, "json", "json", "md", "sarif")
			if err != nil {
				return err
			}
			report, err := r.q.Verify(cmd.Context())
			if err != nil {
				return err
			}
			for _, w := range report.Warnings {
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s: %s\n", w.File, w.Message)
			}
			switch f {
			case "md":
				if err := r.writeText(renderVerify(report)); err != nil {
					return err
				}
			case "sarif":
				if err := r.writeJSON(sarifLogFromReport(report)); err != nil {
					return err
				}
			default:
				if err := r.writeJSON(verifyToDTO(report)); err != nil {
					return err
				}
			}
			if !report.OK {
				return &exitErr{code: 1}
			}
			return nil
		}),
	}
	cmd.Flags().StringVar(&format, "format", "json", "output format: json, md or sarif")
	return cmd
}

// @implements(CLI-HASH-001#5fc55a85, CLI-IN-006#ecd5c572)
func (r *runner) hashCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "hash <id> [<id> ...]",
		Short: "Print current semantic hashes of one or more documents",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return usagef("hash needs at least one document identifier")
			}
			f, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			hs := make([]*domain.HashView, 0, len(args))
			for _, id := range args {
				h, err := r.q.Hash(cmd.Context(), id)
				if err != nil {
					return err
				}
				hs = append(hs, h)
			}
			return outputHashes(r, f, hs)
		}),
	}
	cmd.Flags().StringVar(&format, "format", "json", "output format: json or md")
	return cmd
}

// @implements(CLI-VAL-001#a1ed67f1, CLI-IN-007#0e0080eb)
func (r *runner) validateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <id>",
		Short: "Record a human validation for a rule or decision record",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireOne(args, "validate needs one document identifier"); err != nil {
				return err
			}
			res, err := r.c.Validate(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return r.writeJSON(validateToDTO(res))
		}),
	}
}

// @implements(CLI-VAL-001#a1ed67f1, CLI-IN-008#51365f44)
func (r *runner) rejectCmd() *cobra.Command {
	var reason string
	cmd := &cobra.Command{
		Use:   "reject <id>",
		Short: "Record a human rejection for a rule or decision record",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireOne(args, "reject needs one document identifier"); err != nil {
				return err
			}
			if err := requireString(reason, "reason"); err != nil {
				return err
			}
			res, err := r.c.Reject(cmd.Context(), args[0], reason)
			if err != nil {
				return err
			}
			return r.writeJSON(validateToDTO(res))
		}),
	}
	cmd.Flags().StringVar(&reason, "reason", "", "reason for the rejection")
	return cmd
}

// @implements(CLI-ACK-001#b6df496f, CLI-IN-013#8c407a83)
func (r *runner) ackCmd() *cobra.Command {
	var file string
	cmd := &cobra.Command{
		Use:   "ack <id|unit>",
		Short: "Rewrite stale tag hashes in a file after review",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireOne(args, "ack needs one document or unit identifier"); err != nil {
				return err
			}
			if err := requireString(file, "file"); err != nil {
				return err
			}
			res, err := r.c.Ack(cmd.Context(), args[0], file)
			if err != nil {
				return err
			}
			return r.writeJSON(ackToDTO(res))
		}),
	}
	cmd.Flags().StringVar(&file, "file", "", "file path inside the repository")
	return cmd
}

// @implements(CLI-NEW-001#1d91eabe, CLI-IN-009#78057761)
func (r *runner) newCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "new",
		Short: "Create a schema-valid skeleton",
	}
	root.AddCommand(r.newRuleCmd())
	root.AddCommand(r.newIngressCmd())
	root.AddCommand(r.newDecisionCmd())
	return root
}

func (r *runner) newRuleCmd() *cobra.Command {
	var domainName, area, title, status string
	cmd := &cobra.Command{
		Use:   "rule",
		Short: "Create a new rule skeleton",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireString(domainName, "domain"); err != nil {
				return err
			}
			if err := requireString(title, "title"); err != nil {
				return err
			}
			if area == "" {
				area = "GEN"
			}
			created, err := r.c.NewRule(cmd.Context(), domain.NewRuleInput{
				Domain: domainName, Area: area, Title: title, Status: status,
			})
			if err != nil {
				return err
			}
			return r.writeJSON(createdDTO{ID: created.ID, Path: created.Path})
		}),
	}
	cmd.Flags().StringVar(&domainName, "domain", "", "domain name")
	cmd.Flags().StringVar(&area, "area", "GEN", "rule area code")
	cmd.Flags().StringVar(&title, "title", "", "rule title")
	cmd.Flags().StringVar(&status, "status", "draft", "initial status: draft or extracted")
	return cmd
}

func (r *runner) newIngressCmd() *cobra.Command {
	var domainName, kind, operation, actor, title string
	cmd := &cobra.Command{
		Use:   "ingress",
		Short: "Create a new ingress point skeleton",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireString(domainName, "domain"); err != nil {
				return err
			}
			if err := requireString(kind, "kind"); err != nil {
				return err
			}
			if err := requireString(operation, "operation"); err != nil {
				return err
			}
			if err := requireString(actor, "actor"); err != nil {
				return err
			}
			if title == "" {
				title = operation
			}
			created, err := r.c.NewIngress(cmd.Context(), domain.NewIngressInput{
				Domain: domainName, Kind: kind, Operation: operation, Actor: actor, Title: title,
			})
			if err != nil {
				return err
			}
			return r.writeJSON(createdDTO{ID: created.ID, Path: created.Path})
		}),
	}
	cmd.Flags().StringVar(&domainName, "domain", "", "domain name")
	cmd.Flags().StringVar(&kind, "kind", "", "ingress kind: http, event, cli or webhook")
	cmd.Flags().StringVar(&operation, "operation", "", "operation name")
	cmd.Flags().StringVar(&actor, "actor", "", "actor name")
	cmd.Flags().StringVar(&title, "title", "", "ingress title")
	return cmd
}

func (r *runner) newDecisionCmd() *cobra.Command {
	var kind, title string
	cmd := &cobra.Command{
		Use:   "decision",
		Short: "Create a new decision record skeleton",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireString(kind, "kind"); err != nil {
				return err
			}
			if err := requireString(title, "title"); err != nil {
				return err
			}
			created, err := r.c.NewDecision(cmd.Context(), domain.NewDecisionInput{Kind: kind, Title: title})
			if err != nil {
				return err
			}
			return r.writeJSON(createdDTO{ID: created.ID, Path: created.Path})
		}),
	}
	cmd.Flags().StringVar(&kind, "kind", "", "decision kind: adr or tdr")
	cmd.Flags().StringVar(&title, "title", "", "decision title")
	return cmd
}
