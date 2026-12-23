package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/JLugagne/tropis/internal/pkg/yamlutil"
	"github.com/JLugagne/tropis/internal/web/domain"
	"github.com/JLugagne/tropis/internal/web/domain/filestore/filestoretest"
	"github.com/JLugagne/tropis/internal/web/domain/modelport/modelporttest"
	"github.com/JLugagne/tropis/internal/web/domain/reviewport/reviewporttest"
	"github.com/JLugagne/tropis/internal/web/domain/traceport/traceporttest"
)

const rulePath = "docs/specs/domains/a/rules/X-A-001.yaml"

const oldDraftRule = `id: X-A-001
domain: a
title: Example rule
status: draft
rev: 1
statement: Original statement.
`

const oldValidatedRule = `id: X-A-001
domain: a
title: Example rule
status: validated
rev: 2
validated_hash: aaaaaaaa
glossary_hash: bbbbbbbb
statement: Original statement.
`

const oldAcceptedDecision = `id: ADR-0001
kind: adr
title: Original title
status: accepted
rev: 2
validated_hash: aaaaaaaa
context: Original context.
decision: Original decision.
consequences: Original consequences.
`

func configMock() *modelporttest.MockModel {
	return &modelporttest.MockModel{
		ConfigFn: func(ctx context.Context) (domain.Config, error) {
			return domain.Config{Root: "docs/specs", Exclude: []string{".git"}}, nil
		},
	}
}

func readMock(path, content, etag string, editable bool) *filestoretest.MockFileStore {
	return &filestoretest.MockFileStore{
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: path, Content: content, ETag: etag, Editable: editable, Kind: "yaml"}, nil
		},
	}
}

// @test(WEB-FILE-001.S5#977ee727, WEB-FILE-001.E1#ceea3655)
func TestSaveFileRejectsMechanicalFieldChanges(t *testing.T) {
	ctx := context.Background()
	model := configMock()
	files := readMock(rulePath, oldDraftRule, "e1", true)
	// SaveFn, CheckOverrideFn and HashesOverrideFn are intentionally unset:
	// any call panics, proving no write and no validation happen.
	a := newApp(model, &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	newContent := oldDraftRule + "validated_hash: aaaaaaaa\n"
	newContent = strings.Replace(newContent, "status: draft", "status: validated", 1)
	_, err := a.SaveFile(ctx, domain.FileSaveInput{Path: rulePath, Content: newContent, ETag: "e1"})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("SaveFile error = %v, want validation error", err)
	}
	var verr *domain.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("error is not *domain.ValidationError: %T", err)
	}
	if len(verr.Details) != 2 {
		t.Fatalf("details = %v, want 2 entries", verr.Details)
	}
	joined := strings.Join(verr.Details, "; ")
	if !strings.Contains(joined, "status") || !strings.Contains(joined, "validated_hash") {
		t.Fatalf("details = %v, want status and validated_hash", verr.Details)
	}
}

// @test(WEB-SEC-004.S3#6713621b, WEB-SEC-004.E2#59f0259f)
func TestSaveFileETagConflict(t *testing.T) {
	ctx := context.Background()
	files := readMock(rulePath, oldDraftRule, "v1", true)
	a := newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	_, err := a.SaveFile(ctx, domain.FileSaveInput{Path: rulePath, Content: oldDraftRule, ETag: "v2"})
	if !errors.Is(err, domain.ErrFileConflict) {
		t.Fatalf("SaveFile error = %v, want ErrFileConflict", err)
	}
}

func TestSaveFileRequiresETag(t *testing.T) {
	a := newApp(&modelporttest.MockModel{}, &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, &filestoretest.MockFileStore{})
	_, err := a.SaveFile(context.Background(), domain.FileSaveInput{Path: rulePath, Content: "x"})
	if !errors.Is(err, domain.ErrETagRequired) {
		t.Fatalf("SaveFile error = %v, want ErrETagRequired", err)
	}
}

// @test(WEB-FILE-001.I3#2b0509e2)
func TestSaveFileReopensValidatedRuleOnSemanticChange(t *testing.T) {
	ctx := context.Background()
	newContent := strings.Replace(oldValidatedRule, "Original statement.", "Changed statement.", 1)
	var checkContent []byte
	model := configMock()
	model.HashesOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
		if path != rulePath {
			t.Fatalf("HashesOverride path = %q", path)
		}
		return &domain.HashView{ID: "X-A-001", Kind: "rule", Hash: "cccccccc", GlossaryHash: "bbbbbbbb"}, nil
	}
	checkCalled := false
	model.CheckOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
		checkCalled = true
		checkContent = append([]byte(nil), content...)
		return &domain.CheckReport{OK: true}, nil
	}
	saved := false
	var savedData []byte
	files := &filestoretest.MockFileStore{
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: rulePath, Content: oldValidatedRule, ETag: "e1", Editable: true}, nil
		},
		SaveFn: func(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
			saved = true
			savedData = append([]byte(nil), data...)
			if relPath != rulePath || tropisRoot != "docs/specs" || expectedETag != "e1" {
				t.Fatalf("Save args = %q %q %q", relPath, tropisRoot, expectedETag)
			}
			return "e2", nil
		},
	}
	var opened domain.OpenInboxInput
	review := &reviewporttest.MockReview{
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return nil, nil
		},
		OpenInboxFn: func(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
			if saved {
				t.Error("OpenInbox called after Save")
			}
			if checkCalled {
				t.Error("OpenInbox called after CheckOverride")
			}
			opened = in
			return &domain.InboxItem{ID: "INB-0015"}, nil
		},
	}
	a := newApp(model, review, &traceporttest.MockVerify{}, files)
	result, err := a.SaveFile(ctx, domain.FileSaveInput{Path: rulePath, Content: newContent, ETag: "e1"})
	if err != nil {
		t.Fatalf("SaveFile: %v", err)
	}
	if result.ETag != "e2" || result.Path != rulePath {
		t.Fatalf("result = %+v", result)
	}
	mapping, err := yamlutil.DecodeMapping([]byte(result.Content))
	if err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if mapping["status"] != "draft" {
		t.Fatalf("status = %v, want draft", mapping["status"])
	}
	if mapping["validated_hash"] != "aaaaaaaa" {
		t.Fatalf("validated_hash = %v, want unchanged aaaaaaaa", mapping["validated_hash"])
	}
	if !strings.Contains(string(savedData), "status: draft") || !strings.Contains(string(checkContent), "status: draft") {
		t.Fatalf("saved/check content did not receive draft status:\n%s", savedData)
	}
	if opened.Kind != "change_request" || opened.Blocking || opened.OpenedBy != "agent" || opened.AssignedTo != "human" ||
		opened.Title != "Reopen X-A-001 for review" || len(opened.Targets) != 1 || opened.Targets[0] != "X-A-001" {
		t.Fatalf("OpenInbox input = %+v", opened)
	}
}

func TestSaveFileReopensValidatedRuleOnGlossaryChange(t *testing.T) {
	ctx := context.Background()
	newContent := strings.Replace(oldValidatedRule, "Example rule", "Renamed rule", 1)
	model := configMock()
	model.HashesOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
		return &domain.HashView{ID: "X-A-001", Kind: "rule", Hash: "aaaaaaaa", GlossaryHash: "dddddddd"}, nil
	}
	model.CheckOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
		return &domain.CheckReport{OK: true}, nil
	}
	var savedData []byte
	files := &filestoretest.MockFileStore{
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: rulePath, Content: oldValidatedRule, ETag: "e1", Editable: true}, nil
		},
		SaveFn: func(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
			savedData = append([]byte(nil), data...)
			return "e2", nil
		},
	}
	opened := false
	review := &reviewporttest.MockReview{
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return nil, nil
		},
		OpenInboxFn: func(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
			opened = true
			return &domain.InboxItem{}, nil
		},
	}
	a := newApp(model, review, &traceporttest.MockVerify{}, files)
	result, err := a.SaveFile(ctx, domain.FileSaveInput{Path: rulePath, Content: newContent, ETag: "e1"})
	if err != nil {
		t.Fatalf("SaveFile: %v", err)
	}
	if !opened || !strings.Contains(string(savedData), "status: draft") || !strings.Contains(result.Content, "status: draft") {
		t.Fatalf("glossary change did not reopen rule: opened=%v content=%s", opened, savedData)
	}
}

// @test(WEB-ADR-001.S3#bf5c2e57)
func TestSaveFileReopensAcceptedDecision(t *testing.T) {
	ctx := context.Background()
	decisionPath := "docs/specs/decisions/ADR-0001.yaml"
	newContent := strings.Replace(oldAcceptedDecision, "Original decision.", "Changed decision.", 1)
	model := configMock()
	model.HashesOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
		return &domain.HashView{ID: "ADR-0001", Kind: "decision", Hash: "bbbbbbbb"}, nil
	}
	model.CheckOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
		return &domain.CheckReport{OK: true}, nil
	}
	files := &filestoretest.MockFileStore{
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: decisionPath, Content: oldAcceptedDecision, ETag: "e1", Editable: true}, nil
		},
		SaveFn: func(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
			return "e2", nil
		},
	}
	var opened domain.OpenInboxInput
	review := &reviewporttest.MockReview{
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return nil, nil
		},
		OpenInboxFn: func(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
			opened = in
			return &domain.InboxItem{}, nil
		},
	}
	a := newApp(model, review, &traceporttest.MockVerify{}, files)
	result, err := a.SaveFile(ctx, domain.FileSaveInput{Path: decisionPath, Content: newContent, ETag: "e1"})
	if err != nil {
		t.Fatalf("SaveFile: %v", err)
	}
	mapping, err := yamlutil.DecodeMapping([]byte(result.Content))
	if err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if mapping["status"] != "proposed" {
		t.Fatalf("status = %v, want proposed", mapping["status"])
	}
	if opened.Kind != "change_request" || len(opened.Targets) != 1 || opened.Targets[0] != "ADR-0001" ||
		opened.Title != "Reopen ADR-0001 for review" {
		t.Fatalf("OpenInbox input = %+v", opened)
	}
}

// @test(WEB-FILE-001.S2#5b4a0a69)
func TestSaveFileKeepsValidatedRuleFreshWhenHashesMatch(t *testing.T) {
	ctx := context.Background()
	newContent := strings.Replace(oldValidatedRule, "Example rule", "Renamed rule", 1)
	model := configMock()
	model.HashesOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
		return &domain.HashView{ID: "X-A-001", Kind: "rule", Hash: "aaaaaaaa", GlossaryHash: "bbbbbbbb"}, nil
	}
	model.CheckOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
		return &domain.CheckReport{OK: true}, nil
	}
	files := &filestoretest.MockFileStore{
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: rulePath, Content: oldValidatedRule, ETag: "e1", Editable: true}, nil
		},
		SaveFn: func(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
			return "e2", nil
		},
	}
	// OpenInboxFn is unset: it panics if the app opens a review.
	review := &reviewporttest.MockReview{}
	a := newApp(model, review, &traceporttest.MockVerify{}, files)
	result, err := a.SaveFile(ctx, domain.FileSaveInput{Path: rulePath, Content: newContent, ETag: "e1"})
	if err != nil {
		t.Fatalf("SaveFile: %v", err)
	}
	mapping, err := yamlutil.DecodeMapping([]byte(result.Content))
	if err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if mapping["status"] != "validated" {
		t.Fatalf("status = %v, want validated", mapping["status"])
	}
}

// @test(WEB-FILE-001.S3#4f0f14f7, WEB-FILE-001.E1#ceea3655, WEB-SEC-004.S1#f31bb7c1)
func TestSaveFileValidationFailureLeavesFileUnchanged(t *testing.T) {
	ctx := context.Background()
	newContent := strings.Replace(oldDraftRule, "Original statement.", "", 1)
	model := configMock()
	model.CheckOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
		return &domain.CheckReport{OK: false, Findings: []domain.Finding{{
			File: rulePath, Field: "statement", Code: "SCHEMA", Message: "statement is required",
		}}}, nil
	}
	// SaveFn is unset: a write would panic.
	files := readMock(rulePath, oldDraftRule, "e1", true)
	a := newApp(model, &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	_, err := a.SaveFile(ctx, domain.FileSaveInput{Path: rulePath, Content: newContent, ETag: "e1"})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("SaveFile error = %v, want validation error", err)
	}
	var verr *domain.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("error is not *domain.ValidationError: %T", err)
	}
	if len(verr.Details) != 1 || !strings.Contains(verr.Details[0], "statement") {
		t.Fatalf("details = %v", verr.Details)
	}
}

// @test(WEB-FILE-001.E1#ceea3655)
func TestSaveFileInvalidYAML(t *testing.T) {
	ctx := context.Background()
	files := readMock(rulePath, oldDraftRule, "e1", true)
	// CheckOverrideFn, SaveFn and HashesOverrideFn are unset.
	a := newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	_, err := a.SaveFile(ctx, domain.FileSaveInput{Path: rulePath, Content: "id: [unclosed", ETag: "e1"})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("SaveFile error = %v, want validation error", err)
	}
	var verr *domain.ValidationError
	if !errors.As(err, &verr) || len(verr.Details) == 0 {
		t.Fatalf("error = %v, want ValidationError with details", err)
	}
}

func TestSaveFileJSONValidationAndWrite(t *testing.T) {
	ctx := context.Background()
	jsonPath := "docs/specs/notes.json"
	files := &filestoretest.MockFileStore{
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: jsonPath, Content: "{}", ETag: "e1", Editable: true, Kind: "json"}, nil
		},
		SaveFn: func(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
			if string(data) != `{"title":"x"}` || expectedETag != "e1" {
				t.Fatalf("Save data=%q etag=%q", data, expectedETag)
			}
			return "e2", nil
		},
	}
	a := newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	result, err := a.SaveFile(ctx, domain.FileSaveInput{Path: jsonPath, Content: `{"title":"x"}`, ETag: "e1"})
	if err != nil {
		t.Fatalf("SaveFile JSON: %v", err)
	}
	if result.ETag != "e2" || result.Content != `{"title":"x"}` {
		t.Fatalf("result = %+v", result)
	}

	files.ReadFn = func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
		return &domain.FileContent{Path: jsonPath, Content: "{}", ETag: "e1", Editable: true, Kind: "json"}, nil
	}
	files.SaveFn = nil // unset: invalid JSON must not write
	a = newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	_, err = a.SaveFile(ctx, domain.FileSaveInput{Path: jsonPath, Content: "{bad", ETag: "e1"})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("SaveFile invalid JSON error = %v, want validation error", err)
	}
}

func TestSaveFileRejectsSchemaAndAuditFieldTampering(t *testing.T) {
	ctx := context.Background()

	// Schema files are read-only via file save.
	schemaPath := "docs/specs/schema/rule.json"
	files := readMock(schemaPath, "{}", "e1", true)
	a := newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	if _, err := a.SaveFile(ctx, domain.FileSaveInput{Path: schemaPath, Content: "{}", ETag: "e1"}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("SaveFile schema error = %v, want ErrForbidden", err)
	}

	// Uppercase extension cannot bypass YAML mechanical field guards.
	upperRule := "docs/specs/domains/a/rules/X-A-001.YAML"
	files = readMock(upperRule, oldDraftRule, "e1", true)
	a = newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	tampered := strings.Replace(oldDraftRule, "status: draft", "status: validated", 1)
	if _, err := a.SaveFile(ctx, domain.FileSaveInput{Path: upperRule, Content: tampered, ETag: "e1"}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("SaveFile uppercase .YAML mechanical tamper error = %v, want ErrValidation", err)
	}

	// Inbox audit/lifecycle fields cannot be tampered via file save.
	inboxPath := "docs/specs/inbox/INB-0001.yaml"
	oldInbox := "id: INB-0001\nkind: question\ntarget:\n  - X-A-001\nstatus: open\nblocking: true\nopened_by: agent\nassigned_to: human\ntitle: Q\nthread:\n  - by: agent\n    at: 2026-01-01T00:00:00Z\n    text: Question?\n"
	newInbox := strings.Replace(oldInbox, "blocking: true", "blocking: false", 1)
	files = readMock(inboxPath, oldInbox, "e1", true)
	a = newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	if _, err := a.SaveFile(ctx, domain.FileSaveInput{Path: inboxPath, Content: newInbox, ETag: "e1"}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("SaveFile inbox blocking tamper error = %v, want ErrValidation", err)
	}

	// Comment append-only fields cannot be tampered via file save.
	commentPath := "docs/specs/comments/CMT-0001.yaml"
	oldComment := "id: CMT-0001\ntarget: X-A-001\nauthor: human\nat: 2026-01-01T00:00:00Z\nstatus: open\ntext: Original\nreplies: []\n"
	newComment := strings.Replace(oldComment, "author: human", "author: agent", 1)
	files = readMock(commentPath, oldComment, "e1", true)
	a = newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	if _, err := a.SaveFile(ctx, domain.FileSaveInput{Path: commentPath, Content: newComment, ETag: "e1"}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("SaveFile comment author tamper error = %v, want ErrValidation", err)
	}
}

// @test(WEB-FILE-001.E2#0f2049a6, WEB-SEC-001.E1#74cd44a2)
func TestSaveFileRejectsWriteOutsideTropisRoot(t *testing.T) {
	ctx := context.Background()
	files := readMock("README.md", "readme", "e1", false)
	a := newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	_, err := a.SaveFile(ctx, domain.FileSaveInput{Path: "README.md", Content: "changed", ETag: "e1"})
	if !errors.Is(err, domain.ErrForbidden) || !errors.Is(err, domain.ErrFileOutsideRoot) {
		t.Fatalf("SaveFile error = %v, want ErrFileOutsideRoot", err)
	}
}

// @test(WEB-FILE-001.I3#2b0509e2)
func TestSaveFileFailsWithoutWriteWhenOpenInboxFails(t *testing.T) {
	ctx := context.Background()
	newContent := strings.Replace(oldValidatedRule, "Original statement.", "Changed statement.", 1)
	model := configMock()
	model.HashesOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
		return &domain.HashView{ID: "X-A-001", Kind: "rule", Hash: "cccccccc", GlossaryHash: "bbbbbbbb"}, nil
	}
	model.CheckOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
		t.Error("CheckOverride must not run when OpenInbox fails")
		return &domain.CheckReport{OK: true}, nil
	}
	files := &filestoretest.MockFileStore{
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: rulePath, Content: oldValidatedRule, ETag: "e1", Editable: true}, nil
		},
		SaveFn: func(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
			t.Error("Save must not run when OpenInbox fails")
			return "e2", nil
		},
	}
	openErr := errors.New("disk full")
	review := &reviewporttest.MockReview{
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return nil, nil
		},
		OpenInboxFn: func(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
			return nil, openErr
		},
	}
	a := newApp(model, review, &traceporttest.MockVerify{}, files)
	result, err := a.SaveFile(ctx, domain.FileSaveInput{Path: rulePath, Content: newContent, ETag: "e1"})
	if !errors.Is(err, openErr) {
		t.Fatalf("SaveFile error = %v, want %v", err, openErr)
	}
	if result != nil {
		t.Fatalf("result = %+v, want nil", result)
	}
}

// @test(WEB-FILE-001.I3#2b0509e2)
func TestSaveFileReopenValidationFailureLeavesFileUnchanged(t *testing.T) {
	ctx := context.Background()
	newContent := strings.Replace(oldValidatedRule, "Original statement.", "", 1)
	model := configMock()
	model.HashesOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
		return &domain.HashView{ID: "X-A-001", Kind: "rule", Hash: "cccccccc", GlossaryHash: "bbbbbbbb"}, nil
	}
	checkCalled := false
	model.CheckOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
		checkCalled = true
		return &domain.CheckReport{OK: false, Findings: []domain.Finding{{
			File: rulePath, Field: "statement", Code: "SCHEMA", Message: "statement is required",
		}}}, nil
	}
	files := &filestoretest.MockFileStore{
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: rulePath, Content: oldValidatedRule, ETag: "e1", Editable: true}, nil
		},
		SaveFn: func(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
			t.Error("Save must not run when validation fails")
			return "e2", nil
		},
	}
	openedBeforeCheck := false
	review := &reviewporttest.MockReview{
		ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
			return nil, nil
		},
		OpenInboxFn: func(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
			if checkCalled {
				t.Error("OpenInbox called after CheckOverride")
			}
			openedBeforeCheck = true
			return &domain.InboxItem{ID: "INB-0015"}, nil
		},
	}
	a := newApp(model, review, &traceporttest.MockVerify{}, files)
	result, err := a.SaveFile(ctx, domain.FileSaveInput{Path: rulePath, Content: newContent, ETag: "e1"})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("SaveFile error = %v, want validation error", err)
	}
	if result != nil {
		t.Fatalf("result = %+v, want nil", result)
	}
	if !openedBeforeCheck {
		t.Fatal("change_request inbox item was not opened before validation check")
	}
}

// @test(WEB-FILE-001.I3#2b0509e2)
func TestSaveFileDeduplicatesReopenChangeRequest(t *testing.T) {
	for _, status := range []string{"open", "answered"} {
		t.Run(status, func(t *testing.T) {
			ctx := context.Background()
			newContent := strings.Replace(oldValidatedRule, "Original statement.", "Changed statement.", 1)
			model := configMock()
			model.HashesOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.HashView, error) {
				return &domain.HashView{ID: "X-A-001", Kind: "rule", Hash: "cccccccc", GlossaryHash: "bbbbbbbb"}, nil
			}
			model.CheckOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
				return &domain.CheckReport{OK: true}, nil
			}
			files := &filestoretest.MockFileStore{
				ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
					return &domain.FileContent{Path: rulePath, Content: oldValidatedRule, ETag: "e1", Editable: true}, nil
				},
				SaveFn: func(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
					return "e2", nil
				},
			}
			// Existing open/answered change_request for X-A-001: OpenInboxFn is unset so calling it panics!
			review := &reviewporttest.MockReview{
				ListInboxFn: func(ctx context.Context, filter domain.InboxFilter) ([]domain.InboxItem, error) {
					return []domain.InboxItem{{
						ID:     "INB-0001",
						Kind:   "change_request",
						Status: status,
						Target: []string{"X-A-001"},
						Title:  "Reopen X-A-001 for review",
					}}, nil
				},
			}
			a := newApp(model, review, &traceporttest.MockVerify{}, files)
			if _, err := a.SaveFile(ctx, domain.FileSaveInput{Path: rulePath, Content: newContent, ETag: "e1"}); err != nil {
				t.Fatalf("SaveFile: %v", err)
			}
		})
	}
}

func TestSaveFileGlossaryReopensStaleRulesViaSync(t *testing.T) {
	ctx := context.Background()
	glossaryPath := "docs/specs/domains/a/glossary.yaml"
	oldGlossary := "domain: a\nterms:\n  - term: Foo\n    definition: Old definition.\n"
	newGlossary := "domain: a\nterms:\n  - term: Foo\n    definition: New definition.\n"
	model := configMock()
	model.CheckOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
		return &domain.CheckReport{
			OK: false,
			Findings: []domain.Finding{{
				File:    rulePath,
				Field:   "glossary_hash",
				Code:    "STALE_GLOSSARY_HASH",
				Message: "validated rule X-A-001 has stale glossary_hash",
			}},
		}, nil
	}
	saved := false
	synced := false
	files := &filestoretest.MockFileStore{
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: glossaryPath, Content: oldGlossary, ETag: "e1", Editable: true}, nil
		},
		SaveFn: func(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
			saved = true
			return "e2", nil
		},
	}
	review := &reviewporttest.MockReview{
		SyncFn: func(ctx context.Context) error {
			if !saved {
				t.Error("Sync called before Save")
			}
			synced = true
			return nil
		},
	}
	a := newApp(model, review, &traceporttest.MockVerify{}, files)
	res, err := a.SaveFile(ctx, domain.FileSaveInput{Path: glossaryPath, Content: newGlossary, ETag: "e1"})
	if err != nil {
		t.Fatalf("SaveFile glossary: %v", err)
	}
	if !saved || !synced || res.ETag != "e2" {
		t.Fatalf("saved=%v synced=%v res=%+v", saved, synced, res)
	}
}
