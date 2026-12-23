package commands_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func copyRepo(t *testing.T) string {
	t.Helper()
	src, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	copyFile := func(rel string) {
		data, err := os.ReadFile(filepath.Join(src, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		target := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	copyFile(".tropis.yaml")
	err = filepath.WalkDir(filepath.Join(src, "docs", "specs"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		copyFile(rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// @integration(CLI-CMT-001.S1#b9ee1826, CLI-CMT-001.S2#371de24d, CLI-CMT-001.S3#7a6ff9e7)
// @integration(CLI-INBOX-001.S2#8f3931be, CLI-INBOX-001.S3#903b5312, CLI-INBOX-001.S4#529a20fe)
// @integration(CLI-VAL-001.S1#76571941, CLI-VAL-001.S4#f554cc54)
func TestWriteCommandsOnRepositoryCopy(t *testing.T) {
	root := copyRepo(t)
	run := newCLIAt(t, root)

	// new rule
	code, out, errw := run("new", "rule", "--domain", "model", "--area", "TST", "--title", "Test rule")
	if code != 0 {
		t.Fatalf("new rule exit=%d stderr=%s", code, errw)
	}
	var created struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(out), &created); err != nil {
		t.Fatalf("new output: %v (%s)", err, out)
	}
	if !strings.HasPrefix(created.ID, "MDL-TST-") {
		t.Fatalf("unexpected rule id %q", created.ID)
	}
	if _, err := os.Stat(filepath.Join(root, created.Path)); err != nil {
		t.Fatalf("rule file not created: %v", err)
	}
	ruleID := created.ID

	// new rule --status extracted
	code, out, errw = run("new", "rule", "--domain", "model", "--area", "EXT", "--title", "Extracted legacy rule", "--status", "extracted")
	if code != 0 {
		t.Fatalf("new rule --status extracted exit=%d stderr=%s", code, errw)
	}
	var extCreated struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(out), &extCreated); err != nil {
		t.Fatalf("new extracted rule output: %v (%s)", err, out)
	}
	extData, err := os.ReadFile(filepath.Join(root, extCreated.Path))
	if err != nil {
		t.Fatalf("read extracted rule: %v", err)
	}
	if !strings.Contains(string(extData), "status: extracted") {
		t.Fatalf("expected status: extracted in created file, got:\n%s", string(extData))
	}

	// new rule --status validated must be rejected
	code, _, _ = run("new", "rule", "--domain", "model", "--area", "EXT", "--title", "Forbidden rule", "--status", "validated")
	if code == 0 {
		t.Fatalf("expected non-zero exit when creating rule with --status validated")
	}

	code, out, errw = run("new", "decision", "--kind", "adr", "--title", "Test decision")
	if code != 0 {
		t.Fatalf("new decision exit=%d stderr=%s", code, errw)
	}
	var decisionCreated struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(out), &decisionCreated); err != nil {
		t.Fatalf("new decision output: %v (%s)", err, out)
	}
	if !strings.HasPrefix(decisionCreated.ID, "ADR-") {
		t.Fatalf("unexpected decision id %q", decisionCreated.ID)
	}
	if _, err := os.Stat(filepath.Join(root, decisionCreated.Path)); err != nil {
		t.Fatalf("decision file not created: %v", err)
	}

	code, out, errw = run("new", "ingress", "--domain", "model", "--kind", "http", "--operation", "read", "--actor", "user")
	if code != 0 {
		t.Fatalf("new ingress exit=%d stderr=%s", code, errw)
	}
	var ingressCreated struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(out), &ingressCreated); err != nil {
		t.Fatalf("new ingress output: %v (%s)", err, out)
	}
	if !strings.HasPrefix(ingressCreated.ID, "MDL-IN-") {
		t.Fatalf("unexpected ingress id %q", ingressCreated.ID)
	}
	if _, err := os.Stat(filepath.Join(root, ingressCreated.Path)); err != nil {
		t.Fatalf("ingress file not created: %v", err)
	}

	// check still passes after creating the skeletons
	code, out, errw = run("check")
	if code != 0 {
		t.Fatalf("check after new exit=%d out=%s stderr=%s", code, out, errw)
	}

	// comment add
	code, out, errw = run("comment", "add", "--target", ruleID, "--by", "agent", "--text", "Confirm rule.")
	if code != 0 {
		t.Fatalf("comment add exit=%d stderr=%s", code, errw)
	}
	var comment struct {
		ID      string            `json:"id"`
		Target  string            `json:"target"`
		Author  string            `json:"author"`
		Status  string            `json:"status"`
		Replies []json.RawMessage `json:"replies"`
	}
	if err := json.Unmarshal([]byte(out), &comment); err != nil {
		t.Fatalf("comment add output: %v", err)
	}
	if !strings.HasPrefix(comment.ID, "CMT-") || comment.Author != "agent" || comment.Status != "open" || comment.Target != ruleID {
		t.Fatalf("unexpected comment: %s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "specs", "comments", comment.ID+".yaml")); err != nil {
		t.Fatalf("comment file not created: %v", err)
	}
	code, out, errw = run("comment", "reply", comment.ID, "--by", "human", "--text", "Confirmed.")
	if code != 0 {
		t.Fatalf("comment reply exit=%d stderr=%s", code, errw)
	}
	var replied struct {
		Status  string `json:"status"`
		Replies []struct {
			By   string `json:"by"`
			At   string `json:"at"`
			Text string `json:"text"`
		} `json:"replies"`
	}
	if err := json.Unmarshal([]byte(out), &replied); err != nil || replied.Status != "open" || len(replied.Replies) != 1 || replied.Replies[0].By != "human" || !strings.HasSuffix(replied.Replies[0].At, "Z") {
		t.Fatalf("comment reply output: %s (%v)", out, err)
	}
	code, out, errw = run("comment", "resolve", comment.ID, "--text", "Done.")
	if code != 0 {
		t.Fatalf("comment resolve exit=%d stderr=%s", code, errw)
	}
	var resolvedComment struct {
		Status  string            `json:"status"`
		Replies []json.RawMessage `json:"replies"`
	}
	if err := json.Unmarshal([]byte(out), &resolvedComment); err != nil || resolvedComment.Status != "resolved" || len(resolvedComment.Replies) != 2 {
		t.Fatalf("comment resolve output: %s", out)
	}

	// inbox open, reply, resolve
	code, out, errw = run("inbox", "open", "--kind", "question", "--title", "Question?", "--target", ruleID,
		"--by", "agent", "--text", "Explain the rule.")
	if code != 0 {
		t.Fatalf("inbox open exit=%d stderr=%s", code, errw)
	}
	var item struct {
		ID         string `json:"id"`
		Status     string `json:"status"`
		OpenedBy   string `json:"opened_by"`
		AssignedTo string `json:"assigned_to"`
		Blocking   bool   `json:"blocking"`
		Decision   string `json:"decision"`
		Thread     []struct {
			By string `json:"by"`
		} `json:"thread"`
		Resolution *struct {
			Action string `json:"action"`
			Ref    string `json:"ref"`
		} `json:"resolution"`
	}
	if err := json.Unmarshal([]byte(out), &item); err != nil {
		t.Fatalf("inbox open output: %v", err)
	}
	if !strings.HasPrefix(item.ID, "INB-") || item.Status != "open" || item.OpenedBy != "agent" || item.AssignedTo != "human" || item.Blocking || len(item.Thread) != 1 || item.Thread[0].By != "agent" {
		t.Fatalf("unexpected inbox item: %s", out)
	}
	code, out, errw = run("inbox", "reply", item.ID, "--by", "human", "--text", "Answer.", "--decision", "A")
	if code != 0 {
		t.Fatalf("inbox reply exit=%d stderr=%s", code, errw)
	}
	if err := json.Unmarshal([]byte(out), &item); err != nil || item.Status != "answered" || item.Decision != "A" || len(item.Thread) != 2 {
		t.Fatalf("inbox reply output: %s (%v)", out, err)
	}
	code, out, errw = run("inbox", "resolve", item.ID, "--by", "human", "--action", "rule_updated", "--ref", ruleID, "--text", "Done.")
	if code != 0 {
		t.Fatalf("inbox resolve exit=%d stderr=%s", code, errw)
	}
	if err := json.Unmarshal([]byte(out), &item); err != nil || item.Status != "resolved" || item.Resolution == nil || item.Resolution.Action != "rule_updated" || item.Resolution.Ref != ruleID || len(item.Thread) != 3 {
		t.Fatalf("inbox resolve output: %s (%v)", out, err)
	}
	code, out, errw = run("inbox", "reply", item.ID, "--text", "Again.")
	if code != 1 || out != "" || errw == "" {
		t.Fatalf("reply to resolved item: exit=%d out=%q err=%q", code, out, errw)
	}
	code, out, errw = run("inbox", "show", item.ID)
	if code != 0 || !strings.Contains(out, `"status":"resolved"`) {
		t.Fatalf("item changed after failed reply: exit=%d out=%s err=%s", code, out, errw)
	}

	// reject needs a reason (usage 2)
	code, out, errw = run("reject", ruleID)
	if code != 2 || out != "" || errw == "" {
		t.Fatalf("reject without reason exit=%d out=%q err=%q", code, out, errw)
	}
	code, out, errw = run("reject", ruleID, "--reason", "Needs work.")
	if code != 0 {
		t.Fatalf("reject exit=%d stderr=%s", code, errw)
	}
	if !strings.Contains(out, `"status":"draft"`) {
		t.Fatalf("reject output: %s", out)
	}
	code, out, errw = run("comment", "list", "--target", ruleID)
	if code != 0 {
		t.Fatalf("comment list exit=%d stderr=%s", code, errw)
	}
	var comments []json.RawMessage
	if err := json.Unmarshal([]byte(out), &comments); err != nil {
		t.Fatalf("comment list output: %v (%s)", err, out)
	}
	if len(comments) < 2 {
		t.Fatalf("expected rejection comment, got %s", out)
	}

	// validate records hashes matching tropis hash and keeps rev stable on repeat
	code, hashOut, errw := run("hash", ruleID)
	if code != 0 {
		t.Fatalf("hash exit=%d stderr=%s", code, errw)
	}
	var expectedHash struct {
		Hash         string `json:"hash"`
		GlossaryHash string `json:"glossary_hash"`
	}
	if err := json.Unmarshal([]byte(hashOut), &expectedHash); err != nil {
		t.Fatalf("hash output: %v", err)
	}
	code, out, errw = run("validate", ruleID)
	if code != 0 {
		t.Fatalf("validate exit=%d stderr=%s", code, errw)
	}
	var first struct {
		Status        string `json:"status"`
		Rev           int    `json:"rev"`
		ValidatedHash string `json:"validated_hash"`
		GlossaryHash  string `json:"glossary_hash"`
	}
	if err := json.Unmarshal([]byte(out), &first); err != nil {
		t.Fatalf("validate output: %v", err)
	}
	if first.Status != "validated" || first.ValidatedHash != expectedHash.Hash || first.GlossaryHash != expectedHash.GlossaryHash {
		t.Fatalf("unexpected validate output: %s (expected hashes %+v)", out, expectedHash)
	}
	code, out, errw = run("validate", ruleID)
	if code != 0 {
		t.Fatalf("second validate exit=%d stderr=%s", code, errw)
	}
	var second struct {
		Rev int `json:"rev"`
	}
	if err := json.Unmarshal([]byte(out), &second); err != nil || second.Rev != first.Rev {
		t.Fatalf("second validate changed rev: %s (first rev %d, err %v)", out, first.Rev, err)
	}

	// inbox list filters
	code, out, errw = run("inbox", "list", "--status", "resolved")
	if code != 0 || !strings.Contains(out, item.ID) {
		t.Fatalf("inbox list exit=%d out=%s err=%s", code, out, errw)
	}
}
