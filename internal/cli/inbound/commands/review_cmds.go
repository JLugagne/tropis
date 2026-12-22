package commands

import (
	"strconv"

	"github.com/spf13/cobra"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

// @implements(CLI-SYNC-001#dde633fa, CLI-IN-014#72d64faf)
func (r *runner) syncCmd() *cobra.Command {
	var check bool
	var format string
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Reopen stale documents or report them without writing",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			f, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			var report *domain.SyncReport
			if check {
				report, err = r.q.SyncCheck(cmd.Context())
			} else {
				report, err = r.c.Sync(cmd.Context())
			}
			if err != nil {
				return err
			}
			if f == "md" {
				if err := r.writeText(renderSync(report)); err != nil {
					return err
				}
			} else if err := r.writeJSON(syncToDTO(report)); err != nil {
				return err
			}
			if check && len(report.Stale) > 0 {
				return &exitErr{code: 1}
			}
			return nil
		}),
	}
	cmd.Flags().BoolVar(&check, "check", false, "report stale documents without a file change")
	cmd.Flags().StringVar(&format, "format", "json", "output format: json or md")
	return cmd
}

// @implements(CLI-INBOX-001#0b6b1859, CLI-IN-010#f21d7703)
func (r *runner) inboxCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "inbox",
		Short: "List and manage inbox items",
	}
	root.AddCommand(r.inboxListCmd())
	root.AddCommand(r.inboxShowCmd())
	root.AddCommand(r.inboxOpenCmd())
	root.AddCommand(r.inboxReplyCmd())
	root.AddCommand(r.inboxResolveCmd())
	root.AddCommand(r.inboxWontfixCmd())
	return root
}

func (r *runner) inboxListCmd() *cobra.Command {
	var status, assigned, blocking, format string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List inbox items",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			f, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			filter := domain.InboxFilter{Status: status, Assigned: assigned}
			if cmd.Flags().Changed("blocking") {
				v, err := strconv.ParseBool(blocking)
				if err != nil {
					return usagef("flag --blocking accepts true or false")
				}
				filter.Blocking = &v
			}
			items, err := r.q.InboxList(cmd.Context(), filter)
			if err != nil {
				return err
			}
			if f == "md" {
				return r.writeText(renderInboxMarkdownList(items))
			}
			return r.writeJSON(inboxesToDTO(items))
		}),
	}
	cmd.Flags().StringVar(&status, "status", "", "filter by status: open, answered, resolved or wontfix")
	cmd.Flags().StringVar(&assigned, "assigned", "", "filter by assigned owner: human or agent")
	cmd.Flags().StringVar(&blocking, "blocking", "", "filter by blocking flag: true or false")
	cmd.Flags().StringVar(&format, "format", "json", "output format: json or md")
	return cmd
}

func (r *runner) inboxShowCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "show <id>",
		Short: "Show one inbox item",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireOne(args, "inbox show needs one inbox identifier"); err != nil {
				return err
			}
			f, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			item, err := r.q.InboxShow(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if f == "md" {
				return r.writeText(renderInboxMarkdown(item))
			}
			return r.writeJSON(inboxToDTO(item))
		}),
	}
	cmd.Flags().StringVar(&format, "format", "json", "output format: json or md")
	return cmd
}

func (r *runner) inboxOpenCmd() *cobra.Command {
	var kind, by, assigned, title, text, severity string
	var targets, evidence []string
	var blocking bool
	cmd := &cobra.Command{
		Use:   "open",
		Short: "Open a new inbox item",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireString(kind, "kind"); err != nil {
				return err
			}
			if err := requireString(title, "title"); err != nil {
				return err
			}
			if len(targets) == 0 {
				return usagef("flag --target is required")
			}
			item, err := r.c.InboxOpen(cmd.Context(), domain.InboxOpenInput{
				Kind: kind, Targets: targets, Blocking: blocking,
				OpenedBy: by, AssignedTo: assigned, Title: title, Text: text,
				Severity: severity, Evidence: evidence,
			})
			if err != nil {
				return err
			}
			return r.writeJSON(inboxToDTO(item))
		}),
	}
	cmd.Flags().StringVar(&kind, "kind", "", "inbox kind: question, missing_rule, contradiction, change_request or suspect_link")
	cmd.Flags().StringArrayVar(&targets, "target", nil, "target document identifier or file:PATH")
	cmd.Flags().BoolVar(&blocking, "blocking", false, "mark the item as blocking")
	cmd.Flags().StringVar(&by, "by", "human", "author: human or agent")
	cmd.Flags().StringVar(&assigned, "assigned", "human", "assigned owner: human or agent")
	cmd.Flags().StringVar(&title, "title", "", "inbox item title")
	cmd.Flags().StringVar(&text, "text", "", "first thread entry")
	cmd.Flags().StringVar(&severity, "severity", "", "severity: critical, high, medium or low")
	cmd.Flags().StringArrayVar(&evidence, "evidence", nil, "evidence entry")
	return cmd
}

func (r *runner) inboxReplyCmd() *cobra.Command {
	var by, text, decision string
	cmd := &cobra.Command{
		Use:   "reply <id>",
		Short: "Add a thread entry to an inbox item",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireOne(args, "inbox reply needs one inbox identifier"); err != nil {
				return err
			}
			if err := requireString(text, "text"); err != nil {
				return err
			}
			in := domain.InboxReplyInput{By: by, Text: text}
			if cmd.Flags().Changed("decision") {
				d := decision
				in.Decision = &d
			}
			item, err := r.c.InboxReply(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			return r.writeJSON(inboxToDTO(item))
		}),
	}
	cmd.Flags().StringVar(&by, "by", "human", "author: human or agent")
	cmd.Flags().StringVar(&text, "text", "", "thread entry text")
	cmd.Flags().StringVar(&decision, "decision", "", "record the answer as the decision")
	return cmd
}

func (r *runner) inboxResolveCmd() *cobra.Command {
	var by, action, ref, text, decision string
	cmd := &cobra.Command{
		Use:   "resolve <id>",
		Short: "Resolve an inbox item with a resolution action",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireOne(args, "inbox resolve needs one inbox identifier"); err != nil {
				return err
			}
			if err := requireString(action, "action"); err != nil {
				return err
			}
			in := domain.InboxResolveInput{By: by, Action: action, Ref: ref, Text: text}
			if cmd.Flags().Changed("decision") {
				d := decision
				in.Decision = &d
			}
			item, err := r.c.InboxResolve(cmd.Context(), args[0], in)
			if err != nil {
				return err
			}
			return r.writeJSON(inboxToDTO(item))
		}),
	}
	cmd.Flags().StringVar(&by, "by", "human", "author: human or agent")
	cmd.Flags().StringVar(&action, "action", "", "resolution action: rule_updated, adr_updated, new_rule or none")
	cmd.Flags().StringVar(&ref, "ref", "", "resolution reference")
	cmd.Flags().StringVar(&text, "text", "", "optional thread entry")
	cmd.Flags().StringVar(&decision, "decision", "", "record the answer as the decision")
	return cmd
}

func (r *runner) inboxWontfixCmd() *cobra.Command {
	var by, text string
	cmd := &cobra.Command{
		Use:   "wontfix <id>",
		Short: "Close an inbox item as wontfix with a reason",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireOne(args, "inbox wontfix needs one inbox identifier"); err != nil {
				return err
			}
			if err := requireString(text, "text"); err != nil {
				return err
			}
			item, err := r.c.InboxWontfix(cmd.Context(), args[0], domain.InboxWontfixInput{By: by, Text: text})
			if err != nil {
				return err
			}
			return r.writeJSON(inboxToDTO(item))
		}),
	}
	cmd.Flags().StringVar(&by, "by", "human", "author: human or agent")
	cmd.Flags().StringVar(&text, "text", "", "reason for the wontfix closure")
	return cmd
}

// @implements(CLI-CMT-001#ee8bec9b, CLI-IN-015#086ecb4b)
func (r *runner) commentCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "comment",
		Short: "List and manage review comments",
	}
	root.AddCommand(r.commentListCmd())
	root.AddCommand(r.commentAddCmd())
	root.AddCommand(r.commentReplyCmd())
	root.AddCommand(r.commentResolveCmd())
	return root
}

func (r *runner) commentListCmd() *cobra.Command {
	var target, status, format string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List review comments",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			f, err := r.formatValue(cmd, "json", "json", "md")
			if err != nil {
				return err
			}
			items, err := r.q.CommentList(cmd.Context(), domain.CommentFilter{Target: target, Status: status})
			if err != nil {
				return err
			}
			if f == "md" {
				return r.writeText(renderCommentMarkdownList(items))
			}
			return r.writeJSON(commentsToDTO(items))
		}),
	}
	cmd.Flags().StringVar(&target, "target", "", "filter by target")
	cmd.Flags().StringVar(&status, "status", "", "filter by status: open or resolved")
	cmd.Flags().StringVar(&format, "format", "json", "output format: json or md")
	return cmd
}

func (r *runner) commentAddCmd() *cobra.Command {
	var target, by, text string
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a review comment",
		Args:  cobra.NoArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireString(target, "target"); err != nil {
				return err
			}
			if err := requireString(text, "text"); err != nil {
				return err
			}
			c, err := r.c.CommentAdd(cmd.Context(), domain.CommentAddInput{
				Target: target, Author: by, Text: text,
			})
			if err != nil {
				return err
			}
			return r.writeJSON(commentToDTO(c))
		}),
	}
	cmd.Flags().StringVar(&target, "target", "", "document identifier or file:PATH")
	cmd.Flags().StringVar(&by, "by", "human", "author: human or agent")
	cmd.Flags().StringVar(&text, "text", "", "comment text")
	return cmd
}

func (r *runner) commentReplyCmd() *cobra.Command {
	var by, text string
	cmd := &cobra.Command{
		Use:   "reply <id>",
		Short: "Reply to a review comment",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireOne(args, "comment reply needs one comment identifier"); err != nil {
				return err
			}
			if err := requireString(text, "text"); err != nil {
				return err
			}
			c, err := r.c.CommentReply(cmd.Context(), args[0], domain.CommentReplyInput{By: by, Text: text})
			if err != nil {
				return err
			}
			return r.writeJSON(commentToDTO(c))
		}),
	}
	cmd.Flags().StringVar(&by, "by", "human", "author: human or agent")
	cmd.Flags().StringVar(&text, "text", "", "reply text")
	return cmd
}

func (r *runner) commentResolveCmd() *cobra.Command {
	var by, text string
	cmd := &cobra.Command{
		Use:   "resolve <id>",
		Short: "Resolve a review comment",
		Args:  cobra.ArbitraryArgs,
		RunE: run(func(cmd *cobra.Command, args []string) error {
			if err := requireOne(args, "comment resolve needs one comment identifier"); err != nil {
				return err
			}
			c, err := r.c.CommentResolve(cmd.Context(), args[0], domain.CommentResolveInput{By: by, Text: text})
			if err != nil {
				return err
			}
			return r.writeJSON(commentToDTO(c))
		}),
	}
	cmd.Flags().StringVar(&by, "by", "human", "author: human or agent")
	cmd.Flags().StringVar(&text, "text", "", "final reply text")
	return cmd
}
