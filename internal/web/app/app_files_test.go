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

// @test(WEB-SEC-001.S9#6713621b, WEB-SEC-001.E5#59f0259f)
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
	model.CheckOverrideFn = func(ctx context.Context, path string, content []byte) (*domain.CheckReport, error) {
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
		OpenInboxFn: func(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
			if !saved {
				t.Error("OpenInbox called before Save")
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

// @test(WEB-FILE-001.S3#4f0f14f7, WEB-FILE-001.E1#ceea3655, WEB-SEC-001.S2#f31bb7c1)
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
	schemaPath := "docs/specs/schema/rule.json"
	files := &filestoretest.MockFileStore{
		ReadFn: func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
			return &domain.FileContent{Path: schemaPath, Content: "{}", ETag: "e1", Editable: true, Kind: "schema"}, nil
		},
		SaveFn: func(ctx context.Context, relPath, tropisRoot string, data []byte, expectedETag string) (string, error) {
			if string(data) != `{"title":"x"}` || expectedETag != "e1" {
				t.Fatalf("Save data=%q etag=%q", data, expectedETag)
			}
			return "e2", nil
		},
	}
	a := newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	result, err := a.SaveFile(ctx, domain.FileSaveInput{Path: schemaPath, Content: `{"title":"x"}`, ETag: "e1"})
	if err != nil {
		t.Fatalf("SaveFile JSON: %v", err)
	}
	if result.ETag != "e2" || result.Content != `{"title":"x"}` {
		t.Fatalf("result = %+v", result)
	}

	files.ReadFn = func(ctx context.Context, relPath, tropisRoot string, excluded []string) (*domain.FileContent, error) {
		return &domain.FileContent{Path: schemaPath, Content: "{}", ETag: "e1", Editable: true, Kind: "schema"}, nil
	}
	files.SaveFn = nil // unset: invalid JSON must not write
	a = newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	_, err = a.SaveFile(ctx, domain.FileSaveInput{Path: schemaPath, Content: "{bad", ETag: "e1"})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("SaveFile invalid JSON error = %v, want validation error", err)
	}
}

// @test(WEB-FILE-001.E2#0f2049a6, WEB-SEC-001.E1#0b00cbb5)
func TestSaveFileRejectsWriteOutsideTropisRoot(t *testing.T) {
	ctx := context.Background()
	files := readMock("README.md", "readme", "e1", false)
	a := newApp(configMock(), &reviewporttest.MockReview{}, &traceporttest.MockVerify{}, files)
	_, err := a.SaveFile(ctx, domain.FileSaveInput{Path: "README.md", Content: "changed", ETag: "e1"})
	if !errors.Is(err, domain.ErrForbidden) || !errors.Is(err, domain.ErrFileOutsideRoot) {
		t.Fatalf("SaveFile error = %v, want ErrFileOutsideRoot", err)
	}
}

func TestSaveFileKeepsSavedContentWhenOpenInboxFails(t *testing.T) {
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
	review := &reviewporttest.MockReview{
		OpenInboxFn: func(ctx context.Context, in domain.OpenInboxInput) (*domain.InboxItem, error) {
			return nil, errors.New("disk full")
		},
	}
	a := newApp(model, review, &traceporttest.MockVerify{}, files)
	result, err := a.SaveFile(ctx, domain.FileSaveInput{Path: rulePath, Content: newContent, ETag: "e1"})
	if err != nil {
		t.Fatalf("SaveFile returned error after successful save: %v", err)
	}
	if result.ETag != "e2" {
		t.Fatalf("result = %+v", result)
	}
}
