package app

import (
	"testing"

	"github.com/JLugagne/tropis/internal/model/domain"
)

func TestValidationWarnings(t *testing.T) {
	ruleWith := func(id string, status domain.RuleStatus) *domain.Rule {
		return domain.ReconstituteRule(domain.RuleData{
			ID: domain.RuleID(id), Domain: "model", Status: status, Rev: 1, Traceable: true, Statement: "S",
		})
	}
	tests := []struct {
		name     string
		rules    []*domain.Rule
		wantCode string
		wantMsg  string
	}{
		{
			name:     "all draft",
			rules:    []*domain.Rule{ruleWith("MDL-A-001", domain.RuleDraft), ruleWith("MDL-A-002", domain.RuleDraft)},
			wantCode: "NO_VALIDATED_RULES",
			wantMsg:  "2 of 2 active rules are not validated (2 draft, 0 validated); run tropis ready before implementation",
		},
		{
			name:     "mixed",
			rules:    []*domain.Rule{ruleWith("MDL-A-001", domain.RuleValidated), ruleWith("MDL-A-002", domain.RuleDraft)},
			wantCode: "DRAFT_RULES",
			wantMsg:  "1 of 2 active rules are not validated (1 draft, 1 validated); run tropis ready before implementation",
		},
		{
			name:  "all validated",
			rules: []*domain.Rule{ruleWith("MDL-A-001", domain.RuleValidated)},
		},
		{
			name:  "deprecated ignored",
			rules: []*domain.Rule{ruleWith("MDL-A-001", domain.RuleValidated), ruleWith("MDL-A-002", domain.RuleDeprecated)},
		},
		{
			name:  "empty",
			rules: nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ref := domain.NewReferential(domain.DefaultConfig())
			ref.Rules = tc.rules
			warnings := validationWarnings(ref)
			if tc.wantCode == "" {
				if len(warnings) != 0 {
					t.Fatalf("warnings = %+v, want none", warnings)
				}
				return
			}
			if len(warnings) != 1 || warnings[0].Code != tc.wantCode || warnings[0].Message != tc.wantMsg {
				t.Fatalf("warnings = %+v, want code %s message %q", warnings, tc.wantCode, tc.wantMsg)
			}
		})
	}
}
