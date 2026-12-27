<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/tropis-logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/tropis-logo-light.svg">
    <img alt="tropis (τρόπις) — a business rule referential for humans and agents" src="docs/assets/tropis-logo-light.svg" width="320">
  </picture>
</p>

# tropis — a specification & traceability referential for humans and agents

`tropis` is a single-binary Go tool for storing, reviewing, and tracing behavioral specifications in
Git. Specifications live as small, schema-validated YAML files grouped by domain — with glossaries,
ingress points, decision records (ADR/TDR), an async blocking inbox, review comments, an embedded
Web UI, a CLI built for agents, and a built-in stdio LSP.

In Spec-Driven Development terms, `tropis` is a **spec-anchored governance layer**, not a code
generator and not "spec-as-source" meta-programming. It manages **contracts and intent**; proving
that code and tests actually honor those contracts still belongs to your test, mutation, and review
harness.

---

## What `tropis` solves — and what it does not

### What `tropis` actually gives you

- **Stops silent guessing across agent sessions.** Agents read `validated` rules via `tropis describe`
  and check readiness via `tropis ready`. When behavior is unspecified or contradictory, they open a
  blocking question in `docs/specs/inbox/` instead of inventing implicit rules.
- **Mechanical Spec → Code drift detection.** Every rule, unit (`I1`/`S1`/`E1`), and declared
  glossary term list has a deterministic 8-hex SHA-256 semantic hash. Editing scenario `S2` marks
  only `@test(...S2#hash)` tags stale; editing a glossary definition invalidates every rule that
  declares that term via `glossary_hash`.
- **Bidirectional glossary hygiene.** `tropis check` fails on unknown or duplicate terms, and warns
  on both `UNDECLARED_TERM` (a domain glossary term used in rule text but omitted from `terms:`) and
  `UNUSED_TERM` (a term listed in `terms:` that never appears in the text).
- **Reviewable specs without reading raw Markdown in a terminal.** `tropis serve` embeds a
  zero-build Web UI with Git-backed semantic diffs against the last validated commit, a sequential
  review queue, a scrollable right-rail wiki TOC, glossary hover tooltips, and interactive Mermaid
  dependency graphs. `tropis lsp` surfaces tag hover tooltips and stale-hash diagnostics inside your
  editor.
- **Zero operational dependencies.** Plain YAML files in Git, one Go binary, offline by default.

### What `tropis` does NOT solve (why you need a harness around it)

- **It does not prove that code or tests are correct.** `tropis verify` is a language-agnostic regex
  scanner over comment lines (`@implements`, `@test`, `@property`, ...). A green `verify` proves
  that tags exist and match current hashes — **not** that tests pass, are non-degenerate, or test
  the right assertions. Coding agents can optimize the proxy (Goodhart's law / reward hacking),
  write trivial fixtures, or run `tropis ack` without adapting code.
- **It does not detect Code → Spec drift.** If code changes in a PR without modifying YAML, every
  hash stays green.
- **It is not a "spec compiler".** Specifications in natural language (even structured as YAML
  invariants and Given/When/Then scenarios) stay under-specified compared to executable code. Write
  **observable contracts, boundaries, invariants, failure modes, and ADRs** — not internal
  implementation details, or you will pay a high churn tax on every refactor.
- **It is overkill for trivial work.** Throwaway prototypes, simple CRUD, and internal performance
  or refactoring passes that do not alter contracts should stay on a lightweight fast lane rather
  than creating disposable rules.

---

## How `tropis` fits in an engineering harness

`tropis` works best as the **permanent contract layer** inside a wider verification harness where
each layer covers a distinct failure mode:

| Layer | Role | Failure mode it catches |
| --- | --- | --- |
| **1. Contracts & Governance (`tropis`)** | Versioned YAML rules, glossaries, ingress points, ADR/TDR, blocking inbox, Web UI review, `verify`, `ci-guard` (`suspect_acks`) | Ambiguous intent, silent guessing, terminological drift, Spec → Code staleness |
| **2. Execution & Anti-Goodhart Proof** | Real test runs (`-race`, browser/e2e), **property-based tests** on invariants with `verify: [property]` (`rapid` / `fast-check`), **mutation testing** (`gremlins` / `stryker`) scoped to changed `domain/` & `app/` files | Broken code, skipped tests, degenerate fixtures, tautological assertions behind `@test` tags |
| **3. Adversarial Review** | Independent reviewer (ideally a different model family, fresh context with only `tropis describe` + `git diff`) | Semantic mismatches, **Code → Spec** drift, suspicious hash-only `ack` updates |
| **4. Architecture & Perf Audits** | Static layering lint (`go-arch-lint`), measured scaling benchmarks / `pprof` / `prodlike` `EXPLAIN ANALYZE` at domain milestones | Structural erosion, hidden $O(N^2)$ or N+1 regressions |

---

## Quickstart

```bash
# Install directly with Go
go install github.com/JLugagne/tropis@latest

# Or build the single binary from source
go build -o tropis .

# Initialize docs/specs/, .tropis.yaml, schemas, and the embedded agent skill
./tropis init

# Open the embedded Web UI (loopback, no token needed by default)
./tropis serve

# Everyday checks (local or CI)
./tropis check --format md
./tropis sync --check --format md
./tropis ready --format md
./tropis verify --format md
```

---

## Repository layout

```text
.tropis.yaml                  # root, tag kinds, default verify policy, scan exclusions
docs/specs/
  schema/                     # JSON Schemas (additionalProperties: false)
  domains/
    sharing/
      domain.yaml             # bounded context name, prefix, dependencies
      glossary.yaml           # domain terms, definitions, explicit exclusions
      rules/
        SHR-ACL-012.yaml      # one YAML file per rule
      ingress/
        SHR-IN-004.yaml       # external entry points + authorization rules
  decisions/                  # ADR-0001.yaml, TDR-0001.yaml, ...
  inbox/                      # INB-0001.yaml, ... (blocking/non-blocking questions)
  comments/                   # CMT-0001.yaml, ... (document or file:PATH threads)
```

Example `.tropis.yaml`:

```yaml
root: docs/specs
tags: [implements, test, integration, e2e, contract, property]
defaults:
  verify: [test, integration]
  verify_mode: any            # any | all (for scenarios/errors without explicit verify)
  rule_implementation: true   # validated rules require @implements
scan:
  exclude: [.git, node_modules, vendor, dist, build, public, _site, docs/specs]
```

Identifiers are **stable and never reused**. Removed rules transition to `deprecated`.

---

## Document formats

### Rule (`docs/specs/domains/<domain>/rules/<ID>.yaml`)

```yaml
id: SHR-ACL-012
domain: sharing
title: A reader cannot modify a document
status: validated             # draft | validated | deprecated
rev: 3                        # mechanical: written by CLI on revalidation
validated_hash: a3f9c1d2      # mechanical: written by human validation
glossary_hash: 6f1a20c4       # mechanical: written by human validation
statement: >
  A Member with the Reader role on a Document may read it, never modify it.
terms: [Member, Document, Reader]
invariants:
  - id: SHR-ACL-012.I1
    text: Reader implies no write.
    verify: [property]        # optional: invariants without verify stay optional
scenarios:
  - id: SHR-ACL-012.S1
    verify: [test, e2e]       # explicit list requires all listed kinds
    given: A Member Reader on a Document.
    when: The Member attempts to modify the Document.
    then: The system refuses the write with ACCESS_DENIED.
errors:
  - id: SHR-ACL-012.E1
    verify: [integration]
    when: The Document does not exist or is not visible.
    response: NOT_FOUND.
links:
  - { type: depends_on, target: IDN-AUTH-003 }
interaction: |
  sequenceDiagram
    Sharing->>Access: can(member, write, doc)
    Access-->>Sharing: deny
```

- **Invariants** without `verify` are optional for coverage (freshness is still checked if tagged).
  Declaring `verify: [property]` (or any configured tag kind) makes that invariant required in
  `tropis verify`.
- **Scenarios and error cases** use their explicit `verify` list (`all` mode), or fall back to
  `defaults.verify` + `defaults.verify_mode` unless the rule sets `traceable: false`.

### Domain, glossary, and ingress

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

```yaml
# domains/sharing/ingress/SHR-IN-004.yaml
id: SHR-IN-004
kind: http                    # http | event | cli | webhook
operation: PUT /documents/{id}
actor: Member
rules: [SHR-ACL-012, SHR-ACL-015]
authorization: [SHR-ACL-012]  # subset of rules
errors: [SHR-ACL-012.E1]
```

### Decision records (`ADR-*` / `TDR-*`), inbox (`INB-*`), and comments (`CMT-*`)

- **Decisions** (`docs/specs/decisions/`) capture architectural and technical trade-offs with
  `status: draft | proposed | accepted | rejected | superseded`, `alternatives`, `supersedes`, and
  a semantic `validated_hash`.
- **Inbox items** (`docs/specs/inbox/`) track `question`, `missing_rule`, `contradiction`,
  `change_request`, and `suspect_link` items. Any `blocking: true` item with status `open` or
  `answered` makes `tropis ready` fail for its target rules.
- **Comments** (`docs/specs/comments/`) attach threaded review discussions to any document ID or
  `file:<repo-relative-path>`.

---

## Semantic, glossary, and unit hashes

Only the CLI computes hashes (`tropis hash <id>`). Hashes are independent of Git history and YAML
formatting:

1. **Semantic hash** (8 lowercase hex chars of SHA-256 over canonical NFC-normalized JSON): covers
   normative fields (`statement`, `invariants`, `scenarios`, `errors`, `interaction`, sorted
   `depends_on`, and `traceable: false`). Title, comments, formatting, and non-`depends_on` links
   do not invalidate it.
2. **Glossary hash** (8 hex chars): hashes the definitions and `not` exclusions of the terms listed
   in `rule.terms`. Changing a term definition invalidates the rules that declare it without
   invalidating code tag hashes.
3. **Unit hash** (8 hex chars): computed per individual invariant, scenario, or error case. Editing
   `S2` marks only `S2` tags stale — `S1` stays fresh.

Editing a validated rule or accepted decision externally makes it stale; `tropis sync` reopens it
to `draft` / `proposed` and opens a `change_request` inbox item. `tropis sync --check` reports stale
records in CI without modifying files.

---

## Traceability tags, `verify`, `ack`, and LSP

Verification tags live on comment lines (`//`, `#`, `--`, `/*`, `*`, `;`) in any language:

```go
// @implements(SHR-ACL-012#a3f9c1d2)
func (s *Service) Update(...) { ... }

// @property(SHR-ACL-012.I1#91e4c2a0)
func TestReaderCannotWriteProperty(t *testing.T) { ... }

// @test(SHR-ACL-012.S1#7be20411)
func TestReaderCannotWrite(t *testing.T) { ... }
```

- `tropis verify` reports `ok`, `STALE`, `MISSING`, `UNKNOWN`, `malformed`, `orphan`, and
  `deprecated` entries (`--format json|md|sarif`).
- `tropis ack <id|unit> --file <path>` rewrites only stale hash suffixes for that target in that
  file after review, preserving every other character.
- `tropis lsp` starts a stdio JSON-RPC 2.0 Language Server reusing the exact same tag parser and
  referential model for editor hover tooltips and live stale/orphan/unpinned diagnostics.

---

## Web interface (`tropis serve`)

`tropis serve` runs a local HTTP server (default `127.0.0.1:8080`) with an embedded vanilla-JS SPA
and JSON API under `/api` — no build step, no CDN, reads directly from disk on every request.

- **Security model:**
  - **On loopback (`127.0.0.1`, `localhost`, `::1`):** runs **without a Bearer token by default**
    for low-friction local review, while enforcing `Host`, `Origin`, and `Content-Type: application/json`
    checks on mutations, symlink-safe path confinement, atomic writes, and ETag conflict detection
    (`HTTP 409`). Pass `--token <secret>` to enable Bearer auth on loopback (`--no-token` remains
    accepted as an explicit no-op on loopback).
  - **Outside loopback (`0.0.0.0`, LAN, etc.):** `--token <secret>` is mandatory (startup fails
    without it; `--no-token` is refused) and every `/api/` read and mutation requires the Bearer
    token.
- **Review UX:** Overview dashboard, domain & rule views with Git-backed semantic diffs
  (*changes-only* filter), sequential review queue (`Validate & Next`, `[` / `]`), scrollable
  right-rail wiki TOC (with automatic domain fallback on direct rule links), glossary hover
  tooltips, interactive Mermaid graphs with a node inspector drawer, inbox & decision review flows,
  verification report, and validated file browser.

### Static documentation for GitHub Pages / GitLab Pages (`tropis pages`)

`tropis pages [--out public]` generates a **read-only static snapshot** of the same Web UI so the
specifications can be published from GitHub Pages or GitLab Pages without running a server:

```bash
./tropis pages --out public
```

The output directory contains `index.html`, `data.json`, `.nojekyll`, and `assets/` (CSS, JS,
Mermaid, DOMPurify, favicon). Asset links and the `data.json` fetch are relative, so the site works
at a domain root or under a project subpath such as `https://user.github.io/repo/`. The UI loads the
snapshot from `data.json` with no `/api` request and hides review/mutation controls; write actions
show a read-only error. Add the output directory to `scan.exclude` if you publish somewhere other
than `public` or `_site` (both are excluded by the default `tropis init` configuration).

GitHub Actions (Pages) example:

```yaml
name: Pages
on:
  push:
    branches: [main]
permissions:
  contents: read
  pages: write
  id-token: write
jobs:
  deploy:
    runs-on: ubuntu-latest
    environment:
      name: github-pages
      url: ${{ steps.deployment.outputs.page_url }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: go run . pages --out public
      - uses: actions/configure-pages@v5
      - uses: actions/upload-pages-artifact@v3
        with:
          path: public
      - id: deployment
        uses: actions/deploy-pages@v4
```

GitLab CI (Pages) example:

```yaml
pages:
  image: golang:1.27
  script:
    - go build -o tropis .
    - ./tropis pages --out public
  artifacts:
    paths:
      - public
  rules:
    - if: $CI_COMMIT_BRANCH == $CI_DEFAULT_BRANCH
```

---

## Human validation guardrails & CI (`cmd/ci-guard`)

Local agent hooks (such as `.claude/hooks/guard-tropis.py`) and skill instructions (`tropis skill`)
are **ergonomic guardrails** to stop an agent from running `tropis validate` / `reject` / `serve`
or editing mechanical YAML fields by accident. They are **not** a hard security boundary when an
agent has shell/file write access on your machine.

For pull requests, `cmd/ci-guard` inspects the `base..head` Git diff using full YAML parsing:

- Detects changes to `validated_hash`, `glossary_hash`, `status: validated|accepted`, and guarded
  paths (default: `.github/`, `.tropis.yaml`, `.claude/settings.json`, `<root>/schema/`, plus
  optional `--guard-paths` for repo-specific files).
- Detects **`suspect_acks`**: source files outside the tropis root whose diff *only* rewrites
  verification tag hashes with zero code or test edits, surfacing them as CI warnings for reviewers.
- In [`.github/workflows/tropis-ci.yml`](.github/workflows/tropis-ci.yml), enforcing distinct human
  `CODEOWNER` approval (`reviewer !== author`) is **opt-in** via repository variables
  (`TROPIS_REQUIRE_DISTINCT_OWNER=true` or `TROPIS_AGENT_ACCOUNTS`), so solo maintainers are not
  deadlocked while multi-actor/bot-account repos can enforce strict separation.

---

## CLI reference

Output is compact JSON by default (`--format md` for Markdown; `--format sarif` on `verify`).
`describe` defaults to Markdown; `skill` prints plain text. Exit codes: `0` success, `1` failed
check/gate/operation, `2` bad usage.

```text
tropis init [dir]                          # scaffold docs/specs/, .tropis.yaml, and agent skill
tropis describe <id> [--format md|json]    # resolved view of a rule, ingress, decision, or inbox item
tropis check [--format md|json]            # schema, references, glossary (incl. UNDECLARED/UNUSED warnings), hashes
tropis ready [<id>] [--format md|json]     # readiness gate for a rule (+ depends_on closure) or full repo
tropis verify [--format md|json|sarif]     # scan source tags: ok / STALE / MISSING / orphan / malformed
tropis report [<id>] [--format md|json]    # traceability map of rules, units, ingresses, and tag locations
tropis hash <id>                           # compute semantic, glossary, and unit hashes
tropis validate <id>                       # human validation: status, hashes, rev
tropis reject <id> --reason <text>         # reopen to draft and record an open comment
tropis ack <id|unit> --file <path>         # rewrite stale tag hashes after reviewing code
tropis sync [--check] [--format md|json]   # reopen stale validated rules/decisions (--check is read-only)
tropis new rule|ingress|decision ...       # scaffold a new YAML document with the next stable ID
tropis inbox list|show|open|reply|resolve|wontfix ...
tropis comment list|add|reply|resolve ...
tropis skill [--install] [--path dir] [--force]
tropis lsp                                 # stdio JSON-RPC 2.0 language server for verification tags
tropis serve [--addr 127.0.0.1:8080] [--token <secret> | --no-token]
tropis pages [--out dir]                  # static read-only Web UI + data.json for GitHub/GitLab Pages
tropis upgrade [--check] [--version tag] [--force] [--format md|json]
tropis version [--format md|json]         # also available via --version
```

## Normative writing style (ASD-STE100)

Specifications in this repository follow the concepts of [ASD-STE100](https://www.asd-ste100.org/)
Simplified Technical English (short sentences, active voice, simple tenses, consistent domain
glossary terms, no `shall`/`should` or Latin abbreviations — see `MDL-TEXT-001` and `ADR-0006`).
This is a **writing guideline** embedded in `tropis skill` and reviewed by humans, not a hard
mechanical linter in `tropis check`.

## Inspirations

- [Doorstop](https://github.com/doorstop-dev/doorstop): one YAML file per requirement, reviewed
  fingerprints, and suspect links.
- StrictDoc, Sphinx-Needs, and OpenFastTrace: structured textual requirements and traceability.
- GitHub Spec Kit and OpenSpec: specification-driven workflows for coding agents.
- [ASD-STE100](https://www.asd-ste100.org/): Simplified Technical English for unambiguous technical
  prose.

## License

`tropis` is licensed under the [MIT License](LICENSE). Third-party software notices and embedded
asset attributions are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
