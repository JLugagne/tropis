package commands_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/cli/app"
	"github.com/JLugagne/tropis/internal/cli/domain/scaffoldfs/scaffoldfstest"
	"github.com/JLugagne/tropis/internal/cli/inbound/commands"
)

// --- CLI-ACK-001 ---

// @integration(CLI-ACK-001.S1#92229013)
func TestAckRewritesOnlyTargetedUnitHash(t *testing.T) {
	r := newMiniRepo(t)
	code, hOut, errw := r.run("hash", "SHR-ACL-001")
	if code != 0 {
		t.Fatalf("hash exit=%d stderr=%s", code, errw)
	}
	var hv struct {
		Units map[string]string `json:"units"`
	}
	if err := json.Unmarshal([]byte(hOut), &hv); err != nil {
		t.Fatal(err)
	}

	orig := "package share\n\n// @test(SHR-ACL-001.S1#00000001)\nfunc TestOne() {}\n\n// @test(SHR-ACL-001.S2#00000002)\nfunc TestTwo() {}\n"
	r.writeRel(t, "service_test.go", orig)

	code, out, errw := r.run("ack", "SHR-ACL-001.S1", "--file", "service_test.go")
	if code != 0 || errw != "" {
		t.Fatalf("ack exit=%d out=%s stderr=%q", code, out, errw)
	}
	var res struct {
		AllCurrent bool `json:"all_current"`
		Rewritten  []struct {
			Line    int    `json:"line"`
			Target  string `json:"target"`
			OldHash string `json:"old_hash"`
			NewHash string `json:"new_hash"`
		} `json:"rewritten"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.AllCurrent || len(res.Rewritten) != 1 || res.Rewritten[0].Target != "SHR-ACL-001.S1" || res.Rewritten[0].NewHash != hv.Units["S1"] {
		t.Fatalf("unexpected ack output: %s", out)
	}

	want := "package share\n\n// @test(SHR-ACL-001.S1#" + hv.Units["S1"] + ")\nfunc TestOne() {}\n\n// @test(SHR-ACL-001.S2#00000002)\nfunc TestTwo() {}\n"
	if got := r.readRel(t, "service_test.go"); got != want {
		t.Fatalf("rewritten file mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

// @integration(CLI-ACK-001.S2#d4f521a2)
func TestAckPreservesTagWithoutHashSuffix(t *testing.T) {
	r := newMiniRepo(t)
	orig := "package share\n// @test(SHR-ACL-001.S1)\nfunc TestNoHash() {}\n"
	r.writeRel(t, "service_test.go", orig)

	code, out, errw := r.run("ack", "SHR-ACL-001", "--file", "service_test.go")
	if code != 0 || errw != "" {
		t.Fatalf("ack exit=%d out=%s stderr=%q", code, out, errw)
	}
	if got := r.readRel(t, "service_test.go"); got != orig {
		t.Fatalf("tag without hash was changed:\n%s", got)
	}
}

// @integration(CLI-ACK-001.S3#40d8067d)
func TestAckReportsAllCurrentWhenHashesMatch(t *testing.T) {
	r := newMiniRepo(t)
	code, hOut, _ := r.run("hash", "SHR-ACL-001")
	if code != 0 {
		t.Fatalf("hash failed")
	}
	var hv struct {
		Units map[string]string `json:"units"`
	}
	if err := json.Unmarshal([]byte(hOut), &hv); err != nil {
		t.Fatal(err)
	}

	orig := "package share\n// @test(SHR-ACL-001.S1#" + hv.Units["S1"] + ")\nfunc TestFresh() {}\n"
	r.writeRel(t, "service_test.go", orig)

	code, out, errw := r.run("ack", "SHR-ACL-001.S1", "--file", "service_test.go")
	if code != 0 || errw != "" {
		t.Fatalf("ack exit=%d out=%s stderr=%q", code, out, errw)
	}
	if !strings.Contains(out, `"all_current":true`) {
		t.Fatalf("expected all_current:true, got %s", out)
	}
	if got := r.readRel(t, "service_test.go"); got != orig {
		t.Fatalf("fresh file changed:\n%s", got)
	}
}

// @integration(CLI-ACK-001.S4#c18a7c08)
func TestAckRejectsFileOutsideRepositoryRoot(t *testing.T) {
	r := newMiniRepo(t)
	outside := filepath.Join(t.TempDir(), "outside_test.go")
	orig := "package outside\n// @test(SHR-ACL-001.S1#00000001)\n"
	if err := os.WriteFile(outside, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	code, out, errw := r.run("ack", "SHR-ACL-001.S1", "--file", outside)
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("ack outside repo: exit=%d out=%q stderr=%q", code, out, errw)
	}
	after, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != orig {
		t.Fatal("outside file was modified")
	}
}

// @integration(CLI-ACK-001.E1#3f827ade)
func TestAckMissingFileFlagExitsTwo(t *testing.T) {
	r := newMiniRepo(t)
	code, out, errw := r.run("ack", "SHR-ACL-001.S1")
	if code != 2 || out != "" || errw == "" {
		t.Fatalf("ack without --file: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// @integration(CLI-ACK-001.E2#517a968d)
func TestAckUnreadableOrEscapingFileExitsOne(t *testing.T) {
	r := newMiniRepo(t)

	// Missing / unreadable file inside repo
	code, out, errw := r.run("ack", "SHR-ACL-001.S1", "--file", "does_not_exist.go")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("ack missing file: exit=%d out=%q stderr=%q", code, out, errw)
	}

	// Escaping traversal path
	code, out, errw = r.run("ack", "SHR-ACL-001.S1", "--file", "../escape.go")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("ack escaping file: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// --- CLI-CMT-001 ---

// @integration(CLI-CMT-001.E1#48901f15)
func TestCommentAddUnknownOrEscapingTargetExitsOne(t *testing.T) {
	r := newMiniRepo(t)

	for _, target := range []string{"SHR-NOPE-999", "file:../outside.yaml", "file:docs/specs/nonexistent.yaml"} {
		code, out, errw := r.run("comment", "add", "--target", target, "--text", "Note.")
		if code != 1 || out != "" || errw == "" {
			t.Fatalf("comment add target=%s: exit=%d out=%q stderr=%q", target, code, out, errw)
		}
	}
	entries, err := os.ReadDir(r.path("docs/specs/comments"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected no comment files created, got %d", len(entries))
	}
}

// @integration(CLI-CMT-001.E2#13056414)
func TestCommentMissingRequiredFlagsExitsTwo(t *testing.T) {
	r := newMiniRepo(t)

	for _, args := range [][]string{
		{"comment", "add", "--text", "Missing target."},
		{"comment", "add", "--target", "SHR-ACL-001"},
		{"comment", "add", "--target", "SHR-ACL-001", "--text", "   "},
		{"comment", "reply", "CMT-0001"},
	} {
		code, out, errw := r.run(args...)
		if code != 2 || out != "" || errw == "" {
			t.Fatalf("args %v: exit=%d out=%q stderr=%q, want exit 2", args, code, out, errw)
		}
	}
}

// @integration(CLI-CMT-001.E3#70013f3b)
func TestCommentUnknownIdentifierExitsOne(t *testing.T) {
	r := newMiniRepo(t)

	code, out, errw := r.run("comment", "reply", "CMT-9999", "--text", "Reply.")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("comment reply unknown: exit=%d out=%q stderr=%q", code, out, errw)
	}
	code, out, errw = r.run("comment", "resolve", "CMT-9999", "--text", "Done.")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("comment resolve unknown: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// --- CLI-INBOX-001 ---

// @integration(CLI-INBOX-001.S1#c99d4e25)
func TestInboxListFiltersByStatusAndOwnerInJSONAndMarkdown(t *testing.T) {
	r := newMiniRepo(t)

	// Open 3 items with different statuses and assigned owners.
	code, out1, errw := r.run("inbox", "open", "--kind", "question", "--title", "Open for human", "--target", "SHR-ACL-001", "--assigned", "human")
	if code != 0 {
		t.Fatalf("open 1: %d %s", code, errw)
	}
	var it1 struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out1), &it1); err != nil {
		t.Fatal(err)
	}

	code, out2, errw := r.run("inbox", "open", "--kind", "question", "--title", "Open for agent", "--target", "SHR-ACL-001", "--assigned", "agent")
	if code != 0 {
		t.Fatalf("open 2: %d %s", code, errw)
	}
	var it2 struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out2), &it2); err != nil {
		t.Fatal(err)
	}

	code, out3, errw := r.run("inbox", "open", "--kind", "question", "--title", "Answered for human", "--target", "SHR-ACL-001", "--assigned", "human")
	if code != 0 {
		t.Fatalf("open 3: %d %s", code, errw)
	}
	var it3 struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out3), &it3); err != nil {
		t.Fatal(err)
	}
	if code, _, errw := r.run("inbox", "reply", it3.ID, "--text", "Answered."); code != 0 {
		t.Fatalf("reply 3: %d %s", code, errw)
	}

	// Filter JSON
	code, out, errw := r.run("inbox", "list", "--status", "open", "--assigned", "human")
	if code != 0 || errw != "" {
		t.Fatalf("inbox list json: exit=%d stderr=%q", code, errw)
	}
	var listed []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out), &listed); err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != it1.ID {
		t.Fatalf("expected only %s, got %s", it1.ID, out)
	}

	// Filter Markdown
	code, mdOut, errw := r.run("inbox", "list", "--status", "open", "--assigned", "human", "--format", "md")
	if code != 0 || errw != "" {
		t.Fatalf("inbox list md: exit=%d stderr=%q", code, errw)
	}
	if !strings.Contains(mdOut, it1.ID) || strings.Contains(mdOut, it2.ID) || strings.Contains(mdOut, it3.ID) {
		t.Fatalf("unexpected markdown filtered inbox list:\n%s", mdOut)
	}
}

// @integration(CLI-INBOX-001.S5#6f1c7d72)
func TestInboxWontfixRecordsReasonAndClosesItem(t *testing.T) {
	r := newMiniRepo(t)
	code, out, errw := r.run("inbox", "open", "--kind", "question", "--title", "Close me", "--target", "SHR-ACL-001")
	if code != 0 {
		t.Fatalf("open: %d %s", code, errw)
	}
	var item struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out), &item); err != nil {
		t.Fatal(err)
	}

	code, out, errw = r.run("inbox", "wontfix", item.ID, "--by", "human", "--text", "Out of scope.")
	if code != 0 || errw != "" {
		t.Fatalf("wontfix exit=%d stderr=%q", code, errw)
	}
	var closed struct {
		Status string `json:"status"`
		Thread []struct {
			By   string `json:"by"`
			Text string `json:"text"`
		} `json:"thread"`
	}
	if err := json.Unmarshal([]byte(out), &closed); err != nil {
		t.Fatal(err)
	}
	if closed.Status != "wontfix" || len(closed.Thread) == 0 || closed.Thread[len(closed.Thread)-1].Text != "Out of scope." {
		t.Fatalf("unexpected wontfix output: %s", out)
	}
}

// @integration(CLI-INBOX-001.E1#69de7a1b)
func TestInboxUnknownIdentifierExitsOne(t *testing.T) {
	r := newMiniRepo(t)
	for _, args := range [][]string{
		{"inbox", "show", "INB-9999"},
		{"inbox", "reply", "INB-9999", "--text", "Hi."},
		{"inbox", "resolve", "INB-9999", "--action", "none"},
		{"inbox", "wontfix", "INB-9999", "--text", "No."},
	} {
		code, out, errw := r.run(args...)
		if code != 1 || out != "" || errw == "" {
			t.Fatalf("args %v: exit=%d out=%q stderr=%q", args, code, out, errw)
		}
	}
}

// @integration(CLI-INBOX-001.E2#c0d59980)
func TestInboxDisallowedTransitionLeavesFileUnchanged(t *testing.T) {
	r := newMiniRepo(t)
	code, out, errw := r.run("inbox", "open", "--kind", "question", "--title", "Close me", "--target", "SHR-ACL-001")
	if code != 0 {
		t.Fatalf("open: %d %s", code, errw)
	}
	var item struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out), &item); err != nil {
		t.Fatal(err)
	}
	if code, _, errw := r.run("inbox", "wontfix", item.ID, "--text", "Not needed."); code != 0 {
		t.Fatalf("wontfix: %d %s", code, errw)
	}

	itemRel := "docs/specs/inbox/" + item.ID + ".yaml"
	before := r.readRel(t, itemRel)

	code, out, errw = r.run("inbox", "resolve", item.ID, "--action", "none")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("resolve closed item: exit=%d out=%q stderr=%q", code, out, errw)
	}
	if got := r.readRel(t, itemRel); got != before {
		t.Fatal("closed inbox item file changed after disallowed transition")
	}
}

// @integration(CLI-INBOX-001.E3#69b24f42)
func TestInboxResolveWithoutActionExitsTwo(t *testing.T) {
	r := newMiniRepo(t)
	code, out, errw := r.run("inbox", "open", "--kind", "question", "--title", "Needs action", "--target", "SHR-ACL-001")
	if code != 0 {
		t.Fatalf("open: %d %s", code, errw)
	}
	var item struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out), &item); err != nil {
		t.Fatal(err)
	}

	code, out, errw = r.run("inbox", "resolve", item.ID)
	if code != 2 || out != "" || errw == "" {
		t.Fatalf("inbox resolve without --action: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// --- CLI-SYNC-001 ---

// @integration(CLI-SYNC-001.S1#dccfd52c)
func TestSyncReopensStaleRuleAndOpensChangeRequest(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	ruleRel := "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml"
	content := r.readRel(t, ruleRel)
	content = strings.Replace(content, "Only the document owner creates a share for a recipient.", "Only the verified owner creates a share for a recipient.", 1)
	r.writeRel(t, ruleRel, content)

	code, out, errw := r.run("sync")
	if code != 0 || errw != "" {
		t.Fatalf("sync exit=%d out=%s stderr=%q", code, out, errw)
	}
	var rep struct {
		Reopened     []struct{ ID, Status string } `json:"reopened"`
		CreatedInbox []string                      `json:"created_inbox"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.Reopened) != 1 || rep.Reopened[0].ID != "SHR-ACL-001" || rep.Reopened[0].Status != "draft" {
		t.Fatalf("unexpected reopened: %s", out)
	}
	if len(rep.CreatedInbox) != 1 {
		t.Fatalf("expected 1 created inbox item, got %s", out)
	}
	if !strings.Contains(r.readRel(t, ruleRel), "status: draft") {
		t.Fatalf("rule not set to draft on disk")
	}

	code, inbOut, _ := r.run("inbox", "show", rep.CreatedInbox[0])
	if code != 0 {
		t.Fatalf("inbox show failed")
	}
	var item struct {
		Kind       string   `json:"kind"`
		Status     string   `json:"status"`
		OpenedBy   string   `json:"opened_by"`
		AssignedTo string   `json:"assigned_to"`
		Blocking   bool     `json:"blocking"`
		Targets    []string `json:"targets"`
	}
	if err := json.Unmarshal([]byte(inbOut), &item); err != nil {
		t.Fatal(err)
	}
	if item.Kind != "change_request" || item.Status != "open" || item.OpenedBy != "agent" || item.AssignedTo != "human" || item.Blocking || len(item.Targets) != 1 || item.Targets[0] != "SHR-ACL-001" {
		t.Fatalf("unexpected change_request inbox item: %s", inbOut)
	}
}

// @integration(CLI-SYNC-001.S2#b33050f7)
func TestSyncReopensRuleOnStaleGlossaryHashPreservingHashes(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	code, hBeforeOut, _ := r.run("hash", "SHR-ACL-001")
	if code != 0 {
		t.Fatal("hash before failed")
	}
	var hBefore struct {
		Hash  string            `json:"hash"`
		Units map[string]string `json:"units"`
	}
	if err := json.Unmarshal([]byte(hBeforeOut), &hBefore); err != nil {
		t.Fatal(err)
	}

	tagFile := "package share\n// @test(SHR-ACL-001.S1#" + hBefore.Units["S1"] + ")\n"
	r.writeRel(t, "share_test.go", tagFile)

	// Change glossary definition so glossary_hash changes while semantic hash stays same.
	g := r.readRel(t, "docs/specs/domains/sharing/glossary.yaml")
	g = strings.Replace(g, "A permission grant that lets a recipient read a document.", "An audited permission grant that lets a recipient read a document.", 1)
	r.writeRel(t, "docs/specs/domains/sharing/glossary.yaml", g)

	code, out, errw := r.run("sync")
	if code != 0 || errw != "" {
		t.Fatalf("sync exit=%d stderr=%q", code, errw)
	}
	ruleDisk := r.readRel(t, "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml")
	if !strings.Contains(ruleDisk, "status: draft") {
		t.Fatalf("rule not set to draft:\n%s", ruleDisk)
	}
	if !strings.Contains(ruleDisk, "validated_hash: "+hBefore.Hash) && !strings.Contains(ruleDisk, `validated_hash: "`+hBefore.Hash+`"`) {
		t.Fatalf("validated_hash should stay %s:\n%s", hBefore.Hash, ruleDisk)
	}
	if r.readRel(t, "share_test.go") != tagFile {
		t.Fatal("code tag file was modified by sync")
	}

	code, hAfterOut, _ := r.run("hash", "SHR-ACL-001")
	if code != 0 {
		t.Fatal("hash after failed")
	}
	var hAfter struct {
		Hash string `json:"hash"`
	}
	if err := json.Unmarshal([]byte(hAfterOut), &hAfter); err != nil {
		t.Fatal(err)
	}
	if hAfter.Hash != hBefore.Hash {
		t.Fatalf("semantic hash changed: before=%s after=%s", hBefore.Hash, hAfter.Hash)
	}
	if !strings.Contains(out, `"created_inbox":["INB-`) {
		t.Fatalf("expected created change_request inbox item, got %s", out)
	}
}

// @integration(CLI-SYNC-001.S3#6c9670aa)
func TestSyncReopensStaleAcceptedDecisionRecord(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	adrRel := "docs/specs/decisions/ADR-0001.yaml"
	content := r.readRel(t, adrRel)
	content = strings.Replace(content, "Store each share as an explicit owner-recipient record.", "Store each share as an explicit immutable owner-recipient record.", 1)
	r.writeRel(t, adrRel, content)

	code, out, errw := r.run("sync")
	if code != 0 || errw != "" {
		t.Fatalf("sync exit=%d out=%s stderr=%q", code, out, errw)
	}
	if !strings.Contains(r.readRel(t, adrRel), "status: proposed") {
		t.Fatalf("ADR-0001 not set to proposed:\n%s", r.readRel(t, adrRel))
	}
	if !strings.Contains(out, `"ADR-0001"`) || !strings.Contains(out, `"created_inbox":["INB-`) {
		t.Fatalf("expected ADR-0001 reopened with change_request inbox item: %s", out)
	}
}

// @integration(CLI-SYNC-001.S4#06608d37, CLI-SYNC-001.E2#93723248)
func TestSyncCheckReportsStaleDocumentsWithoutWriting(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	ruleRel := "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml"
	adrRel := "docs/specs/decisions/ADR-0001.yaml"
	r.writeRel(t, ruleRel, strings.Replace(r.readRel(t, ruleRel), "Only the document owner", "Only the verified owner", 1))
	r.writeRel(t, adrRel, strings.Replace(r.readRel(t, adrRel), "explicit owner-recipient", "explicit immutable owner-recipient", 1))

	ruleBefore := r.readRel(t, ruleRel)
	adrBefore := r.readRel(t, adrRel)

	code, out, errw := r.run("sync", "--check")
	if code != 1 || errw != "" {
		t.Fatalf("sync --check exit=%d out=%s stderr=%q", code, out, errw)
	}
	if !strings.Contains(out, "SHR-ACL-001") || !strings.Contains(out, "ADR-0001") {
		t.Fatalf("expected both stale docs in report: %s", out)
	}
	if r.readRel(t, ruleRel) != ruleBefore || r.readRel(t, adrRel) != adrBefore {
		t.Fatal("sync --check modified specification files")
	}
	entries, err := os.ReadDir(r.path("docs/specs/inbox"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("sync --check created inbox items: %d", len(entries))
	}
}

// @integration(CLI-SYNC-001.S5#6fdca8a4)
func TestSyncNoStaleDocumentsMakesNoChange(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	ruleRel := "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml"
	adrRel := "docs/specs/decisions/ADR-0001.yaml"
	ruleBefore := r.readRel(t, ruleRel)
	adrBefore := r.readRel(t, adrRel)

	code, out, errw := r.run("sync")
	if code != 0 || errw != "" {
		t.Fatalf("sync clean exit=%d out=%s stderr=%q", code, out, errw)
	}
	if !strings.Contains(out, `"stale":[]`) || !strings.Contains(out, `"reopened":[]`) {
		t.Fatalf("expected empty stale/reopened: %s", out)
	}
	if r.readRel(t, ruleRel) != ruleBefore || r.readRel(t, adrRel) != adrBefore {
		t.Fatal("sync modified files when nothing was stale")
	}
}

// @integration(CLI-SYNC-001.S6#6b0dcc49)
func TestSyncDoesNotDuplicateOpenChangeRequestInboxItem(t *testing.T) {
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	code, _, errw := r.run("inbox", "open", "--kind", "change_request", "--title", "Existing review", "--target", "SHR-ACL-001")
	if code != 0 {
		t.Fatalf("inbox open: %d %s", code, errw)
	}

	ruleRel := "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml"
	r.writeRel(t, ruleRel, strings.Replace(r.readRel(t, ruleRel), "Only the document owner", "Only the verified owner", 1))

	code, out, errw := r.run("sync")
	if code != 0 || errw != "" {
		t.Fatalf("sync exit=%d out=%s stderr=%q", code, out, errw)
	}
	if !strings.Contains(r.readRel(t, ruleRel), "status: draft") {
		t.Fatal("rule not set to draft")
	}
	if !strings.Contains(out, `"created_inbox":[]`) {
		t.Fatalf("expected no duplicate inbox item, got %s", out)
	}
	entries, err := os.ReadDir(r.path("docs/specs/inbox"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 inbox item total, got %d", len(entries))
	}
}

// @integration(CLI-SYNC-001.E1#6ac450c7)
func TestSyncMissingConfigExitsOne(t *testing.T) {
	empty := t.TempDir()
	run := newCLIAt(t, empty)
	code, out, errw := run("sync")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("sync missing config: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// --- CLI-INIT-001 ---

// @integration(CLI-INIT-001.S2#460597e7)
func TestInitPreservesCustomizedRuleSchemaAndMarksSkipped(t *testing.T) {
	dir := t.TempDir()
	run := newCLIAt(t, dir)
	if code, _, errw := run("init", dir); code != 0 {
		t.Fatalf("first init failed: %d %s", code, errw)
	}
	schemaPath := filepath.Join(dir, "docs", "specs", "schema", "rule.json")
	custom := `{"$comment":"customized"}` + "\n"
	if err := os.WriteFile(schemaPath, []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}

	code, out, errw := run("init", dir)
	if code != 0 || errw != "" {
		t.Fatalf("second init exit=%d stderr=%q", code, errw)
	}
	got, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != custom {
		t.Fatalf("customized rule.json was overwritten: %q", string(got))
	}
	var rep struct {
		Skipped []string `json:"skipped"`
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatal(err)
	}
	found := slices.Contains(rep.Skipped, "docs/specs/schema/rule.json")
	if !found {
		t.Fatalf("expected docs/specs/schema/rule.json in skipped, got %v", rep.Skipped)
	}
}

// @integration(CLI-INIT-001.S4#5df97313, CLI-INIT-001.E2#db1ca717)
func TestInitOnRegularFileExitsOneWithoutChange(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "regular-file")
	if err := os.WriteFile(filePath, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	run := newCLIAt(t, dir)
	code, out, errw := run("init", filePath)
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("init on file: exit=%d out=%q stderr=%q", code, out, errw)
	}
	got, err := os.ReadFile(filePath)
	if err != nil || string(got) != "keep" {
		t.Fatalf("file changed: %q %v", string(got), err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected files created in parent dir: %v %v", entries, err)
	}
}

// @test(CLI-INIT-001.E1#956da5f6)
func TestInitUnwritableDirectoryExitsOneAndReportsPartialCreation(t *testing.T) {
	root := t.TempDir()
	writes := 0
	fs := &scaffoldfstest.MockFileSystem{
		ExistsFn: func(path string) (bool, error) {
			return path == root, nil
		},
		IsFileFn: func(path string) (bool, error) {
			return false, nil
		},
		EnsureDirFn: func(path string) error {
			if strings.HasSuffix(path, filepath.FromSlash("docs/specs/schema")) {
				return errors.New("permission denied")
			}
			return nil
		},
		WriteFileIfAbsentFn: func(path string, data []byte) (bool, error) {
			writes++
			return true, nil
		},
	}
	a := app.New(app.Deps{
		FS:       fs,
		RepoRoot: root,
		Assets:   app.Assets{Skill: []byte("# Skill\n")},
	})

	var out, errw bytes.Buffer
	code := commands.Execute(context.Background(), a, a, &out, &errw, []string{"init", root})
	if code != 1 || errw.String() == "" {
		t.Fatalf("init unwritable dir: exit=%d out=%q stderr=%q", code, out.String(), errw.String())
	}
	if !strings.Contains(out.String(), ".tropis.yaml") {
		t.Fatalf("expected partial report naming already-created .tropis.yaml, got %q", out.String())
	}
}

// --- CLI-SKILL-001 ---

// @integration(CLI-SKILL-001.S5#3a80060a)
func TestInstalledSkillInstructsASDSTE100AndHashUsage(t *testing.T) {
	dir := t.TempDir()
	run := newCLIAt(t, dir)
	code, _, errw := run("skill", "--install")
	if code != 0 {
		t.Fatalf("skill --install exit=%d stderr=%s", code, errw)
	}
	for _, skillPath := range []string{
		filepath.Join(dir, ".claude", "skills", "tropis", "SKILL.md"),
		filepath.Join(dir, ".agents", "skills", "tropis", "SKILL.md"),
	} {
		data, err := os.ReadFile(skillPath)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		for _, want := range []string{"ASD-STE100", "tropis hash", "Never compute a hash"} {
			if !strings.Contains(text, want) {
				t.Fatalf("installed skill %s missing %q", skillPath, want)
			}
		}
	}
}

// @integration(CLI-SKILL-001.S6#ff1cc6fa)
func TestInstalledSkillForbidsValidateRejectAndServe(t *testing.T) {
	dir := t.TempDir()
	run := newCLIAt(t, dir)
	code, _, errw := run("skill", "--install")
	if code != 0 {
		t.Fatalf("skill --install exit=%d stderr=%s", code, errw)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".claude", "skills", "tropis", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"Never run `tropis validate`", "`tropis reject`", "`tropis serve`"} {
		if !strings.Contains(text, want) {
			t.Fatalf("installed skill missing prohibition %q", want)
		}
	}
}

// @integration(CLI-SKILL-001.E1#9ff666af)
func TestSkillInstallUnwritableDestinationExitsOne(t *testing.T) {
	dir := t.TempDir()
	// Place a regular file where the skill directory must be created.
	blocker := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocker, []byte("file"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := newCLIAt(t, dir)
	code, out, errw := run("skill", "--install", "--path", blocker)
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("skill install unwritable dest: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// @integration(CLI-SKILL-001.E2#449cb12d)
func TestSkillUnknownFlagExitsTwo(t *testing.T) {
	dir := t.TempDir()
	run := newCLIAt(t, dir)
	code, out, errw := run("skill", "--unknown-flag")
	if code != 2 || out != "" || errw == "" {
		t.Fatalf("skill unknown flag: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// --- CLI-ACCESS-001 ---

func chmodTree(t *testing.T, root string, dirMode, fileMode os.FileMode) {
	t.Helper()
	var dirs []string
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			dirs = append(dirs, p)
			return nil
		}
		return os.Chmod(p, fileMode)
	})
	if err != nil {
		t.Fatalf("chmod files under %s: %v", root, err)
	}
	// Chmod directories deepest-first when restricting, shallowest-first when restoring.
	if dirMode&0o200 == 0 {
		for _, dir := range slices.Backward(dirs) {
			if err := os.Chmod(dir, dirMode); err != nil {
				t.Fatalf("chmod dir %s: %v", dir, err)
			}
		}
	} else {
		for _, d := range dirs {
			if err := os.Chmod(d, dirMode); err != nil {
				t.Fatalf("chmod dir %s: %v", d, err)
			}
		}
	}
}

// @integration(CLI-ACCESS-001.S1#f88ca6fd)
func TestReadOnlyCheckoutAllowsCheckAndDescribeWithoutWriting(t *testing.T) {
	r := newMiniRepo(t)
	chmodTree(t, r.root, 0o555, 0o444)
	t.Cleanup(func() {
		chmodTree(t, r.root, 0o755, 0o644)
	})

	code, out, errw := r.run("check")
	if code != 0 || errw != "" || !strings.Contains(out, `"ok":true`) {
		t.Fatalf("read-only check: exit=%d out=%s stderr=%q", code, out, errw)
	}
	code, out, errw = r.run("describe", "SHR-ACL-001")
	if code != 0 || errw != "" || !strings.Contains(out, "# SHR-ACL-001") {
		t.Fatalf("read-only describe: exit=%d out=%s stderr=%q", code, out, errw)
	}
}

// @integration(CLI-ACCESS-001.S2#a45c131e)
func TestReadOnlyTropisRootFailsNewRuleWithPermissionDiagnostic(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission denial test requires non-root user")
	}
	r := newMiniRepo(t)
	rulesDir := r.path("docs/specs/domains/sharing/rules")
	if err := os.Chmod(rulesDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(rulesDir, 0o755)
	})

	code, out, errw := r.run("new", "rule", "--domain", "sharing", "--area", "ACL", "--title", "Blocked")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("read-only new rule: exit=%d out=%q stderr=%q", code, out, errw)
	}
	if _, err := os.Stat(filepath.Join(rulesDir, "SHR-ACL-002.yaml")); !os.IsNotExist(err) {
		t.Fatal("expected no file to be created")
	}
}

// @integration(CLI-ACCESS-001.S3#16bf0ea1)
func TestReadCommandsOperateCompletelyOffline(t *testing.T) {
	// Point proxy variables to an unreachable address; commands must not touch the network.
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	t.Setenv("NO_PROXY", "")

	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001", "ADR-0001")

	for _, args := range [][]string{
		{"check"},
		{"describe", "SHR-ACL-001"},
		{"hash", "SHR-ACL-001"},
		{"ready"},
	} {
		code, out, errw := r.run(args...)
		if code != 0 || errw != "" || out == "" {
			t.Fatalf("offline %v: exit=%d out=%q stderr=%q", args, code, out, errw)
		}
	}
	// verify also works offline (exit 1 here only because no tags exist in miniRepo, stderr empty).
	code, out, errw := r.run("verify")
	if errw != "" || !strings.Contains(out, `"documents"`) || (code != 0 && code != 1) {
		t.Fatalf("offline verify: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// @integration(CLI-ACCESS-001.E1#76029c48)
func TestFilesystemPermissionDeniedExitsOneWithDiagnostic(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission denial test requires non-root user")
	}
	r := newMiniRepo(t)
	rulePath := r.path("docs/specs/domains/sharing/rules/SHR-ACL-001.yaml")
	if err := os.Chmod(rulePath, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(rulePath, 0o644)
	})

	code, out, errw := r.run("describe", "SHR-ACL-001")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("unreadable file describe: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// --- CLI-SAFE-001 ---

// @integration(CLI-SAFE-001.S1#5e86aa6b)
func TestNewWritesOnlyInsideConfiguredTropisRoot(t *testing.T) {
	r := newMiniRepo(t)
	rootBefore, err := os.ReadDir(r.root)
	if err != nil {
		t.Fatal(err)
	}

	code, out, errw := r.run("new", "rule", "--domain", "sharing", "--area", "ACL", "--title", "Scoped")
	if code != 0 || errw != "" {
		t.Fatalf("new rule exit=%d stderr=%q", code, errw)
	}
	var created struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(out), &created); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(created.Path, "docs/specs/") {
		t.Fatalf("rule written outside docs/specs/: %s", created.Path)
	}
	rootAfter, err := os.ReadDir(r.root)
	if err != nil {
		t.Fatal(err)
	}
	if len(rootAfter) != len(rootBefore) {
		t.Fatalf("unexpected top-level entries written outside tropis root")
	}
}

// @integration(CLI-SAFE-001.S2#20d3f394)
func TestAckRejectsDotDotTraversalOutsideRepoRoot(t *testing.T) {
	parent := t.TempDir()
	outsideFile := filepath.Join(parent, "outside.go")
	orig := "package outside\n// @test(SHR-ACL-001.S1#00000001)\n"
	if err := os.WriteFile(outsideFile, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	repoDir := filepath.Join(parent, "repo")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	r := newMiniRepoAt(t, repoDir)

	code, out, errw := r.run("ack", "SHR-ACL-001.S1", "--file", "../outside.go")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("ack dotdot traversal: exit=%d out=%q stderr=%q", code, out, errw)
	}
	got, err := os.ReadFile(outsideFile)
	if err != nil || string(got) != orig {
		t.Fatalf("outside file changed: %q %v", string(got), err)
	}
}

// @integration(CLI-SAFE-001.S3#416f866b)
func TestFailedRuleUpdateKeepsOriginalContentIntact(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission denial test requires non-root user")
	}
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001")
	ruleRel := "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml"
	before := r.readRel(t, ruleRel)

	rulesDir := r.path("docs/specs/domains/sharing/rules")
	if err := os.Chmod(rulesDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(rulesDir, 0o755)
	})

	code, out, errw := r.run("reject", "SHR-ACL-001", "--reason", "Update fails.")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("failed reject write: exit=%d out=%q stderr=%q", code, out, errw)
	}
	if got := r.readRel(t, ruleRel); got != before {
		t.Fatal("original rule file was altered when write failed")
	}
}

// @integration(CLI-SAFE-001.S4#96a32802)
func TestAckRejectsSymlinkEscapingRepositoryRoot(t *testing.T) {
	parent := t.TempDir()
	outsideFile := filepath.Join(parent, "secret.go")
	orig := "package secret\n// @test(SHR-ACL-001.S1#00000001)\n"
	if err := os.WriteFile(outsideFile, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	repoDir := filepath.Join(parent, "repo")
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		t.Fatal(err)
	}
	r := newMiniRepoAt(t, repoDir)
	linkPath := r.path("escape_link.go")
	if err := os.Symlink(outsideFile, linkPath); err != nil {
		t.Fatal(err)
	}

	code, out, errw := r.run("ack", "SHR-ACL-001.S1", "--file", "escape_link.go")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("ack escaping symlink: exit=%d out=%q stderr=%q", code, out, errw)
	}
	got, err := os.ReadFile(outsideFile)
	if err != nil || string(got) != orig {
		t.Fatalf("symlink target outside repo was changed: %q %v", string(got), err)
	}
}

// @integration(CLI-SAFE-001.E1#7fbcd785)
func TestPathOutsideAllowedRootExitsOneWithoutFilesystemChange(t *testing.T) {
	r := newMiniRepo(t)
	// Config root with .. segments is rejected before any write.
	r.writeRel(t, ".tropis.yaml", "root: ../escape\ntags:\n  - implements\n  - test\n")

	code, out, errw := r.run("new", "rule", "--domain", "sharing", "--title", "Escape")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("escaping config root: exit=%d out=%q stderr=%q", code, out, errw)
	}
}

// @integration(CLI-SAFE-001.E2#5d123847)
func TestAtomicWriteFailureCleansTempFileAndKeepsOriginal(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permission denial test requires non-root user")
	}
	r := newMiniRepo(t)
	r.validateAll(t, "SHR-ACL-001")
	ruleRel := "docs/specs/domains/sharing/rules/SHR-ACL-001.yaml"
	before := r.readRel(t, ruleRel)
	rulesDir := r.path("docs/specs/domains/sharing/rules")

	if err := os.Chmod(rulesDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(rulesDir, 0o755)
	})

	code, out, errw := r.run("reject", "SHR-ACL-001", "--reason", "Atomic failure check.")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("atomic write failure: exit=%d out=%q stderr=%q", code, out, errw)
	}
	if got := r.readRel(t, ruleRel); got != before {
		t.Fatal("original file changed after failed atomic write")
	}
	entries, err := os.ReadDir(rulesDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("temporary file left behind: %s", e.Name())
		}
	}
}

func newMiniRepoAt(t *testing.T, root string) *miniRepo {
	t.Helper()
	run := newCLIAt(t, root)
	code, out, errw := run("init", root)
	if code != 0 {
		t.Fatalf("init mini repo at %s failed: exit=%d out=%s stderr=%s", root, code, out, errw)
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
	return r
}
