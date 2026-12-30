package commands_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDescribeDomainAndGlossary(t *testing.T) {
	r := newMiniRepo(t)

	code, out, errw := r.run("describe", "sharing")
	if code != 0 || errw != "" {
		t.Fatalf("describe domain exit=%d stderr=%q", code, errw)
	}
	for _, want := range []string{
		"# sharing — Document sharing",
		"- Kind: domain",
		"- File: `docs/specs/domains/sharing/domain.yaml`",
		"## Description",
		"## Glossary",
		"**Share**",
		"**Recipient**",
		"(not: Public link)",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("describe domain missing %q:\n%s", want, out)
		}
	}

	code, out, errw = r.run("glossary", "sharing", "--format", "md")
	if code != 0 || errw != "" {
		t.Fatalf("glossary domain exit=%d stderr=%q", code, errw)
	}
	for _, want := range []string{"# sharing — Document sharing", "Glossary file: `docs/specs/domains/sharing/glossary.yaml`", "**Share**", "**Recipient**"} {
		if !strings.Contains(out, want) {
			t.Fatalf("glossary domain missing %q:\n%s", want, out)
		}
	}

	code, out, errw = r.run("glossary")
	if code != 0 || errw != "" {
		t.Fatalf("glossary all exit=%d stderr=%q", code, errw)
	}
	var views []struct {
		Domain string `json:"domain"`
		Terms  []struct {
			Term string `json:"term"`
		} `json:"terms"`
	}
	if err := json.Unmarshal([]byte(out), &views); err != nil {
		t.Fatalf("glossary json: %v (%s)", err, out)
	}
	if len(views) != 1 || views[0].Domain != "sharing" || len(views[0].Terms) != 2 {
		t.Fatalf("unexpected glossaries: %+v", views)
	}

	code, out, errw = r.run("glossary", "nope")
	if code != 1 || out != "" || !strings.Contains(errw, "nope") {
		t.Fatalf("glossary unknown: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

func TestDescribeInvariantVerifyAndFile(t *testing.T) {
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
    text: A share always has one owner and one recipient.
    verify: [property]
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

	code, out, errw := r.run("describe", "SHR-ACL-001")
	if code != 0 || errw != "" {
		t.Fatalf("describe exit=%d stderr=%q", code, errw)
	}
	for _, want := range []string{
		"- File: `docs/specs/domains/sharing/rules/SHR-ACL-001.yaml`",
		"`SHR-ACL-001.I1` A share always has one owner and one recipient. (verify: [property])",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("describe missing %q:\n%s", want, out)
		}
	}
}

func TestDescribeMultipleIDs(t *testing.T) {
	r := newMiniRepo(t)

	code, out, errw := r.run("describe", "SHR-ACL-001", "ADR-0001")
	if code != 0 || errw != "" {
		t.Fatalf("describe multiple exit=%d stderr=%q", code, errw)
	}
	if !strings.Contains(out, "# SHR-ACL-001") || !strings.Contains(out, "# ADR-0001") || !strings.Contains(out, "\n---\n") {
		t.Fatalf("unexpected multi describe output:\n%s", out)
	}

	code, out, errw = r.run("describe", "SHR-ACL-001", "ADR-0001", "--format", "json")
	if code != 0 || errw != "" {
		t.Fatalf("describe multiple json exit=%d stderr=%q", code, errw)
	}
	var docs []struct {
		ID   string `json:"id"`
		File string `json:"file"`
	}
	if err := json.Unmarshal([]byte(out), &docs); err != nil {
		t.Fatalf("describe multiple json: %v (%s)", err, out)
	}
	if len(docs) != 2 || docs[0].ID != "SHR-ACL-001" || docs[1].ID != "ADR-0001" || docs[0].File == "" {
		t.Fatalf("unexpected descriptions: %+v", docs)
	}

	code, out, errw = r.run("describe", "SHR-ACL-001", "UNKNOWN-999")
	if code != 1 || out != "" || !strings.Contains(errw, "UNKNOWN-999") {
		t.Fatalf("describe partial failure: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

func TestDescribeWithHashesIncludesUnitHashes(t *testing.T) {
	r := newMiniRepo(t)

	code, out, errw := r.run("describe", "SHR-ACL-001", "--with-hashes")
	if code != 0 || errw != "" {
		t.Fatalf("describe --with-hashes exit=%d stderr=%q", code, errw)
	}
	for _, want := range []string{"- Semantic hash: `", "- Glossary hash: `", "## Unit hashes", "- I1: `", "- S1: `"} {
		if !strings.Contains(out, want) {
			t.Fatalf("describe --with-hashes missing %q:\n%s", want, out)
		}
	}
}

func TestHashMultipleIDs(t *testing.T) {
	r := newMiniRepo(t)

	code, out, errw := r.run("hash", "SHR-ACL-001", "ADR-0001")
	if code != 0 || errw != "" {
		t.Fatalf("hash multiple exit=%d stderr=%q", code, errw)
	}
	var views []struct {
		ID   string `json:"id"`
		Kind string `json:"kind"`
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal([]byte(out), &views); err != nil {
		t.Fatalf("hash multiple json: %v (%s)", err, out)
	}
	if len(views) != 2 || views[0].ID != "SHR-ACL-001" || views[1].ID != "ADR-0001" || views[0].Hash == "" || views[1].Hash == "" {
		t.Fatalf("unexpected hashes: %+v", views)
	}

	code, out, errw = r.run("hash", "SHR-ACL-001", "ADR-0001", "--format", "md")
	if code != 0 || errw != "" {
		t.Fatalf("hash multiple md exit=%d stderr=%q", code, errw)
	}
	if !strings.Contains(out, "# SHR-ACL-001") || !strings.Contains(out, "# ADR-0001") || !strings.Contains(out, "\n---\n") {
		t.Fatalf("unexpected hash md output:\n%s", out)
	}
}

func TestListDocuments(t *testing.T) {
	r := newMiniRepo(t)

	code, out, errw := r.run("list")
	if code != 0 || errw != "" {
		t.Fatalf("list exit=%d stderr=%q", code, errw)
	}
	var items []struct {
		ID   string `json:"id"`
		Kind string `json:"kind"`
		File string `json:"file"`
	}
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("list json: %v (%s)", err, out)
	}
	seen := map[string]string{}
	for _, it := range items {
		seen[it.Kind+":"+it.ID] = it.File
	}
	for _, key := range []string{"rule:SHR-ACL-001", "ingress:SHR-IN-001", "decision:ADR-0001", "domain:sharing"} {
		if seen[key] == "" {
			t.Fatalf("list missing %s: %+v", key, items)
		}
	}

	code, out, errw = r.run("list", "--kind", "decision")
	if code != 0 || errw != "" {
		t.Fatalf("list decision exit=%d stderr=%q", code, errw)
	}
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("list decision json: %v", err)
	}
	if len(items) != 1 || items[0].ID != "ADR-0001" || items[0].Kind != "decision" {
		t.Fatalf("unexpected decision list: %+v", items)
	}

	code, out, errw = r.run("list", "--format", "md")
	if code != 0 || errw != "" {
		t.Fatalf("list md exit=%d stderr=%q", code, errw)
	}
	if !strings.Contains(out, "# Documents") || !strings.Contains(out, "`SHR-ACL-001` rule") || !strings.Contains(out, "`sharing` domain") {
		t.Fatalf("unexpected list markdown:\n%s", out)
	}

	code, out, errw = r.run("list", "--kind", "nope")
	if code != 2 || out != "" || errw == "" {
		t.Fatalf("list invalid kind: exit=%d out=%q stderr=%q", code, out, errw)
	}
}
