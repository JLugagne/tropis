<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/tropis-logo-dark.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/tropis-logo-light.svg">
    <img alt="tropis (τρόπις) — Git-native specs and code traceability for humans and coding agents" src="docs/assets/tropis-logo-light.svg" width="320">
  </picture>
</p>

<h3 align="center">Git-native specifications &amp; code traceability for humans and coding agents</h3>

<p align="center">
  Versioned YAML business rules, glossaries, ADRs, a blocking agent inbox, SHA-256 drift detection,<br>
  an embedded Web UI, static docs export, and a built-in LSP — in a single offline Go binary.
</p>

<p align="center">
  <a href="https://github.com/JLugagne/tropis/actions/workflows/tropis-ci.yml"><img src="https://github.com/JLugagne/tropis/actions/workflows/tropis-ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/JLugagne/tropis/releases"><img src="https://img.shields.io/github/v/release/JLugagne/tropis?sort=semver" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/JLugagne/tropis"><img src="https://pkg.go.dev/badge/github.com/JLugagne/tropis.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="MIT License"></a>
</p>

<p align="center">
  <a href="#install--quickstart">Install &amp; Quickstart</a> ·
  <a href="#how-it-works">How it works</a> ·
  <a href="#what-tropis-solves--and-what-it-does-not">Honest scope</a> ·
  <a href="#web-interface-tropis-serve--static-pages">Web UI &amp; Pages</a> ·
  <a href="#cli-reference">CLI Reference</a>
</p>

---

**`tropis`** *(from Greek τρόπις, the keel of a ship)* is a single-binary Go tool for **Spec-Driven Development** and **requirements traceability** in Git. It gives humans and coding agents (Claude Code, Codex, Cursor, Windsurf, etc.) one versioned, schema-validated source of truth for behavioral contracts, architectural decisions, and open questions — and mechanically detects when code or tests drift behind a changed specification.

> In Spec-Driven Development terms, `tropis` is a **spec-anchored governance layer**, not a code generator and not "spec-as-source" meta-programming. It governs **contracts and intent**; proving that code actually honors those contracts still belongs to your test, mutation, and review harness.

---

## Why `tropis`?

- **Stop coding agents from silently guessing.** Agents query `validated` rules with `tropis describe` and check `tropis ready` before editing code. When behavior is missing or contradictory, they open a blocking question in `docs/specs/inbox/` instead of inventing implicit requirements.
- **Surgical Spec → Code drift detection.** Every rule, invariant (`I1`), scenario (`S1`), error case (`E1`), and declared glossary term set gets a deterministic 8-hex SHA-256 semantic hash. Editing scenario `S2` flags only `@test(...S2#hash)` as stale; editing a glossary definition invalidates every rule that depends on that term.
- **Built for both greenfield and brownfield repos.** Capture legacy behavior incrementally with `status: extracted` rules — kept outside mandatory coverage gates until a human reviews and validates them.
- **Human-friendly review without reading raw YAML.** `tropis serve` embeds a zero-build Web UI with Git-backed semantic diffs, a keyboard-driven review queue, wiki TOC, glossary tooltips, and interactive Mermaid dependency graphs. Publish a read-only static site to GitHub Pages or GitLab Pages with `tropis pages`.
- **Editor & CI native.** Built-in stdio **LSP** (`tropis lsp`) for live hover tooltips and stale-tag diagnostics, **SARIF** output (`tropis verify --format sarif`) for GitHub Code Scanning, and `cmd/ci-guard` to catch unauthorized validation edits or hash-only `ack` updates in pull requests.
- **Zero operational dependencies.** Plain YAML files in Git, one Go binary, offline by default (only `tropis upgrade` talks to GitHub Releases over HTTPS with mandatory SHA-256 verification).

---

## How it works

```mermaid
flowchart LR
  A["YAML Specs in Git<br/>rules, glossaries, ADRs"] -->|Review & validate| B["Human Gate<br/>Web UI / CLI / ci-guard"]
  B -->|tropis describe & ready| C["Coding Agent or Dev<br/>asks blocking inbox if unclear"]
  C -->|"@implements / @test#hash"| D["Code & Tests<br/>any language"]
  D -->|tropis verify / LSP / SARIF| E["CI & Editor Feedback<br/>STALE / MISSING / ORPHAN"]
  E -.->|Spec changed| A
```

1. **Author or extract specs** as small schema-validated YAML files under `docs/specs/`.
2. **Review and validate** them in `tropis serve` (or `tropis validate <ID>`), locking their semantic and glossary hashes.
3. **Link code and tests** with language-agnostic comment tags (`// @implements(SHR-ACL-012#a3f9c1d2)`, `# @test(SHR-ACL-012.S1#7be20411)`).
4. **Verify continuously** in your editor (`tropis lsp`) and CI (`tropis check`, `tropis sync --check`, `tropis verify --format sarif`).

---

## Install & Quickstart

### Install

```bash
# Install with Go
go install github.com/JLugagne/tropis@latest

# Or download a prebuilt archive (Linux / macOS / Windows, amd64 / arm64) from:
# https://github.com/JLugagne/tropis/releases

# Keep an installed binary up to date (HTTPS + SHA-256 verified)
tropis upgrade
```

<details>
<summary>Build from source</summary>

```bash
git clone https://github.com/JLugagne/tropis.git
cd tropis
make build   # outputs bin/tropis with version embedded via ldflags
```

</details>

### 60-second Quickstart

```bash
# 1. Scaffold docs/specs/, .tropis.yaml, JSON schemas, and the embedded agent skill
tropis init

# 2. Install the agent skill (for Claude Code / coding agents)
tropis skill --install

# 3. Open the embedded Web UI (loopback, no token required by default)
tropis serve

# 4. Run everyday governance & traceability checks (local or CI)
tropis check --format md
tropis sync --check --format md
tropis ready --format md
tropis verify --format md
```

---

## What `tropis` solves — and what it does not

### What `tropis` gives you

- **Explicit contract boundaries** across sessions, contributors, and coding agents.
- **Deterministic hash-based staleness tracking** at rule, glossary, and individual scenario/invariant/error granularity.
- **Bidirectional glossary hygiene:** `tropis check` fails on unknown or duplicate terms, and warns on both `UNDECLARED_TERM` (a domain glossary term used in rule text but omitted from `terms:`) and `UNUSED_TERM` (a term listed in `terms:` that never appears in the text).
- **Reviewable specs & static publishing** with zero frontend toolchain (`tropis serve`, `tropis pages`).

### What `tropis` does NOT solve (why you still need a verification harness)

- **It does not prove that code or tests are correct.** `tropis verify` is a language-agnostic regex scanner over comment lines (`@implements`, `@test`, `@property`, ...). A green `verify` proves tags exist and match current hashes — **not** that tests pass, are non-degenerate, or assert the right behavior. Agents can optimize the proxy (Goodhart's law), write trivial fixtures, or run `tropis ack` without adapting code.
- **It does not detect Code → Spec drift.** If code changes in a PR without modifying YAML, every hash stays green.
- **It is not a "spec compiler".** Natural-language specs (even structured as YAML invariants and Given/When/Then scenarios) stay under-specified compared to executable code. Write **observable contracts, boundaries, invariants, failure modes, and ADRs** — not internal implementation details, or you will pay a high churn tax on every refactor.
- **It is overkill for trivial work.** Throwaway prototypes, simple CRUD, and internal refactors that do not alter contracts should stay on a lightweight fast lane rather than creating disposable rules.

### How `tropis` fits in an engineering harness

| Layer | Role | Failure mode it catches |
| --- | --- | --- |
| **1. Contracts & Governance (`tropis`)** | Versioned YAML rules, glossaries, ingress points, ADR/TDR, blocking inbox, Web UI review, `verify`, `ci-guard` (`suspect_acks`) | Ambiguous intent, silent guessing, terminological drift, Spec → Code staleness |
| **2. Execution & Anti-Goodhart Proof** | Real test runs (`-race`, browser/e2e), **property-based tests** on invariants with `verify: [property]` (`rapid` / `fast-check`), **mutation testing** (`gremlins` / `stryker`) scoped to changed `domain/` & `app/` files | Broken code, skipped tests, degenerate fixtures, tautological assertions behind `@test` tags |
| **3. Adversarial Review** | Independent reviewer (ideally a different model family, fresh context with only `tropis describe` + `git diff`) | Semantic mismatches, **Code → Spec** drift, suspicious hash-only `ack` updates |
| **4. Architecture & Perf Audits** | Static layering lint (`go-arch-lint`), measured scaling benchmarks / `pprof` / `EXPLAIN ANALYZE` at domain milestones | Structural erosion, hidden $O(N^2)$ or N+1 regressions |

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
status: validated             # draft | extracted | validated | deprecated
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

- **Brownfield adoption (`extracted`):** Run `tropis new rule --status extracted` to document existing legacy code progressively. `extracted` rules stay outside mandatory `verify` and `ready` gates until a human validates them (or rejects them to `draft`).
- **Invariants** without `verify` are optional for coverage (freshness is still checked if tagged). Declaring `verify: [property]` (or any configured tag kind) makes that invariant required in `tropis verify`.
- **Scenarios and error cases** use their explicit `verify` list (`all` mode), or fall back to `defaults.verify` + `defaults.verify_mode` unless the rule sets `traceable: false`.

<details>
<summary>Domain, glossary, ingress, decisions, inbox, and comments formats</summary>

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

- **Decisions** (`docs/specs/decisions/`): `ADR-*` / `TDR-*` with `status: draft | proposed | accepted | rejected | superseded`, `alternatives`, `supersedes`, and a semantic `validated_hash`.
- **Inbox items** (`docs/specs/inbox/`): `question`, `missing_rule`, `contradiction`, `change_request`, and `suspect_link`. Any `blocking: true` item with status `open` or `answered` makes `tropis ready` fail for its target rules.
- **Comments** (`docs/specs/comments/`): threaded review discussions attached to any document ID or `file:<repo-relative-path>`.

</details>

---

## Semantic, glossary, and unit hashes

Only the CLI computes hashes (`tropis hash <id>`). Hashes are independent of Git history and YAML formatting:

1. **Semantic hash** (8 lowercase hex chars of SHA-256 over canonical NFC-normalized JSON): covers normative fields (`statement`, `invariants`, `scenarios`, `errors`, `interaction`, sorted `depends_on`, and `traceable: false`). Title, comments, formatting, and non-`depends_on` links do not invalidate it.
2. **Glossary hash** (8 hex chars): hashes the definitions and `not` exclusions of the terms listed in `rule.terms`. Changing a term definition invalidates the rules that declare it without invalidating code tag hashes.
3. **Unit hash** (8 hex chars): computed per individual invariant, scenario, or error case. Editing `S2` marks only `S2` tags stale — `S1` stays fresh.

Editing a validated rule or accepted decision externally makes it stale; `tropis sync` reopens it to `draft` / `proposed` and opens a `change_request` inbox item. `tropis sync --check` reports stale records in CI without modifying files.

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

- `tropis verify` reports `ok`, `STALE`, `MISSING`, `UNKNOWN`, `malformed`, `orphan`, and `deprecated` entries (`--format json|md|sarif`).
- `tropis ack <id|unit> --file <path>` rewrites only stale hash suffixes for that target in that file after review, preserving every other character.
- `tropis lsp` starts a stdio JSON-RPC 2.0 Language Server reusing the exact same tag parser and model for editor hover tooltips and live stale/orphan/unpinned diagnostics.

---

## Web interface (`tropis serve`) & Static Pages

`tropis serve` runs a local HTTP server (default `127.0.0.1:8080`) with an embedded vanilla-JS SPA and JSON API under `/api` — no build step, no CDN, reading directly from disk on every request.

- **Review UX:** Overview dashboard, domain & rule views with Git-backed semantic diffs (*changes-only* filter), sequential review queue (`Validate & Next`, `[` / `]`), scrollable wiki TOC, glossary hover tooltips, interactive Mermaid graphs with a node inspector drawer, inbox & decision review flows, verification report, and validated file browser.
- **Security model:**
  - **Loopback (`127.0.0.1`, `localhost`, `::1`):** runs without a Bearer token by default for low-friction local review, while enforcing `Host`, `Origin`, and `Content-Type: application/json` checks on mutations, symlink-safe path confinement, atomic writes, and ETag conflict detection (`HTTP 409`). Pass `--token <secret>` to require Bearer auth on loopback.
  - **Non-loopback (`0.0.0.0`, LAN, etc.):** `--token <secret>` is mandatory and every `/api/` read and mutation requires the Bearer token.

### Static documentation for GitHub Pages / GitLab Pages (`tropis pages`)

`tropis pages [--out public]` exports a **read-only static snapshot** (`index.html`, `data.json`, `.nojekyll`, `assets/`) of the same Web UI so specifications can be hosted on GitHub Pages or GitLab Pages with relative asset paths (works at domain roots and project subpaths like `https://user.github.io/repo/`).

<details>
<summary>GitHub Actions &amp; GitLab CI snippets for <code>tropis pages</code></summary>

**GitHub Actions (Pages):**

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

**GitLab CI (Pages):**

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

</details>

---

## Human validation guardrails & CI (`cmd/ci-guard`)

Local agent hooks (such as `.claude/hooks/guard-tropis.py`) and skill instructions (`tropis skill`) are **ergonomic guardrails** to stop an agent from running `tropis validate` / `reject` / `serve` or editing mechanical YAML fields by accident. They are not a hard security boundary when an agent has shell/file write access on your machine.

For pull requests, `cmd/ci-guard` inspects the `base..head` Git diff with full YAML parsing:

- Detects changes to `validated_hash`, `glossary_hash`, `status: validated|accepted`, and guarded paths (default: `.github/`, `.tropis.yaml`, `.claude/settings.json`, `<root>/schema/`, plus optional `--guard-paths`).
- Detects **`suspect_acks`**: source files outside the tropis root whose diff *only* rewrites verification tag hashes with zero code or test edits, surfacing CI warnings for human reviewers.
- In [`.github/workflows/tropis-ci.yml`](.github/workflows/tropis-ci.yml), enforcing distinct human `CODEOWNER` approval (`reviewer !== author`) is **opt-in** via repository variables (`TROPIS_REQUIRE_DISTINCT_OWNER=true` or `TROPIS_AGENT_ACCOUNTS`), so solo maintainers are not deadlocked while multi-actor/bot-account repos can enforce strict separation.

---

## CLI reference

Output is compact JSON by default (`--format md` for Markdown; `--format sarif` on `verify`). `describe` defaults to Markdown; `skill` prints plain text. Exit codes: `0` success, `1` failed check/gate/operation, `2` bad usage.

```text
tropis init [dir]                                              # scaffold docs/specs/, .tropis.yaml, and agent skill
tropis describe <id> [--format md|json]                        # resolved view of a rule, ingress, decision, or inbox item
tropis check [--format md|json]                                # schema, references, glossary warnings, and hashes
tropis ready [<id>] [--format md|json]                         # readiness gate for a rule (+ depends_on closure) or full repo
tropis verify [--format md|json|sarif]                         # scan source tags: ok / STALE / MISSING / orphan / malformed
tropis report [<id>] [--format md|json]                        # traceability map of rules, units, ingresses, and tag locations
tropis hash <id>                                               # compute semantic, glossary, and unit hashes
tropis validate <id>                                           # human validation: status, hashes, rev
tropis reject <id> --reason <text>                             # reopen to draft and record an open comment
tropis ack <id|unit> --file <path>                             # rewrite stale tag hashes after reviewing code
tropis sync [--check] [--format md|json]                       # reopen stale validated rules/decisions (--check is read-only)
tropis new rule|ingress|decision ...                           # scaffold a new YAML document (--status draft|extracted for rules)
tropis inbox list|show|open|reply|resolve|wontfix ...
tropis comment list|add|reply|resolve ...
tropis skill [--install] [--path dir] [--force]                # print or install the embedded coding-agent skill
tropis lsp                                                     # stdio JSON-RPC 2.0 language server for verification tags
tropis serve [--addr 127.0.0.1:8080] [--token <secret>]        # embedded review Web UI and JSON API
tropis pages [--out dir]                                       # export read-only static site for GitHub/GitLab Pages
tropis upgrade [--check] [--version tag] [--force] [--format]  # self-update from GitHub Releases (HTTPS + SHA-256)
tropis version [--format md|json]                              # print current version (also --version)
```

---

## Normative writing style (ASD-STE100)

Specifications in this repository follow the concepts of [ASD-STE100](https://www.asd-ste100.org/) Simplified Technical English (short sentences, active voice, simple tenses, consistent domain glossary terms, no `shall`/`should` or Latin abbreviations — see `MDL-TEXT-001` and `ADR-0006`). This is a writing guideline embedded in `tropis skill` and reviewed by humans, not a hard mechanical linter in `tropis check`.

## Inspirations

- [Doorstop](https://github.com/doorstop-dev/doorstop): one YAML file per requirement, reviewed fingerprints, and suspect links.
- StrictDoc, Sphinx-Needs, and OpenFastTrace: structured textual requirements and traceability.
- GitHub Spec Kit and OpenSpec: specification-driven workflows for coding agents.
- [ASD-STE100](https://www.asd-ste100.org/): Simplified Technical English for unambiguous technical prose.

## License

`tropis` is licensed under the [MIT License](LICENSE). Third-party software notices and embedded asset attributions are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
