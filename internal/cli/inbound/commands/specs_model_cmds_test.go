package commands_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// --- CLI-CHK-001 ---

// @integration(CLI-CHK-001.S2#9ae849f0)
func TestCheckSchemaErrorMissingScenarioThen(t *testing.T) {
	r := newMiniRepo(t)
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", `id: SHR-ACL-001
domain: sharing
title: Only the owner creates a share
status: draft
rev: 1
statement: Only the document owner creates a share for a recipient.
terms:
  - Share
invariants:
  - id: SHR-ACL-001.I1
    text: A share always has one owner.
scenarios:
  - id: SHR-ACL-001.S1
    given: A document owned by Alice.
    when: Alice creates a share for Bob.
errors:
  - id: SHR-ACL-001.E1
    when: The caller is not the owner.
    response: The system returns a permission error.
`)

	code, out, errw := r.run("check")
	if code != 1 {
		t.Fatalf("check exit = %d, want 1 (out=%s stderr=%s)", code, out, errw)
	}
	var rep struct {
		OK       bool `json:"ok"`
		Findings []struct {
			File    string `json:"file"`
			Field   string `json:"field"`
			Message string `json:"message"`
		} `json:"findings"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("invalid json: %v (%s)", err, out)
	}
	if rep.OK || len(rep.Findings) == 0 {
		t.Fatalf("expected schema findings, got %s", out)
	}
	found := false
	for _, f := range rep.Findings {
		if strings.Contains(f.File, "SHR-ACL-001.yaml") && (strings.Contains(f.Field, "scenarios") || strings.Contains(f.Message, "then")) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected finding referencing SHR-ACL-001.yaml and missing then, got %+v", rep.Findings)
	}
}

// @integration(CLI-CHK-001.S3#39cf9e83)
func TestCheckGlossaryTermNotInDomainGlossary(t *testing.T) {
	r := newMiniRepo(t)
	content := r.readRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml")
	content = strings.Replace(content, "  - Recipient\n", "  - Recipient\n  - UnknownConcept\n", 1)
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", content)

	code, out, errw := r.run("check")
	if code != 1 {
		t.Fatalf("check exit = %d, want 1 (out=%s stderr=%s)", code, out, errw)
	}
	if !strings.Contains(out, "SHR-ACL-001") || !strings.Contains(out, "UnknownConcept") {
		t.Fatalf("expected glossary error naming rule and term, got %s", out)
	}
}

// @integration(CLI-CHK-001.S4#8d9d968c)
func TestCheckFormatMarkdownWithErrors(t *testing.T) {
	r := newMiniRepo(t)
	content := r.readRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml")
	content = strings.Replace(content, "  - Recipient\n", "  - MissingTerm\n", 1)
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", content)

	code, out, errw := r.run("check", "--format", "md")
	if code != 1 {
		t.Fatalf("check --format md exit = %d, want 1 (stderr=%s)", code, errw)
	}
	if !strings.Contains(out, "SHR-ACL-001.yaml") || !strings.Contains(out, "MissingTerm") || !strings.Contains(out, "- ") {
		t.Fatalf("expected readable markdown list with file and message, got:\n%s", out)
	}
}

// @integration(CLI-CHK-001.S5#1fe47ea8)
func TestCheckStaleGlossaryHashFails(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001")

	// Modify glossary definition so validated rule's glossary_hash is stale.
	g := r.readRel(t, "docs/specs/domains/sharing/glossary.yaml")
	g = strings.Replace(g, "A permission grant that lets a recipient read a document.", "A signed permission grant that lets a recipient read a document.", 1)
	r.writeRel(t, "docs/specs/domains/sharing/glossary.yaml", g)

	code, out, errw := r.run("check")
	if code != 1 {
		t.Fatalf("check exit = %d, want 1 (out=%s stderr=%s)", code, out, errw)
	}
	if !strings.Contains(out, "SHR-ACL-001") || !strings.Contains(strings.ToLower(out), "glossary") {
		t.Fatalf("expected glossary hash error naming SHR-ACL-001, got %s", out)
	}
}

// @integration(CLI-CHK-001.E1#e11db7e3)
func TestCheckMissingConfigOrSchemaExitsOne(t *testing.T) {
	t.Run("missing config", func(t *testing.T) {
		empty := t.TempDir()
		run := newCLIAt(t, empty)
		code, out, errw := run("check")
		if code != 1 || out != "" || errw == "" {
			t.Fatalf("missing config check: exit=%d out=%q stderr=%q", code, out, errw)
		}
	})

	t.Run("missing schema", func(t *testing.T) {
		r := newMiniRepo(t)
		if err := os.Remove(r.path("docs/specs/schema/rule.json")); err != nil {
			t.Fatal(err)
		}
		code, out, errw := r.run("check")
		if code != 1 || out != "" || errw == "" {
			t.Fatalf("missing schema check: exit=%d out=%q stderr=%q", code, out, errw)
		}
	})
}

// @integration(CLI-CHK-001.E2#4020054b)
func TestCheckInvalidYAMLReportsFileAndParseError(t *testing.T) {
	r := newMiniRepo(t)
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", "id: SHR-ACL-001\ntitle: [unterminated\n")

	code, out, errw := r.run("check")
	if code != 1 {
		t.Fatalf("invalid yaml check exit = %d, want 1 (out=%s stderr=%s)", code, out, errw)
	}
	combined := out + errw
	if !strings.Contains(combined, "SHR-ACL-001.yaml") {
		t.Fatalf("expected file name in error output, got out=%q stderr=%q", out, errw)
	}
}

// @integration(CLI-CHK-001.E3#2591e40b)
func TestCheckValidatedRuleMissingGlossaryHashExitsOne(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001")

	// Remove glossary_hash line from validated rule.
	lines := strings.Split(r.readRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml"), "\n")
	var kept []string
	for _, l := range lines {
		if strings.HasPrefix(l, "glossary_hash:") {
			continue
		}
		kept = append(kept, l)
	}
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", strings.Join(kept, "\n"))

	code, out, errw := r.run("check")
	if code != 1 {
		t.Fatalf("check missing glossary_hash exit = %d, want 1 (out=%s stderr=%s)", code, out, errw)
	}
	if !strings.Contains(out, "SHR-ACL-001") {
		t.Fatalf("expected SHR-ACL-001 in check report, got %s", out)
	}
}

// @integration(MDL-TERM-001.S4#5b2cf998, MDL-TERM-001.S5#602f7ce5)
func TestCheckGlossaryTermWarningsJSONAndMarkdown(t *testing.T) {
	r := newMiniRepo(t)
	r.writeRel(t, "docs/specs/domains/sharing/glossary.yaml", `domain: sharing
terms:
  - term: Share
    definition: A permission grant that lets a recipient read a document.
    not: [Public link]
  - term: Recipient
    definition: A user who receives access through a share.
  - term: AuditLog
    definition: A record of sharing changes.
`)
	// Rule mentions Recipient in its text without listing it in terms (UNDECLARED_TERM),
	// and lists AuditLog in terms without mentioning it in its text (UNUSED_TERM).
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", `id: SHR-ACL-001
domain: sharing
title: Only the owner creates a share
status: draft
rev: 1
statement: Only the document owner creates a share for a recipient.
terms:
  - Share
  - AuditLog
invariants:
  - id: SHR-ACL-001.I1
    text: A share always has one owner and one recipient.
scenarios:
  - id: SHR-ACL-001.S1
    given: A document owned by Alice.
    when: Alice creates a share for Bob.
    then: Bob can read the document.
errors:
  - id: SHR-ACL-001.E1
    when: The caller is not the document owner.
    response: The system returns a permission error.
`)

	// JSON output: check succeeds (exit 0) and exposes both warnings.
	code, out, errw := r.run("check", "--format", "json")
	if code != 0 {
		t.Fatalf("check --format json exit = %d, want 0 (out=%s stderr=%s)", code, out, errw)
	}
	var rep struct {
		OK       bool `json:"ok"`
		Findings []struct {
			Code string `json:"code"`
		} `json:"findings"`
		Warnings []struct {
			File    string `json:"file"`
			Field   string `json:"field"`
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("invalid json: %v (%s)", err, out)
	}
	if !rep.OK || len(rep.Findings) != 0 {
		t.Fatalf("expected ok=true with no findings, got %s", out)
	}
	var foundUndeclared, foundUnused bool
	for _, w := range rep.Warnings {
		if w.Code == "UNDECLARED_TERM" && w.Field == "terms" &&
			strings.Contains(w.File, "SHR-ACL-001.yaml") &&
			strings.Contains(w.Message, "SHR-ACL-001") && strings.Contains(w.Message, "Recipient") {
			foundUndeclared = true
		}
		if w.Code == "UNUSED_TERM" && w.Field == "terms" &&
			strings.Contains(w.File, "SHR-ACL-001.yaml") &&
			strings.Contains(w.Message, "SHR-ACL-001") && strings.Contains(w.Message, "AuditLog") {
			foundUnused = true
		}
	}
	if !foundUndeclared || !foundUnused {
		t.Fatalf("expected UNDECLARED_TERM (Recipient) and UNUSED_TERM (AuditLog) in warnings, got %+v", rep.Warnings)
	}

	// Markdown output: check succeeds (exit 0) and renders both warnings under ## Warnings.
	code, mdOut, errw := r.run("check", "--format", "md")
	if code != 0 {
		t.Fatalf("check --format md exit = %d, want 0 (out=%s stderr=%s)", code, mdOut, errw)
	}
	for _, want := range []string{
		"## Warnings",
		"UNDECLARED_TERM",
		"Recipient",
		"UNUSED_TERM",
		"AuditLog",
		"SHR-ACL-001.yaml",
	} {
		if !strings.Contains(mdOut, want) {
			t.Fatalf("check --format md output missing %q:\n%s", want, mdOut)
		}
	}
}

// --- CLI-DESC-001 ---

// @integration(CLI-DESC-001.S4#8d46438e)
func TestDescribeDecisionAndIngressMarkdown(t *testing.T) {
	r := newMiniRepo(t)

	code, out, errw := r.run("describe", "ADR-0001")
	if code != 0 || errw != "" {
		t.Fatalf("describe ADR-0001 exit=%d stderr=%q", code, errw)
	}
	for _, want := range []string{"# ADR-0001", "Store shares as explicit grants", "## Context", "## Decision", "## Consequences"} {
		if !strings.Contains(out, want) {
			t.Fatalf("describe ADR-0001 missing %q:\n%s", want, out)
		}
	}

	code, out, errw = r.run("describe", "SHR-IN-001")
	if code != 0 || errw != "" {
		t.Fatalf("describe SHR-IN-001 exit=%d stderr=%q", code, errw)
	}
	for _, want := range []string{"# SHR-IN-001", "GET /shares", "SHR-ACL-001"} {
		if !strings.Contains(out, want) {
			t.Fatalf("describe SHR-IN-001 missing %q:\n%s", want, out)
		}
	}
}

// @integration(CLI-DESC-001.E2#e80949f4)
func TestDescribeInvalidYAMLNamesFile(t *testing.T) {
	r := newMiniRepo(t)
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", "id: [\nbroken")

	code, out, errw := r.run("describe", "SHR-ACL-001")
	if code != 1 || out != "" {
		t.Fatalf("describe invalid yaml: exit=%d out=%q stderr=%q", code, out, errw)
	}
	if !strings.Contains(errw, "SHR-ACL-001.yaml") {
		t.Fatalf("expected file name in stderr, got %q", errw)
	}
}

// --- CLI-HASH-001 ---

// @integration(CLI-HASH-001.S2#51e9518c)
func TestHashDecisionRecordHasEmptyUnits(t *testing.T) {
	r := newMiniRepo(t)

	code, out, errw := r.run("hash", "ADR-0001")
	if code != 0 || errw != "" {
		t.Fatalf("hash ADR-0001 exit=%d stderr=%q", code, errw)
	}
	var got struct {
		ID    string            `json:"id"`
		Kind  string            `json:"kind"`
		Hash  string            `json:"hash"`
		Units map[string]string `json:"units"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid json: %v (%s)", err, out)
	}
	if got.ID != "ADR-0001" || len(got.Hash) != 8 || len(got.Units) != 0 {
		t.Fatalf("unexpected decision hash output: %s", out)
	}
}

// @integration(CLI-HASH-001.S3#c282caa8)
func TestHashOutputProducesValidVerificationTags(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	code, ruleHashOut, errw := r.run("hash", "SHR-ACL-001")
	if code != 0 {
		t.Fatalf("hash rule exit=%d stderr=%s", code, errw)
	}
	var rh struct {
		Hash  string            `json:"hash"`
		Units map[string]string `json:"units"`
	}
	if err := json.Unmarshal([]byte(ruleHashOut), &rh); err != nil {
		t.Fatal(err)
	}
	code, ingHashOut, errw := r.run("hash", "SHR-IN-001")
	if code != 0 {
		t.Fatalf("hash ingress exit=%d stderr=%s", code, errw)
	}
	var ih struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal([]byte(ingHashOut), &ih); err != nil {
		t.Fatal(err)
	}

	// Write code and tests using exact hashes from tropis hash.
	r.writeRel(t, "pkg/share.go", "// @implements(SHR-ACL-001#"+rh.Hash+", SHR-IN-001#"+ih.Hash+")\npackage share\n")
	r.writeRel(t, "pkg/share_test.go", "// @test(SHR-ACL-001.S1#"+rh.Units["S1"]+", SHR-ACL-001.S2#"+rh.Units["S2"]+", SHR-ACL-001.E1#"+rh.Units["E1"]+")\npackage share\n")

	code, out, errw := r.run("verify")
	if code != 0 {
		t.Fatalf("verify with hashes from tropis hash failed: exit=%d out=%s stderr=%s", code, out, errw)
	}
	if !strings.Contains(out, `"ok":true`) {
		t.Fatalf("expected verify ok:true, got %s", out)
	}
}

// @integration(CLI-HASH-001.S4#ef0d7dbf)
func TestHashDoesNotModifyFileOrMtime(t *testing.T) {
	r := newMiniRepo(t)
	rulePath := r.path("docs/specs/domains/sharing/rules/SHR-ACL-001.yaml")
	past := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(rulePath, past, past); err != nil {
		t.Fatal(err)
	}
	beforeContent, err := os.ReadFile(rulePath)
	if err != nil {
		t.Fatal(err)
	}
	beforeInfo, err := os.Stat(rulePath)
	if err != nil {
		t.Fatal(err)
	}

	code, _, errw := r.run("hash", "SHR-ACL-001")
	if code != 0 {
		t.Fatalf("hash exit=%d stderr=%s", code, errw)
	}
	afterContent, err := os.ReadFile(rulePath)
	if err != nil {
		t.Fatal(err)
	}
	afterInfo, err := os.Stat(rulePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(beforeContent) != string(afterContent) {
		t.Fatal("hash changed rule file content")
	}
	if !beforeInfo.ModTime().Equal(afterInfo.ModTime()) {
		t.Fatalf("hash changed mtime: before=%v after=%v", beforeInfo.ModTime(), afterInfo.ModTime())
	}
}

// @integration(CLI-HASH-001.E1#68700671)
func TestHashUnknownIdentifierExitsOne(t *testing.T) {
	r := newMiniRepo(t)
	code, out, errw := r.run("hash", "NOPE-999")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("hash unknown: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// @integration(CLI-HASH-001.E2#914079cd)
func TestHashInvalidYAMLNamesFile(t *testing.T) {
	r := newMiniRepo(t)
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", "id: [\ninvalid")

	code, out, errw := r.run("hash", "SHR-ACL-001")
	if code != 1 || out != "" || !strings.Contains(errw, "SHR-ACL-001.yaml") {
		t.Fatalf("hash invalid yaml: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// --- CLI-RDY-001 ---

// @integration(CLI-RDY-001.S1#e973f87b)
func TestReadySucceedsWhenAllConditionsHold(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	code, out, errw := r.run("ready")
	if code != 0 || errw != "" {
		t.Fatalf("ready exit=%d out=%s stderr=%q", code, out, errw)
	}
	var rep struct {
		Ready   bool `json:"ready"`
		Reasons []struct {
			Code string `json:"code"`
		} `json:"reasons"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("invalid json: %v (%s)", err, out)
	}
	if !rep.Ready || len(rep.Reasons) != 0 {
		t.Fatalf("expected ready=true and no reasons, got %s", out)
	}
}

// @integration(CLI-RDY-001.S2#78b49d81)
func TestReadyFailsOnDraftRule(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "ADR-0001")

	code, out, errw := r.run("ready")
	if code != 1 || errw != "" {
		t.Fatalf("ready with draft rule: exit=%d out=%s stderr=%q", code, out, errw)
	}
	if !strings.Contains(out, `"ready":false`) || !strings.Contains(out, "SHR-ACL-001") {
		t.Fatalf("expected draft rule reason naming SHR-ACL-001, got %s", out)
	}
}

// @integration(CLI-RDY-001.S3#40e7e6bc)
func TestReadyFailsOnStaleValidatedHash(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	content := r.readRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml")
	content = strings.Replace(content, "Only the document owner creates a share for a recipient.", "Only the verified document owner creates a share for a recipient.", 1)
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", content)

	code, out, errw := r.run("ready")
	if code != 1 || errw != "" {
		t.Fatalf("ready with stale rule: exit=%d out=%s stderr=%q", code, out, errw)
	}
	if !strings.Contains(out, `"ready":false`) || !strings.Contains(out, "SHR-ACL-001") || !strings.Contains(strings.ToLower(out), "stale") {
		t.Fatalf("expected stale reason for SHR-ACL-001, got %s", out)
	}
}

// @integration(CLI-RDY-001.S4#fa745cc2)
func TestReadyFailsOnOpenBlockingInboxItem(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	code, inbOut, errw := r.run("inbox", "open", "--kind", "question", "--title", "Blocking question", "--target", "SHR-ACL-001", "--blocking")
	if code != 0 {
		t.Fatalf("inbox open exit=%d stderr=%s", code, errw)
	}
	var item struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(inbOut), &item); err != nil {
		t.Fatal(err)
	}

	code, out, errw := r.run("ready")
	if code != 1 || errw != "" {
		t.Fatalf("ready with blocking inbox: exit=%d out=%s stderr=%q", code, out, errw)
	}
	if !strings.Contains(out, item.ID) || !strings.Contains(out, "SHR-ACL-001") {
		t.Fatalf("expected blocking inbox item and target in ready report, got %s", out)
	}
}

// @integration(CLI-RDY-001.S5#17833431)
func TestReadyByRuleIDChecksTransitiveDependsOn(t *testing.T) {
	r := newMiniRepo(t)
	// SHR-ACL-002 (draft) is depended on by SHR-ACL-001 (validated).
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-002.yaml", `id: SHR-ACL-002
domain: sharing
title: Document ownership exists
status: draft
rev: 1
statement: Every document has one owner.
terms:
  - Share
invariants:
  - id: SHR-ACL-002.I1
    text: Owner is non-empty.
scenarios:
  - id: SHR-ACL-002.S1
    given: A new document.
    when: A user creates it.
    then: The user is its owner.
errors:
  - id: SHR-ACL-002.E1
    when: No user is authenticated.
    response: Creation fails.
`)
	content := r.readRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml")
	content += "links:\n  - type: depends_on\n    target: SHR-ACL-002\n"
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", content)
	r.validateAll(t, "SHR-ACL-001")

	code, out, errw := r.run("ready", "SHR-ACL-001")
	if code != 1 || errw != "" {
		t.Fatalf("ready SHR-ACL-001 with draft dependency: exit=%d out=%s stderr=%q", code, out, errw)
	}
	if !strings.Contains(out, `"ready":false`) || !strings.Contains(out, "SHR-ACL-002") {
		t.Fatalf("expected draft dependency SHR-ACL-002 in ready report, got %s", out)
	}
}

// @integration(CLI-RDY-001.S6#089d50da)
func TestReadySucceedsDespiteMissingVerifyTags(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	// Confirm verify reports MISSING test tags.
	vCode, vOut, _ := r.run("verify")
	if vCode != 1 || !strings.Contains(vOut, `"MISSING"`) {
		t.Fatalf("expected verify to report MISSING tags, got exit=%d out=%s", vCode, vOut)
	}

	// ready does not run verify and exits 0.
	code, out, errw := r.run("ready")
	if code != 0 || errw != "" || !strings.Contains(out, `"ready":true`) {
		t.Fatalf("ready should succeed despite missing tags: exit=%d out=%s stderr=%q", code, out, errw)
	}
}

// @integration(CLI-RDY-001.E1#6ac450c7)
func TestReadyMissingConfigExitsOne(t *testing.T) {
	empty := t.TempDir()
	run := newCLIAt(t, empty)
	code, out, errw := run("ready")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("ready missing config: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// @integration(CLI-RDY-001.E2#1ce1b8f3)
func TestReadyUnknownIdentifierExitsOne(t *testing.T) {
	r := newMiniRepo(t)
	code, out, errw := r.run("ready", "SHR-NOPE-999")
	if code != 1 || out != "" || !strings.Contains(errw, "SHR-NOPE-999") {
		t.Fatalf("ready unknown id: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// --- CLI-REP-001 ---

// @integration(CLI-REP-001.E1#c6810d36)
func TestReportMissingConfigExitsOne(t *testing.T) {
	empty := t.TempDir()
	run := newCLIAt(t, empty)
	code, out, errw := run("report")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("report missing config: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// --- CLI-NEW-001 ---

// @integration(CLI-NEW-001.S1#9dd7ae68)
func TestNewRuleAssignsNextNumberDraftRevOne(t *testing.T) {
	r := newMiniRepo(t)
	code, out, errw := r.run("new", "rule", "--domain", "sharing", "--area", "ACL", "--title", "Example")
	if code != 0 || errw != "" {
		t.Fatalf("new rule exit=%d stderr=%q", code, errw)
	}
	var created struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(out), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != "SHR-ACL-002" || !strings.HasSuffix(created.Path, "domains/sharing/rules/SHR-ACL-002.yaml") {
		t.Fatalf("unexpected created rule: %+v", created)
	}
	content := r.readRel(t, created.Path)
	if !strings.Contains(content, "status: draft") || !strings.Contains(content, "rev: 1") {
		t.Fatalf("expected status: draft and rev: 1 in skeleton:\n%s", content)
	}
}

// @integration(CLI-NEW-001.S2#0f09d616)
func TestNewIngressAssignsNextNumberWithOperationAndActor(t *testing.T) {
	r := newMiniRepo(t)
	code, out, errw := r.run("new", "ingress", "--domain", "sharing", "--kind", "http", "--operation", "POST /shares", "--actor", "owner")
	if code != 0 || errw != "" {
		t.Fatalf("new ingress exit=%d stderr=%q", code, errw)
	}
	var created struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(out), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != "SHR-IN-002" || !strings.HasSuffix(created.Path, "domains/sharing/ingress/SHR-IN-002.yaml") {
		t.Fatalf("unexpected created ingress: %+v", created)
	}
	content := r.readRel(t, created.Path)
	if !strings.Contains(content, "POST /shares") || !strings.Contains(content, "actor: owner") {
		t.Fatalf("expected operation and actor in ingress skeleton:\n%s", content)
	}
}

// @integration(CLI-NEW-001.S3#a17e6275)
func TestNewDecisionTDRIncrementsIndependently(t *testing.T) {
	r := newMiniRepo(t)
	r.writeRel(t, "docs/specs/decisions/TDR-0001.yaml", `id: TDR-0001
kind: tdr
title: Use PostgreSQL
status: proposed
date: "2026-12-21"
rev: 1
context: Need relational storage.
decision: Use PostgreSQL for share records.
consequences: Requires database migrations.
`)

	code, out, errw := r.run("new", "decision", "--kind", "tdr", "--title", "Choice")
	if code != 0 || errw != "" {
		t.Fatalf("new decision exit=%d stderr=%q", code, errw)
	}
	var created struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(out), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != "TDR-0002" || !strings.HasSuffix(created.Path, "decisions/TDR-0002.yaml") {
		t.Fatalf("unexpected created decision: %+v", created)
	}
	content := r.readRel(t, created.Path)
	if !strings.Contains(content, "kind: tdr") || !strings.Contains(content, "status: proposed") {
		t.Fatalf("expected kind: tdr and status: proposed:\n%s", content)
	}
}

// @integration(CLI-NEW-001.S4#7d5e24cc)
func TestNewRuleDoesNotReuseDeprecatedRuleID(t *testing.T) {
	r := newMiniRepo(t)
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-003.yaml", `id: SHR-ACL-003
domain: sharing
title: Deprecated share rule
status: deprecated
rev: 1
statement: Old rule kept for history.
terms:
  - Share
invariants:
  - id: SHR-ACL-003.I1
    text: Historical invariant.
scenarios:
  - id: SHR-ACL-003.S1
    given: An old share.
    when: Checked.
    then: Ignored.
errors:
  - id: SHR-ACL-003.E1
    when: Unused.
    response: None.
`)

	code, out, errw := r.run("new", "rule", "--domain", "sharing", "--area", "ACL", "--title", "Next rule")
	if code != 0 || errw != "" {
		t.Fatalf("new rule exit=%d stderr=%q", code, errw)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != "SHR-ACL-004" {
		t.Fatalf("id = %q, want SHR-ACL-004", created.ID)
	}
}

// @integration(CLI-NEW-001.E1#3115d24d)
func TestNewUnknownDomainOrKindExitsOneWithValidValues(t *testing.T) {
	r := newMiniRepo(t)

	code, out, errw := r.run("new", "rule", "--domain", "missing", "--title", "Example")
	if code != 1 || out != "" || !strings.Contains(errw, "sharing") {
		t.Fatalf("unknown domain: exit=%d out=%q stderr=%q", code, out, errw)
	}

	code, out, errw = r.run("new", "decision", "--kind", "rfc", "--title", "Example")
	if code != 1 || out != "" || !strings.Contains(errw, "adr") || !strings.Contains(errw, "tdr") {
		t.Fatalf("unknown decision kind: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// @integration(CLI-NEW-001.E2#6dbb7730)
func TestNewMissingRequiredFlagsExitsTwo(t *testing.T) {
	r := newMiniRepo(t)

	cases := [][]string{
		{"new", "rule", "--domain", "sharing"},
		{"new", "rule", "--title", "Missing domain"},
		{"new", "decision", "--title", "Missing kind"},
		{"new", "ingress", "--domain", "sharing", "--operation", "GET /x", "--actor", "user"},
	}
	for _, args := range cases {
		code, out, errw := r.run(args...)
		if code != 2 || out != "" || errw == "" {
			t.Fatalf("args %v: exit=%d out=%q stderr=%q, want exit 2", args, code, out, errw)
		}
	}
}

// @integration(CLI-NEW-001.E3#61922880)
func TestNewRefusesOverwriteWhenTargetFileExists(t *testing.T) {
	r := newMiniRepo(t)
	// Place a valid YAML file at SHR-ACL-002.yaml whose internal id belongs to
	// a different area so highest SHR-ACL-* id is 001 and next is SHR-ACL-002.
	sentinel := `id: SHR-GEN-001
domain: sharing
title: Existing file at colliding path
status: draft
rev: 1
statement: Sentinel content must not be overwritten.
terms:
  - Share
invariants:
  - id: SHR-GEN-001.I1
    text: Preserved.
scenarios:
  - id: SHR-GEN-001.S1
    given: Existing file.
    when: New rule targets same path.
    then: Original content stays.
errors:
  - id: SHR-GEN-001.E1
    when: Collision.
    response: Error.
`
	colliding := "docs/specs/domains/sharing/rules/SHR-ACL-002.yaml"
	r.writeRel(t, colliding, sentinel)

	code, out, errw := r.run("new", "rule", "--domain", "sharing", "--area", "ACL", "--title", "Colliding")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("existing file collision: exit=%d out=%q stderr=%q", code, out, errw)
	}
	if got := r.readRel(t, colliding); got != sentinel {
		t.Fatalf("existing file was overwritten:\n%s", got)
	}
}

// --- CLI-VAL-001 ---

// @integration(CLI-VAL-001.S2#c1c38822)
func TestValidateProposedDecisionRecordBecomesAccepted(t *testing.T) {
	r := newMiniRepo(t)
	code, hOut, errw := r.run("hash", "ADR-0001")
	if code != 0 {
		t.Fatalf("hash ADR-0001 exit=%d stderr=%s", code, errw)
	}
	var hv struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal([]byte(hOut), &hv); err != nil {
		t.Fatal(err)
	}

	code, out, errw := r.run("validate", "ADR-0001")
	if code != 0 || errw != "" {
		t.Fatalf("validate ADR-0001 exit=%d stderr=%q", code, errw)
	}
	var res struct {
		Status        string `json:"status"`
		ValidatedHash string `json:"validated_hash"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Status != "accepted" || res.ValidatedHash != hv.Hash {
		t.Fatalf("unexpected validate decision result: %s (want accepted and hash %s)", out, hv.Hash)
	}
}

// @integration(CLI-VAL-001.S3#2a70abca)
func TestRejectValidatedRuleClearsHashesAndCreatesHumanComment(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001")

	code, out, errw := r.run("reject", "SHR-ACL-001", "--reason", "Clarify owner revocation.")
	if code != 0 || errw != "" {
		t.Fatalf("reject exit=%d stderr=%q", code, errw)
	}
	if !strings.Contains(out, `"status":"draft"`) {
		t.Fatalf("expected draft status after reject: %s", out)
	}
	content := r.readRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml")
	if strings.Contains(content, "validated_hash:") || strings.Contains(content, "glossary_hash:") {
		t.Fatalf("expected validated_hash and glossary_hash removed:\n%s", content)
	}

	code, cOut, errw := r.run("comment", "list", "--target", "SHR-ACL-001", "--status", "open")
	if code != 0 {
		t.Fatalf("comment list exit=%d stderr=%s", code, errw)
	}
	var comments []struct {
		Author string `json:"author"`
		Status string `json:"status"`
		Text   string `json:"text"`
	}
	if err := json.Unmarshal([]byte(cOut), &comments); err != nil {
		t.Fatal(err)
	}
	if len(comments) != 1 || comments[0].Author != "human" || comments[0].Status != "open" || !strings.Contains(comments[0].Text, "Clarify owner revocation.") {
		t.Fatalf("expected open human comment with rejection reason, got %s", cOut)
	}
}

// @integration(CLI-VAL-001.E1#a2fcb166)
func TestRejectEmptyOrMissingReasonExitsTwoWithoutChange(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001")
	ruleRel := "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml"
	before := r.readRel(t, ruleRel)

	for _, args := range [][]string{
		{"reject", "SHR-ACL-001"},
		{"reject", "SHR-ACL-001", "--reason", ""},
		{"reject", "SHR-ACL-001", "--reason", "   "},
	} {
		code, out, errw := r.run(args...)
		if code != 2 || out != "" || errw == "" {
			t.Fatalf("args %v: exit=%d out=%q stderr=%q, want exit 2", args, code, out, errw)
		}
		if got := r.readRel(t, ruleRel); got != before {
			t.Fatalf("rule file modified after failed reject %v", args)
		}
	}
}

// @integration(CLI-VAL-001.E2#f455b945)
func TestValidateAndRejectUnknownIdentifierExitsOne(t *testing.T) {
	r := newMiniRepo(t)
	ruleRel := "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml"
	before := r.readRel(t, ruleRel)

	code, out, errw := r.run("validate", "SHR-NOPE-999")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("validate unknown: exit=%d out=%q stderr=%q", code, out, errw)
	}
	code, out, errw = r.run("reject", "SHR-NOPE-999", "--reason", "No such rule.")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("reject unknown: exit=%d out=%q stderr=%q", code, out, errw)
	}
	if got := r.readRel(t, ruleRel); got != before {
		t.Fatal("existing rule file modified after unknown id validate/reject")
	}
	// Ensure no comment files were created for unknown id.
	entries, err := os.ReadDir(filepath.Join(r.root, "docs", "specs", "comments"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("unexpected comment files created: %d", len(entries))
	}
}
