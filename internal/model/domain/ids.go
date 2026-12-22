package domain

import (
	"regexp"
	"strings"
)

// Typed document identifiers.
type (
	RuleID     string
	IngressID  string
	DecisionID string
	InboxID    string
	CommentID  string
)

var (
	ruleIDRe     = regexp.MustCompile(`^[A-Z]{3}-[A-Z]{2,}-[0-9]{3}$`)
	ingressIDRe  = regexp.MustCompile(`^[A-Z]{3}-IN-[0-9]{3}$`)
	decisionIDRe = regexp.MustCompile(`^(ADR|TDR)-[0-9]{4}$`)
	inboxIDRe    = regexp.MustCompile(`^INB-[0-9]{4}$`)
	commentIDRe  = regexp.MustCompile(`^CMT-[0-9]{4}$`)
	domainNameRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	prefixRe     = regexp.MustCompile(`^[A-Z]{3}$`)
	unitSuffixRe = regexp.MustCompile(`^[ISE][0-9]+$`)
)

// ParseRuleID validates a rule identifier.
// @implements(MDL-ID-001#9d6484bd)
func ParseRuleID(raw string) (RuleID, error) {
	if !ruleIDRe.MatchString(raw) {
		return "", ErrInvalidID
	}
	return RuleID(raw), nil
}

// ParseIngressID validates an ingress point identifier.
func ParseIngressID(raw string) (IngressID, error) {
	if !ingressIDRe.MatchString(raw) {
		return "", ErrInvalidID
	}
	return IngressID(raw), nil
}

// ParseDecisionID validates a decision record identifier.
func ParseDecisionID(raw string) (DecisionID, error) {
	if !decisionIDRe.MatchString(raw) {
		return "", ErrInvalidDecisionID
	}
	return DecisionID(raw), nil
}

// ParseInboxID validates an inbox item identifier.
func ParseInboxID(raw string) (InboxID, error) {
	if !inboxIDRe.MatchString(raw) {
		return "", ErrInvalidID
	}
	return InboxID(raw), nil
}

// ParseCommentID validates a comment identifier.
func ParseCommentID(raw string) (CommentID, error) {
	if !commentIDRe.MatchString(raw) {
		return "", ErrInvalidID
	}
	return CommentID(raw), nil
}

// ValidDomainName reports whether raw is a valid domain name.
func ValidDomainName(raw string) bool { return domainNameRe.MatchString(raw) }

// ValidPrefix reports whether raw is a valid domain prefix.
func ValidPrefix(raw string) bool { return prefixRe.MatchString(raw) }

// RulePrefix returns the three-letter domain prefix of a rule identifier.
func RulePrefix(id RuleID) string {
	s := string(id)
	if len(s) < 3 {
		return s
	}
	return s[:3]
}

// RuleArea returns the area segment of a rule identifier.
func RuleArea(id RuleID) string {
	parts := strings.Split(string(id), "-")
	if len(parts) < 3 {
		return ""
	}
	return parts[1]
}

// ParseUnitSuffix validates a unit suffix such as I1, S2 or E3.
func ParseUnitSuffix(raw string) (string, error) {
	if !unitSuffixRe.MatchString(raw) {
		return "", ErrInvalidID
	}
	return raw, nil
}

// SplitUnitID splits RULE.UNIT into its two parts.
func SplitUnitID(raw string) (RuleID, string, error) {
	i := strings.LastIndex(raw, ".")
	if i < 0 {
		return "", "", ErrInvalidID
	}
	id, err := ParseRuleID(raw[:i])
	if err != nil {
		return "", "", err
	}
	suffix, err := ParseUnitSuffix(raw[i+1:])
	if err != nil {
		return "", "", err
	}
	return id, suffix, nil
}
