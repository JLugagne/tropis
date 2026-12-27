# Agent guide

This repository stores its specifications as YAML files in `docs/specs/`. The
YAML files are the source of truth. Never edit generated Markdown, diagrams or
web views by hand.

## Normative text: ASD-STE100

Write each rule, decision record, inbox item, comment and glossary definition
with the concepts of ASD-STE100 Simplified Technical English. Rule
`MDL-TEXT-001` gives the complete style rules. The installed skill includes the
same rules.

- Use short sentences. A procedural sentence has a maximum of 20 words. A
  descriptive sentence has a maximum of 25 words.
- Give one topic to each sentence.
- Use active voice. Use an imperative verb for each instruction, and put one
  action in each instruction.
- Descriptive text can use passive voice only when the actor is not known or is
  not important.
- Use simple present or simple past tense. Do not use contracted forms.
- Use one term for each concept. Use the glossary term of the domain.
- Use "must" or the simple present for a requirement. Do not use "shall" or
  "should".
- Do not use verb forms with "-ing" in normative text. Do not use Latin
  abbreviations such as "e.g.".
- Use a vertical list for a complex procedure or a set of conditions.

## Before a change to code

1. Read the inbox with `tropis inbox list --assigned agent --status answered` and
   apply the human answers. Also read the open blocking items.
2. Read each related rule with `tropis describe <id>`. Markdown is the default
   format. Use `--format json` for structured output.
3. Implement only rules with status `validated`, a `validated_hash` equal to
   the current semantic hash and a `glossary_hash` equal to the current
   glossary hash. Do not implement a rule with an open or answered blocking
   inbox item.
4. If no rule covers the behavior, do not guess. Open a question:

   ```
   tropis inbox open --kind question --title "<question>" --target <rule-id> --blocking
   ```

5. Get verification hashes from the CLI only:

   ```
   tropis hash <rule-id>
   ```

   Never compute a hash yourself.
6. Add comment-line tags to the code and tests with the hashes from `tropis hash`.
   The tag kinds are in `.tropis.yaml`: `@implements`, `@test`, `@integration`,
   `@e2e` and `@contract`.
7. Run `tropis check`, `tropis sync --check` and `tropis verify`.

## Never edit by hand

`id`, `rev`, `validated_hash`, `glossary_hash`, tag hashes and thread timestamps
are mechanical fields. Only the CLI or the web API writes them.

- Validation and rejection are human acts. Agents never run `tropis validate`,
  `tropis reject` or `tropis serve` and never mark a document validated or
  accepted.
- Agent permission settings and the agent skill deny `validate`, `reject`,
  `serve`, `inbox resolve` and `inbox wontfix`. On loopback, `tropis serve` runs
  without a token by default (Host, Origin and JSON checks remain active); pass
  `--token <secret>` to enable Bearer authentication on loopback, and `--token`
  is mandatory outside loopback. CI can require human code owner approval for
  changes to validation fields. The agent uses a separate account from the
  human.
- A rejected or changed document returns to `draft`. Do not change its status
  back by hand.
- Rewrite stale tags only with `tropis ack <id|unit> --file <path>` after you
  read the code again.
- Run `tropis sync` after an external edit. `tropis sync --check` reports stale
  records without a file change.

## Review workflow

- A human resolves substantive questions, contradictions and change requests.
  An agent resolves only mechanical items and appends a thread entry.
- Add a comment on each document or file with `tropis comment add` or with the
  web UI at `tropis serve`. A comment target is a document identifier or
  `file:<repository-relative-path>`.
- Record architecture and technical decisions as `ADR-*` and `TDR-*` files in
  `docs/specs/decisions/` with status `proposed` until a human accepts them.

## Skill installation

Run `tropis skill` to print the complete agent skill. Run `tropis skill --install`
to write it to `.claude/skills/tropis/SKILL.md` and `.agents/skills/tropis/SKILL.md`.
The skill includes this workflow, the ASD-STE100 style rules and the CLI commands.

## Commands

```
tropis init [dir]
tropis describe <id> [--format md|json]
tropis check [--format md|json]
tropis ready [<id>] [--format md|json]
tropis verify [--format md|json]
tropis report [<id>] [--format md|json]
tropis hash <id>
tropis validate <id>
tropis reject <id> --reason "<why>"
tropis ack <id|unit> --file <path>
tropis sync [--check] [--format md|json]
tropis new rule|ingress|decision ...
tropis inbox list|show|open|reply|resolve|wontfix ...
tropis comment list|add|reply|resolve ...
tropis skill [--install] [--path dir] [--force]
tropis serve [--addr 127.0.0.1:8080] [--token <secret> | --no-token]
tropis pages [--out dir]
tropis upgrade [--check] [--version <tag>] [--force] [--format md|json]
tropis version [--format md|json]
```

Output is compact JSON by default. The `describe` command outputs Markdown by
default, and the `skill` command prints text. Use `--format md` for a readable
report. Exit codes: `0` success, `1` failed check, gate or operation, `2` bad
usage.
