package app_test

import (
	"context"
	"testing"

	"github.com/JLugagne/tropis/internal/model/app"
	"github.com/JLugagne/tropis/internal/model/outbound/yamlrepo"
)

func TestCheckRepositoryIsClean(t *testing.T) {
	repo := yamlrepo.New("../../..")
	a := app.New(app.Deps{Repo: repo})
	report, err := a.Check(context.Background())
	if err != nil {
		t.Fatalf("check error: %v", err)
	}
	if !report.OK {
		for _, f := range report.Findings {
			t.Logf("%s %s %s: %s", f.File, f.Field, f.Code, f.Message)
		}
		t.Fatalf("expected clean check, got %d findings", len(report.Findings))
	}
}
