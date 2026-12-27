# Third-Party Notices

`tropis` embeds third-party frontend libraries in its single binary and links Go modules listed in
[`go.mod`](go.mod). Their licenses and attributions are listed below.

---

## Embedded Frontend Assets (`internal/web/assets/`)

### Mermaid (v13.0.0)

- **File:** `internal/web/assets/mermaid.min.js`
- **Source:** https://github.com/mermaid-js/mermaid
- **License:** MIT License
- **Copyright:** Copyright (c) 2014 - 2026 Knut Sveidqvist and Mermaid contributors
- **Bundled notices:** Full third-party notices for components bundled inside Mermaid
  (`d3-sankey`, `d3-array`, `d3-interpolate`, `d3-color`, `d3-format`, `venn.js`, `fmin`,
  `rough`, `@braintree/sanitize-url`, `mermaid-ascii`) are preserved verbatim in the leading
  comment block of `internal/web/assets/mermaid.min.js`.

### DOMPurify (v3.5.2)

- **File:** `internal/web/assets/purify.min.js`
- **Source:** https://github.com/cure53/DOMPurify
- **License:** Dual-licensed under the Apache License 2.0 and Mozilla Public License 2.0
  (used by `tropis` under the Apache License 2.0)
- **Copyright:** Copyright (c) Cure53 and other contributors
- **License text:** https://github.com/cure53/DOMPurify/blob/3.5.2/LICENSE

---

## Go Module Dependencies (`go.mod`)

| Module | Version | License | Source |
| --- | --- | --- | --- |
| `github.com/google/uuid` | `v1.6.0` | BSD-3-Clause | https://github.com/google/uuid |
| `github.com/santhosh-tekuri/jsonschema/v6` | `v6.0.3` | Apache-2.0 | https://github.com/santhosh-tekuri/jsonschema |
| `github.com/spf13/cobra` | `v1.10.2` | Apache-2.0 | https://github.com/spf13/cobra |
| `github.com/spf13/pflag` | `v1.0.9` | BSD-3-Clause | https://github.com/spf13/pflag |
| `github.com/inconshreveable/mousetrap` | `v1.1.0` | Apache-2.0 | https://github.com/inconshreveable/mousetrap |
| `golang.org/x/text` | `v0.45.0` | BSD-3-Clause | https://cs.opensource.google/go/x/text |
| `gopkg.in/yaml.v3` | `v3.0.1` | MIT and Apache-2.0 | https://github.com/go-yaml/yaml |
