package domain

// RuleState is the review view of a rule loaded from the model context. It
// carries the mechanical fields and the current derived hashes.
type RuleState struct {
	ID                  string
	Domain              string
	Title               string
	Status              string
	Rev                 int
	ValidatedHash       string
	GlossaryHash        string
	SemanticHash        string
	CurrentGlossaryHash string
	GlossaryError       string
	Traceable           bool
	DependsOn           []string
}

// RuleReview is the result of a rule validate or reject operation.
type RuleReview struct {
	ID            string
	Status        string
	Rev           int
	ValidatedHash string
	GlossaryHash  string
}

// IsValidated reports whether the rule is validated.
func (s *RuleState) IsValidated() bool { return s.Status == RuleStatusValidated }

// IsDeprecated reports whether the rule is deprecated.
func (s *RuleState) IsDeprecated() bool { return s.Status == RuleStatusDeprecated }

// IsFresh reports whether the validated hashes equal the current hashes. Only
// validated rules are fresh.
func (s *RuleState) IsFresh() bool {
	return s.Status == RuleStatusValidated &&
		s.ValidatedHash == s.SemanticHash &&
		s.GlossaryHash == s.CurrentGlossaryHash
}

// Validate records a human validation with the current hashes. It increments
// rev only when an old hash was different.
func (s *RuleState) Validate(semanticHash, glossaryHash string) {
	revChanged := s.ValidatedHash != semanticHash || s.GlossaryHash != glossaryHash
	s.Status = RuleStatusValidated
	s.ValidatedHash = semanticHash
	s.GlossaryHash = glossaryHash
	if revChanged {
		s.Rev++
	}
}

// Reject reopens the rule for review and removes the validation hashes.
func (s *RuleState) Reject() {
	s.Status = RuleStatusDraft
	s.ValidatedHash = ""
	s.GlossaryHash = ""
}

// MarkDraft changes the status to draft and keeps every other field.
func (s *RuleState) MarkDraft() {
	s.Status = RuleStatusDraft
}

// Review returns the review result view of the rule.
func (s *RuleState) Review() *RuleReview {
	return &RuleReview{
		ID:            s.ID,
		Status:        s.Status,
		Rev:           s.Rev,
		ValidatedHash: s.ValidatedHash,
		GlossaryHash:  s.GlossaryHash,
	}
}
