package commands_test

import (
	"os"
	"path/filepath"
	"testing"
)

// miniRepo creates a small, self-contained, schema-valid tropis repository in
// t.TempDir() using tropis init and a single "sharing" (SHR) domain.
type miniRepo struct {
	root string
	run  func(args ...string) (int, string, string)
}

func newMiniRepo(t *testing.T) *miniRepo {
	t.Helper()
	root := t.TempDir()
	run := newCLIAt(t, root)
	code, out, errw := run("init", root)
	if code != 0 {
		t.Fatalf("init mini repo failed: exit=%d out=%s stderr=%s", code, out, errw)
	}

	r := &miniRepo{root: root, run: run}
	r.writeRel(t, "docs/specs/domains/sharing/domain.yaml", `domain: sharing
prefix: SHR
title: Document sharing
description: Controls access to shared documents.
depends_on: []
`)
	r.writeRel(t, "docs/specs/domains/sharing/glossary.yaml", `domain: sharing
terms:
  - term: Share
    definition: A permission grant that lets a recipient read a document.
    not: [Public link]
  - term: Recipient
    definition: A user who receives access through a share.
`)
	r.writeRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml", `id: SHR-ACL-001
domain: sharing
title: Only the owner creates a share
status: draft
rev: 1
statement: Only the document owner creates a share for a recipient.
terms:
  - Share
  - Recipient
invariants:
  - id: SHR-ACL-001.I1
    text: A share always has one owner and one recipient.
scenarios:
  - id: SHR-ACL-001.S1
    given: A document owned by Alice.
    when: Alice creates a share for Bob.
    then: Bob can read the document.
  - id: SHR-ACL-001.S2
    given: A document owned by Alice.
    when: Charlie tries to create a share for Bob.
    then: The system rejects the request.
errors:
  - id: SHR-ACL-001.E1
    when: The caller is not the document owner.
    response: The system returns a permission error.
`)
	r.writeRel(t, "docs/specs/domains/sharing/ingress/SHR-IN-001.yaml", `id: SHR-IN-001
kind: http
operation: GET /shares
actor: member
rules:
  - SHR-ACL-001
authorization:
  - SHR-ACL-001
errors:
  - SHR-ACL-001.E1
`)
	r.writeRel(t, "docs/specs/decisions/ADR-0001.yaml", `id: ADR-0001
kind: adr
title: Store shares as explicit grants
status: proposed
date: "2026-12-21"
rev: 1
context: Sharing permissions must be auditable.
decision: Store each share as an explicit owner-recipient record.
consequences: Revocation deletes one record.
`)
	return r
}

func (r *miniRepo) path(rel string) string {
	return filepath.Join(r.root, filepath.FromSlash(rel))
}

func (r *miniRepo) writeRel(t *testing.T, rel, content string) string {
	t.Helper()
	p := r.path(rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
	return p
}

func (r *miniRepo) readRel(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(r.path(rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

func (r *miniRepo) validateAll(t *testing.T, ids ...string) {
	t.Helper()
	for _, id := range ids {
		code, out, errw := r.run("validate", id)
		if code != 0 {
			t.Fatalf("validate %s failed: exit=%d out=%s stderr=%s", id, code, out, errw)
		}
	}
}
