<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/tropis-logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/tropis-logo-light.svg">
    <img alt="tropis (τρόπις) — a business rule referential for humans and agents" src="docs/assets/tropis-logo-light.svg" width="320">
  </picture>
</p>

# tropis - a business rule referential for humans and agents

`tropis` is a versioned specification referential in the repository. The
repository stores it by domain. Humans and agents read it with a CLI and a web
interface, and CI verifies it. It is the source of truth for two things: what a
system must do, and what the code and tests do.

> **Status: initial specification.** The repository stores the project
> specifications in `docs/specs/`. Each rule is `draft` and each decision record
> is `proposed` until a human validates it. Open questions for the initial
> review are in `docs/specs/inbox/`.

## Why

An agent writes code from many rules in a terminal. Three problems occur. The
agent invents implicit rules. Two sessions invent different rules. The
documentation disagrees with the code. This project uses four controls:

1. **One YAML document per rule.** Each rule has a stable identifier such as
   `SHR-ACL-012`, a status and fields with strict validation.
2. **One glossary per domain.** Each word has one definition. A Member is not a
   Visitor.
3. **Verified traceability.** The tool connects rules, code and tests. It finds
   stale references for each unit.
4. **Explicit human validation.** Agents implement only `validated` rules.
   Agents add questions to the inbox and do not guess.

## Principles

- **YAML files are the source of truth.** Teams generate Markdown pages, index
  diagrams and web views from YAML. No human edits a generated view.
- **One bounded context per domain.** A rule belongs to one domain only.
  Exchanges between domains use explicit interaction diagrams.
- **Mechanical fields are never typed by hand.** The CLI writes identifiers,
  hashes, revisions and timestamps.
- **Strict format with automated checks.** The project uses JSON Schema
  validation, reference checks, hooks and CI.
- **No forced implementation pattern.** The specification gives behavior,
  invariants and entry points. It does not give repositories or aggregates.
- **Language-independent traceability.** The scanner reads tags from comment
  lines with regular expressions. It needs no parser or AST.
- **Simplified Technical English.** Normative text follows the concepts of
  ASD-STE100. Rule `MDL-TEXT-001` and `ADR-0006` give the style rules. The
  `tropis skill` command includes them for agents.

## Layout

```
.tropis.yaml                     # repository configuration (root, tags, defaults, exclusions)
docs/specs/
  schema/                      # JSON Schemas: config, domain, glossary, rule, ingress,
                               # inbox, decision, comment
  domains/
    model/
      domain.yaml              # name, prefix, scope, dependencies
      glossary.yaml
      rules/
        MDL-HASH-001.yaml
      ingress/                 # optional, for domains that expose entry points
  decisions/                   # ADR-0001.yaml, TDR-0001.yaml, ...
  inbox/                       # INB-0001.yaml, ...
  comments/                    # CMT-0001.yaml, ...
```

The default tropis root is `docs/specs/`. The `.tropis.yaml` file at the repository
root sets the root. The CLI searches parent directories for `.tropis.yaml`. The
`--repo` flag overrides the result.

```yaml
root: docs/specs
tags: [implements, test, integration, e2e, contract]
defaults:
  verify: [test, integration]
  verify_mode: any          # any | all, applies to the default list
  rule_implementation: true # validated rules need an @implements tag
scan:
  exclude: [.git, node_modules, vendor, dist, build, docs/specs]
```

Identifiers are **stable and never reused**. A removed rule becomes
`deprecated`. The referential keeps its identifier reserved.

## Document formats

### Rule

```yaml
id: SHR-ACL-012
domain: sharing
title: A reader cannot modify a document
status: validated            # draft | validated | deprecated
rev: 3                       # incremented by the CLI on revalidation
validated_hash: a3f9c1d2     # written by human validation
glossary_hash: 6f1a20c4      # written by human validation
statement: >
  A Member with the Reader role on a Document may read it, never modify it.
terms: [Member, Document, Reader]
invariants:
  - id: SHR-ACL-012.I1
    text: Reader implies no write.
scenarios:
  - id: SHR-ACL-012.S1
    verify: [test, e2e]      # requires at least one @test AND one @e2e
    given: A Member Reader on a Document
    when: The Member attempts to modify the Document
    then: Refusal ACCESS_DENIED
errors:
  - id: SHR-ACL-012.E1
    verify: [integration]
    when: The Document does not exist or is not visible
    response: NOT_FOUND
links:
  - { type: depends_on, target: IDN-AUTH-003 }
interaction: |
  sequenceDiagram
    Sharing->>Access: can(member, write, doc)
    Access-->>Sharing: deny
```

Each invariant, scenario and error case has its own identifier (`.I1`, `.S1`,
`.E1`). Tests refer to these units. The `interaction` field is an optional
Mermaid diagram. The diagram shows exchanges between domains and error branches.

### Domain and glossary

```yaml
# domains/sharing/domain.yaml
domain: sharing
prefix: SHR
title: Sharing
description: Document visibility and permissions.
depends_on: [identity]
```

```yaml
# domains/sharing/glossary.yaml
domain: sharing
terms:
  - term: Member
    definition: A registered and authenticated user.
    not: [Visitor]
```

Each term in a rule `terms` list must be in the glossary of that rule domain.

### Ingress point

```yaml
id: SHR-IN-004
kind: http                   # http | event | cli | webhook
operation: PUT /documents/{id}
actor: Member
rules: [SHR-ACL-012, SHR-ACL-015]
authorization: [SHR-ACL-012] # required: at least one access-control rule
errors: [SHR-ACL-012.E1]
```

No ingress point exists without an authorization rule. The `authorization`
list is a subset of the `rules` list. This point carries the access-control
checks.

### Decision records (ADR and TDR)

The referential stores Architecture Decision Records and Technical Design
Records as YAML documents in `docs/specs/decisions/`:

```yaml
id: ADR-0001
kind: adr                    # adr -> ADR-NNNN, tdr -> TDR-NNNN
title: YAML documents are the single source of truth
status: accepted             # draft | proposed | accepted | rejected | superseded
date: "2026-12-21"
rev: 1
validated_hash: 4d2c1b0a
context: ...
decision: ...
consequences: ...
alternatives:
  - { option: Markdown pages, reason: Diffs are larger and the normative structure is hard to parse. }
links:
  - { type: relates_to, target: MDL-FILE-001 }
supersedes: ADR-0000
```

Only a human accepts or rejects a decision record. Acceptance writes
`validated_hash`. A rejection needs a reason, and the tool stores the reason as
an open comment. A change to an accepted record returns it to `proposed`.

### Inbox

The referential stores open questions and review results as YAML documents in
`docs/specs/inbox/`:

```yaml
id: INB-0042
kind: question               # question | missing_rule | contradiction | change_request | suspect_link
target: [SHR-ACL-012, ADR-0002]
status: open                 # open | answered | resolved | wontfix
blocking: true
opened_by: agent
assigned_to: human
severity: high               # optional: critical | high | medium | low
title: Can a Reader download a public Document?
evidence:
  - SHR-ACL-012.I1 has no rule for downloads.
options:
  - { id: A, text: "Allow downloads and log each one.", recommended: true }
  - { id: B, text: "Refuse downloads." }
decision: null               # null until a human answers; then the selected option or answer
thread:                      # optional list of append-only entries
  - { by: agent, at: "2026-12-21T10:02:00Z", text: "SHR-ACL-012 does not cover downloads." }
  - { by: human, at: "2026-12-21T11:15:00Z", text: "Use option A." }
resolution:
  action: rule_updated       # rule_updated | adr_updated | new_rule | none
  ref: SHR-ACL-019
```

Inbox rules:

- A blocking item with status `open` or `answered` blocks implementation of its
  targets. `tropis ready` fails while the item is unresolved.
- Agents handle `answered` items at the start of a session.
- Only a human resolves substantive questions. An agent resolves only
  mechanical items and appends a thread entry.
- Thread entries are append-only. Each transition has a record in the thread.
- The `severity`, `evidence`, `options`, `decision` and `thread` fields are
  optional. An inbox item from a review can start without a thread.
- An option has an `id` and `text`, and can have a `consequence` and a
  `recommended` flag.

### Comments

Each document and each tropis file can receive comments. The referential stores
comments in `docs/specs/comments/`:

```yaml
id: CMT-0042
target: SHR-ACL-012          # document id, or file:docs/specs/decisions/ADR-0001.yaml
author: human                # human | agent
at: "2026-12-21T11:15:00Z"
text: This rule must also cover downloads.
status: open                 # open | resolved
replies:
  - { by: agent, at: "2026-12-21T11:20:00Z", text: Tracked in INB-0042. }
```

## Normative text: ASD-STE100

The project writes each specification document with the concepts of ASD-STE100
Simplified Technical English. Rule `MDL-TEXT-001` gives the style rules, and
`ADR-0006` records the decision. The `tropis skill` command includes these rules,
so an agent applies them when it writes a rule, decision record, inbox item or
comment.

- Use short sentences. A procedural sentence has a maximum of 20 words. A
  descriptive sentence has a maximum of 25 words.
- Give one topic to each sentence.
- Use active voice. Use the imperative form for an instruction, and put one
  action in each instruction.
- Descriptive text can use passive voice only when the actor is not known or is
  not important.
- Use simple present or simple past tense. Do not use contracted forms.
- Use one term for each concept, and use the glossary term of the domain.
- Use "must" or the simple present for a requirement. Do not use "shall" or
  "should".
- Do not use verb forms with "-ing" in normative text. Do not use Latin
  abbreviations such as "e.g.".
- Use a vertical list for a complex procedure or a set of conditions.
- Write review comments and inbox messages with the same style rules.

The referential uses the concepts and style rules of ASD-STE100 and does not
enforce the full ASD-STE100 dictionary (`INB-0008`).

## Semantic hashes

Each rule and decision record has a deterministic semantic hash. The hash does
not depend on git history. Only the CLI computes a hash. No agent or human
calculates it.

The CLI normalizes a rule as follows:

1. Parse the YAML and keep only `statement`, `invariants`, `scenarios`,
   `errors`, `interaction`, sorted `depends_on` targets and `traceable: false`
   when set. Omit absent optional fields and `traceable: true`.
2. Sort the keys and keep the list order.
3. Normalize the text. Use Unicode NFC and `\n` line endings. Replace tabs and
   runs of horizontal spaces with one space, strip spaces at the end of each
   line and trim outer newlines.
4. Serialize to RFC 8259 compact JSON without HTML escape sequences, take
   SHA-256, and keep the first **8 lowercase hexadecimal characters**.

Title, comments, format, status, `rev`, `validated_hash`, `glossary_hash`,
`terms` and non-`depends_on` links are not part of the hash. A decision record
hashes `title`, `context`, `decision`, `consequences`, `alternatives` and
`links`.

Each rule also has a **glossary hash**. The CLI builds its input from the term,
definition and sorted `not` exclusions of each term in the rule `terms` list.
It sorts entries by term, applies the same text normalization and keeps the
first **8 lowercase hexadecimal characters** of SHA-256. A change to a definition
or exclusion changes the glossary hash of each rule that uses the term. Code
and test tag hashes do not change. The rule status returns to `draft` until a
human validates it again.

Each invariant, scenario and error case also has a **unit hash**. The CLI
computes the unit hash from that unit alone. Each unit hash has the same 8
lowercase hexadecimal characters. Thus a change to scenario `S2` invalidates
only tags on `S2`. Tags on `S1` and the rule stay fresh. Dependency impact comes
from a transitive walk of the link graph. It never changes a hash.

A rule is not ready when its semantic hash differs from `validated_hash` or its
glossary hash differs from `glossary_hash`. A normative change sets the rule
status to `draft` and opens a `change_request` inbox item when `tropis sync`
runs. Revalidation writes the current hashes. It increments `rev` only when an
old hash was different.

## Linking code and tests

Verification tags are annotations in comment lines. Each tag kind has one
keyword. The scanner works for each language:

```go
// @implements(SHR-ACL-012#a3f9c1d2)
func (s *Service) Update(...) { ... }

// @test(SHR-ACL-012.S1#7be20411)
func TestReaderCannotWrite(t *testing.T) { ... }

// @integration(SHR-ACL-012.E1#c91d0e2f)
func TestUpdateMissingDocument(t *testing.T) { ... }
```

```ts
// @e2e(SHR-ACL-012.S1, SHR-ACL-012.E1)
test('a reader cannot modify', async () => { ... });
```

Syntax:

- Use `@kind(target, ...)`. The `.tropis.yaml` file declares each `kind` in
  `tags`. The default list is `implements`, `test`, `integration`, `e2e` and
  `contract`.
- A target has the form `DOCUMENT[.UNIT][#HASH]`. Document IDs match
  `[A-Z]{3}-[A-Z]{2,}-[0-9]{3}`. A unit is a dot and `[A-Z][0-9]+`. A hash has 8
  lowercase hexadecimal characters.
- The scanner reads only a line that starts with a comment prefix: `//`, `#`,
  `--`, `/*`, `*` or `;`. This rule stops false matches in strings and
  documentation.
- The scanner records `file:line` with each tag. It does not find the function
  after the tag.

The scanner is language-independent. It walks the repository line by line. It
skips binary files, the tropis root, VCS metadata, dependency directories and
each path in `scan.exclude`. The scanner applies this regular expression to
comment lines, with the kind list from configuration:

```
@(implements|test|integration|e2e|contract)\(([^)]+)\)
```

### Required verification level

A scenario or error case can declare the kinds it needs. Without a list, the
configuration default applies: `verify` with `verify_mode` `any` or `all`. An
explicit list needs one fresh tag for each listed kind. A tag for the parent
rule never satisfies unit coverage.

- `@implements` is necessary for each validated rule that is not deprecated and
  does not set `traceable: false` (when `defaults.rule_implementation` is
  true). It is also necessary for each ingress point whose rules are all
  validated.
- By default, each scenario and error case needs one tag from
  `[test, integration]` (`verify_mode: any`), unless the rule sets
  `traceable: false` (for process or style rules).
- A rule requests `@e2e` explicitly when it needs that kind, such as a critical
  flow or an access right.

### What the scan proves

The scan proves that a tag exists and is fresh. It does not prove that a test
passes. CI runs the tests separately. CI can require the tagged test names in
the JUnit report.

### Stale tags

A tag whose hash differs from the current semantic or unit hash is **stale**.
`verify` fails on a stale tag. After a human reads the code again,
`tropis ack <id|unit> --file <path>` rewrites only the hash suffix of the tags
for that target in that file. The command keeps each other character. Do not
update a tag by hand.

## CLI

A command writes its result to standard output and diagnostics to standard
error. Each diagnostic has one line. Output is **compact JSON by default** for
agents and Markdown with `--format md`. The `describe` command defaults to
Markdown (`--format json` gives structured output). The `skill` command prints
text. Exit codes: `0` success, `1` failed check, gate or operation, `2` bad
usage.

```
tropis init [dir]                          # scaffold a tropis repository and install the skill
tropis describe <id>                       # Markdown view of a rule (terms, links, units)
tropis check                               # schema + references + glossary + hash consistency
tropis ready [<id>]                        # tropis readiness for one rule and its dependencies, or all rules
tropis verify                              # traceability report: ok / STALE / MISSING / UNKNOWN
tropis report [<id>]                       # rules, units, ingress points and their tag locations
tropis hash <id>                           # current semantic hash and unit hashes
tropis validate <id>                       # human validation: status, validated_hash, glossary_hash, rev
tropis reject <id> --reason <text>         # reopen review and record a comment with the reason
tropis ack <id|unit> --file <path>         # rewrite stale tag hashes after review
tropis sync [--check]                      # reopen stale rules and decisions; --check is read-only
tropis new rule --domain sharing [--area ACL] [--title ...]
tropis new ingress --domain sharing --kind http --operation ... --actor ...
tropis new decision --kind adr|tdr --title ...
tropis inbox list [--status ...] [--assigned ...] [--blocking]
tropis inbox show <id>
tropis inbox open|reply|resolve|wontfix ...
tropis comment list|add|reply|resolve ...
tropis skill                               # print the embedded agent skill
tropis skill --install [--path dir] [--force]
tropis serve [--addr 127.0.0.1:8080] [--token <secret> | --no-token]  # local HTTP server and dynamic web interface
```

`tropis validate`, `tropis reject` and `tropis serve` are human acts. Agent
permissions and the agent skill deny all three commands, and web review
endpoints always require the terminal token printed by `tropis serve`. CI needs a
human code owner approval for each change to `validated_hash`, `glossary_hash`
or a validated status. The CI guard needs a separate account for the agent.
`REV-VAL-001` gives the guard and the shared-account limit. `tropis hash` never writes a file and accepts no hash from
the caller. A write command changes files only inside the repository root.
Document writes stay inside the tropis root. Each write is atomic.

### Checking and readiness

`tropis check` validates each YAML document against its JSON Schema
(`additionalProperties: false`). It verifies identifiers, domain ownership,
glossary terms, link targets, ingress authorization, inbox and comment targets,
decision supersedes references and `validated_hash` and `glossary_hash`
consistency. It does not scan source code. When an active rule is not
validated, `tropis check` adds a non-fatal warning (`NO_VALIDATED_RULES` or
`DRAFT_RULES`) and still exits 0 if no error exists.

`tropis verify` scans verification tags. It reports `ok`, `STALE`, `MISSING` or
`UNKNOWN` for each document and each unit, with tag locations. It exits 0 only
when no stale, missing, orphan or malformed tag remains. `tropis report` lists
every rule with its invariants, scenarios and error cases, each ingress point
and each tag location. With an identifier, it lists only that document. Use
`tropis report --format md` for a readable map of the referential. `tropis ready` does not
run `tropis verify`. With an identifier, it checks that rule and each rule
reached through `depends_on` links. Without an identifier, it checks each
active rule and each decision record. Each rule in scope must be validated,
fresh for its semantic hash and current for its glossary hash. No blocking
inbox item may target a rule in scope. A decision record must be accepted,
rejected or superseded. `tropis verify` owns code and test coverage.
`tropis sync --check` in CI reports stale records and exits 1 without a file
write.

Example `tropis verify --format md` output:

```
SHR-ACL-012  r3 #a3f9c1d2  validated
  impl   service.go:42        ok
  S1     test        update_test.go:18       ok
  S1     e2e         update.tropis.ts:12       ok
  S2     test        update_test.go:40       STALE (7be20411 -> c9d1ee08)
  E1     integration (none)                  MISSING
```

### Agent skill

`tropis skill` prints a self-contained `SKILL.md` from the binary.
`tropis skill --install` writes it to `.claude/skills/tropis/SKILL.md` without a
package manager, script or network access. The skill gives these rules:

- It tells an agent to read the inbox first and apply the human answers.
- It tells the agent to open a question in the inbox and not guess.
- It tells the agent to read rules with `describe` and get hashes from `hash`.
- It tells the agent to use the ASD-STE100 rules of `MDL-TEXT-001` for normative text.
- It tells the agent to add verification tags and to run `check` and `verify`.
- It tells the agent never to run `tropis validate`, `tropis reject` or `tropis serve`.
- It tells the agent never to compute hashes and never to edit mechanical fields by hand.

## Web interface

`tropis serve` starts a local HTTP server. It binds to `127.0.0.1:8080` by default.
Review mutations (`validate`, `reject`, `accept`) require a Bearer token
printed only in the terminal of `tropis serve` by default, even on loopback.
On loopback only, `--no-token` disables the review token while keeping Host,
Origin and JSON Content-Type checks active. A non-loopback `--addr` requires
`--token` at start, refuses `--no-token`, and requires a Bearer token on every
mutation. The binary embeds a dynamic single-page
interface and a JSON API. The interface needs no build step, no CDN and no
network access. The server reads the repository from disk on demand. It
resolves symbolic links and confines reads to non-excluded paths in the
repository root and writes to the tropis root. It checks the Host header on each
request, rejects cross-origin or null Origin headers, and requires
`Content-Type: application/json` on JSON mutations. A request without Origin
stays accepted when Host is valid. On `PUT /api/files`, direct edits to mechanical fields (`id`, `status`, `rev`,
`validated_hash`, `glossary_hash`) are rejected with HTTP 422, an outdated ETag
returns HTTP 409 Conflict, and a normative edit to a validated rule or accepted
decision reopens the document and opens a `change_request` before validation
runs. A mutation writes atomically only after validation passes. Bad content
changes no file.

Views and capabilities:

- **Overview**: counts, validation progress, blocking items and verification
  gaps.
- **Rules**: filter by domain and status. The detail view gives the statement,
  invariants, scenarios, errors, links, interaction diagram, glossary term
  tooltips, verification status, comment thread, **validate** and **reject**
  actions. A reject action needs a reason.
- **Inbox**: filter by status, owner and blocking flag. Open an item, reply, or
  resolve the item with an action and a reference.
- **Decisions**: ADRs and TDRs with context, decision, consequences,
  alternatives, links and comments. The view gives **accept** and **reject**
  actions.
- **Files**: browse files in the tropis root, view content, comment on a file
  with `file:PATH`, and save edits only when validation passes. An error keeps
  the file as it was.
- **Verification**: coverage and freshness for each document and unit, with tag
  locations.
- **Comments**: each rule, ingress point, inbox item, decision record and file
  view has a comment thread with add, reply and resolve actions.

API endpoints are under `/api`: `overview`, `rules`, `rules/{id}`,
`rules/{id}/validate`, `rules/{id}/reject`, `ingresses`, `ingresses/{id}`,
`inbox`, `inbox/{id}/reply`, `inbox/{id}/resolve`, `inbox/{id}/wontfix`,
`decisions`, `decisions/{id}/accept`, `decisions/{id}/reject`, `comments`,
`comments/{id}/reply`, `comments/{id}/resolve`, `files`, `files/content`,
`verify`. An unknown route or identifier returns 404. A bad request body
returns 400. An unauthenticated mutation returns 401. A cross-origin or bad
Host request returns 403. A file conflict returns 409. A non-JSON mutation
returns 415. A validation error returns 422 with machine-readable messages.

## Automated checks

The same checks run locally (a hook or pre-commit) and in CI.

| Check | Fails when |
|---|---|
| Schema | A YAML document violates its JSON Schema (`additionalProperties: false`) |
| References | A link, ingress rule, authorization, error, inbox target, comment target or supersedes points to an absent document |
| Glossary | A rule lists a term absent from its domain glossary, or a term occurs two times |
| Domain | A rule domain, prefix or file location does not match its domain |
| Identity | Two documents share an identifier or a unit identifier has a bad format |
| Validation | A validated rule lacks `validated_hash` or `glossary_hash`, or either hash differs from the current value |
| Coverage | A validated rule or a required ingress point lacks `@implements`; a scenario or error lacks a required verify kind |
| Freshness | A tag hash differs from the current semantic or unit hash |
| Orphans | A tag names an unknown document or unit |
| Inbox | A blocking item is `open` or `answered` during `ready` in its scope |
| Readiness | A rule in scope is not validated or fresh, a decision is not closed, or a blocking item is open |

The `check` command does not yet check the ASD-STE100 style rules. A reviewer
adds a comment when a sentence breaks `MDL-TEXT-001`, as `MDL-TEXT-001.E1` and
`MDL-TEXT-001.E2` state.

## Work with an agent

In `CLAUDE.md` / `AGENTS.md`:

```
Before a change to code:
1. `tropis inbox list --assigned agent --status answered` and apply the answers.
2. `tropis describe <id>` for each related rule. Implement only `validated` rules.
3. If no rule covers the case: `tropis inbox open --kind question ...`. Do not guess.
4. Get hashes from `tropis hash`, then add @implements / @test / @integration / @e2e tags.
5. Run `tropis check` and `tropis verify`.
Never edit by hand: id, rev, validated_hash, glossary_hash, tag hashes, timestamps.
Never run tropis validate or tropis reject.
```

See `AGENTS.md` in this repository for the full agent workflow. The workflow
also tells the agent to use the ASD-STE100 style rules when it writes a
specification document.

## Inspirations

- [Doorstop](https://github.com/doorstop-dev/doorstop): one YAML file per
  requirement, a `reviewed` fingerprint and suspect links.
- StrictDoc, Sphinx-Needs and OpenFastTrace: textual requirements, links and
  traceability.
- Tropis Kit and OpenTropis: specification-driven development for agents.
- [ASD-STE100](https://www.asd-ste100.org/): Simplified Technical English for
  clear and consistent technical text.

## Roadmap

1. **Done - initial specification**: schemas, domains, glossaries, rules,
   ingress points, decision records, inbox items, comments and the ASD-STE100
   rule for this project.
2. CLI core: `init`, `check`, `describe`, `hash`, `new`, JSON Schema validation
   and canonical YAML.
3. Traceability: tag scanner, `verify`, `ack`, `ready`.
4. Review workflow: `validate`, `reject`, inbox commands and comments.
5. Web interface: `serve` with embedded dynamic UI and JSON API.
6. Agent distribution: `skill` emission and installation, with the ASD-STE100
   style rules.
7. Contradiction checks between related rules by domain and shared terms.
