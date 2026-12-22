package app

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"

	"github.com/JLugagne/tropis/internal/pkg/logger"
	"github.com/JLugagne/tropis/internal/pkg/yamlutil"
	"github.com/JLugagne/tropis/internal/web/domain"
)

var mechanicalFields = []string{"id", "status", "rev", "validated_hash", "glossary_hash"}

// SaveFile validates and saves an edit of one repository file.
func (a *App) SaveFile(ctx context.Context, in domain.FileSaveInput) (*domain.FileSaveResult, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if strings.TrimSpace(in.Path) == "" {
		return nil, domain.ErrEmptyPath
	}
	if in.ETag == "" {
		return nil, domain.ErrETagRequired
	}
	cfg, err := a.model.Config(ctx)
	if err != nil {
		return nil, err
	}
	current, err := a.files.Read(ctx, in.Path, cfg.Root, cfg.Exclude)
	if err != nil {
		return nil, err
	}
	if !current.Editable {
		return nil, domain.Wrap(domain.ErrFileOutsideRoot, "WRITE_OUTSIDE_TROPIS_ROOT", "writes are limited to the tropis root: "+in.Path)
	}
	if current.ETag != in.ETag {
		return nil, domain.Wrap(domain.ErrFileConflict, "FILE_CONFLICT", "file "+in.Path+" changed since load")
	}

	tropisRel, inside := relToTropis(cfg.Root, in.Path)
	if !inside {
		return nil, domain.Wrap(domain.ErrFileOutsideRoot, "WRITE_OUTSIDE_TROPIS_ROOT", "writes are limited to the tropis root: "+in.Path)
	}

	newBytes := []byte(in.Content)
	finalContent := newBytes
	reopen := false
	documentID := ""

	if kind := tropisYAMLKind(tropisRel); kind != "" {
		oldMap, err := yamlutil.DecodeMapping([]byte(current.Content))
		if err != nil {
			return nil, domain.NewValidationError("INVALID_YAML", "current YAML document is invalid", err.Error())
		}
		newMap, err := yamlutil.DecodeMapping(newBytes)
		if err != nil {
			return nil, domain.NewValidationError("INVALID_YAML", "invalid YAML: "+err.Error(), "invalid YAML: "+err.Error())
		}
		var changed []string
		for _, field := range mechanicalFields {
			if mappingFieldChanged(oldMap, newMap, field) {
				changed = append(changed, "mechanical field "+field+" cannot be changed by file save")
			}
		}
		if len(changed) > 0 {
			return nil, domain.NewValidationError("MECHANICAL_FIELD", "mechanical fields cannot be changed by file save", changed...)
		}
		oldStatus, _ := oldMap["status"].(string)
		if (kind == "rule" && oldStatus == "validated") || (kind == "decision" && oldStatus == "accepted") {
			if hv, herr := a.model.HashesOverride(ctx, in.Path, newBytes); herr == nil && hv != nil {
				oldValidated, _ := oldMap["validated_hash"].(string)
				hashChanged := false
				switch kind {
				case "rule":
					oldGlossary, _ := oldMap["glossary_hash"].(string)
					hashChanged = hv.Hash != oldValidated || hv.GlossaryHash != oldGlossary
				case "decision":
					hashChanged = hv.Hash != oldValidated
				}
				if hashChanged {
					newStatus := "draft"
					if kind == "decision" {
						newStatus = "proposed"
					}
					updated, serr := yamlutil.SetMappingString(newBytes, "status", newStatus)
					if serr != nil {
						return nil, domain.NewValidationError("INVALID_YAML", "cannot update document status", serr.Error())
					}
					finalContent = updated
					reopen = true
					documentID, _ = newMap["id"].(string)
				}
			}
		}
		report, cerr := a.model.CheckOverride(ctx, in.Path, finalContent)
		if cerr != nil {
			var verr *domain.ValidationError
			if errors.As(cerr, &verr) {
				return nil, cerr
			}
			if errors.Is(cerr, domain.ErrValidation) {
				code, message := "VALIDATION_FAILED", "validation failed"
				var derr *domain.Error
				if errors.As(cerr, &derr) {
					if derr.Code != "" {
						code = derr.Code
					}
					if derr.Message != "" {
						message = derr.Message
					}
				}
				return nil, domain.NewValidationError(code, message, message)
			}
			return nil, cerr
		}
		if report == nil || !report.OK {
			return nil, domain.NewValidationError("CHECK_FAILED", "specification check failed", formatFindings(report)...)
		}
	} else if strings.HasSuffix(strings.ToLower(tropisRel), ".json") && !json.Valid(newBytes) {
		return nil, domain.NewValidationError("INVALID_JSON", "invalid JSON document", "invalid JSON document")
	}

	etag, err := a.files.Save(ctx, in.Path, cfg.Root, finalContent, in.ETag)
	if err != nil {
		return nil, err
	}
	if reopen {
		if documentID == "" {
			if id, ok := parseDocumentID(finalContent); ok {
				documentID = id
			}
		}
		if documentID != "" {
			_, oerr := a.review.OpenInbox(ctx, domain.OpenInboxInput{
				Kind:       "change_request",
				Targets:    []string{documentID},
				Blocking:   false,
				OpenedBy:   authorAgent,
				AssignedTo: authorHuman,
				Title:      "Reopen " + documentID + " for review",
				Text:       "Content changed after validation.",
			})
			if oerr != nil {
				logger.FromContext(ctx).Warn("web: open change request after reopen", "document", documentID, "error", oerr)
			}
		}
	}
	return &domain.FileSaveResult{
		Path:    in.Path,
		Content: string(finalContent),
		ETag:    etag,
	}, nil
}

func parseDocumentID(content []byte) (string, bool) {
	m, err := yamlutil.DecodeMapping(content)
	if err != nil {
		return "", false
	}
	id, ok := m["id"].(string)
	return id, ok && id != ""
}

func mappingFieldChanged(oldMap, newMap map[string]any, field string) bool {
	oldValue, oldOK := oldMap[field]
	newValue, newOK := newMap[field]
	if oldOK != newOK {
		return true
	}
	if !oldOK {
		return false
	}
	return !reflect.DeepEqual(oldValue, newValue)
}

func formatFindings(report *domain.CheckReport) []string {
	if report == nil {
		return []string{"specification check failed"}
	}
	out := make([]string, 0, len(report.Findings))
	for _, f := range report.Findings {
		switch {
		case f.Field != "":
			out = append(out, f.File+":"+f.Field+": "+f.Message)
		case f.File != "":
			out = append(out, f.File+": "+f.Message)
		default:
			out = append(out, f.Message)
		}
	}
	if len(out) == 0 {
		out = append(out, "specification check failed")
	}
	return out
}

func relToTropis(root, repoRel string) (string, bool) {
	root = strings.Trim(strings.ReplaceAll(root, "\\", "/"), "/")
	p := strings.TrimPrefix(strings.ReplaceAll(repoRel, "\\", "/"), "./")
	if root == "" {
		return p, true
	}
	if p == root {
		return "", true
	}
	prefix := root + "/"
	if strings.HasPrefix(p, prefix) {
		return strings.TrimPrefix(p, prefix), true
	}
	return "", false
}

// tropisYAMLKind classifies a tropis-root-relative path as a specification YAML
// document kind or returns an empty string.
func tropisYAMLKind(tropisRel string) string {
	parts := strings.Split(tropisRel, "/")
	switch {
	case len(parts) == 3 && parts[0] == "domains" && parts[2] == "domain.yaml":
		return "domain"
	case len(parts) == 3 && parts[0] == "domains" && parts[2] == "glossary.yaml":
		return "glossary"
	case len(parts) == 4 && parts[0] == "domains" && parts[2] == "rules" && strings.HasSuffix(parts[3], ".yaml"):
		return "rule"
	case len(parts) == 4 && parts[0] == "domains" && parts[2] == "ingress" && strings.HasSuffix(parts[3], ".yaml"):
		return "ingress"
	case len(parts) == 2 && parts[0] == "decisions" && strings.HasSuffix(parts[1], ".yaml"):
		return "decision"
	case len(parts) == 2 && parts[0] == "inbox" && strings.HasSuffix(parts[1], ".yaml"):
		return "inbox"
	case len(parts) == 2 && parts[0] == "comments" && strings.HasSuffix(parts[1], ".yaml"):
		return "comment"
	default:
		return ""
	}
}
