package domain

import (
	"regexp"
	"strings"
)

// Config is the repository configuration from .tropis.yaml.
type Config struct {
	Root     string
	Tags     []string
	Defaults Defaults
	Scan     ScanConfig
}

// Defaults holds default verification settings.
type Defaults struct {
	Verify             []string
	VerifyMode         string
	RuleImplementation bool
}

// ScanConfig holds scanner exclusions.
type ScanConfig struct {
	Exclude []string
}

var tagKindRe = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

// DefaultConfig returns the documented default configuration.
func DefaultConfig() Config {
	return Config{
		Root: "docs/specs",
		Tags: []string{"implements", "test", "integration", "e2e", "contract"},
		Defaults: Defaults{
			Verify:             []string{"test", "integration"},
			VerifyMode:         "any",
			RuleImplementation: true,
		},
		Scan: ScanConfig{Exclude: []string{".git", "node_modules", "vendor", "dist", "build", "docs/specs"}},
	}
}

// ApplyDefaults fills absent optional fields with the documented defaults.
func (c Config) ApplyDefaults() Config {
	def := DefaultConfig()
	if c.Root == "" {
		c.Root = def.Root
	}
	if len(c.Tags) == 0 {
		c.Tags = def.Tags
	}
	if len(c.Defaults.Verify) == 0 {
		c.Defaults.Verify = def.Defaults.Verify
	}
	if c.Defaults.VerifyMode == "" {
		c.Defaults.VerifyMode = def.Defaults.VerifyMode
	}
	if c.Scan.Exclude == nil {
		c.Scan.Exclude = def.Scan.Exclude
	}
	return c
}

// ValidateRoot checks that the configured root is a relative path without "."
// or ".." segments.
func (c Config) ValidateRoot() error {
	root := strings.TrimSpace(c.Root)
	if root == "" || strings.HasPrefix(root, "/") || strings.Contains(root, "\\") {
		return Wrap(ErrValidation, "INVALID_ROOT", "config root must be a relative path")
	}
	for _, seg := range strings.Split(root, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return Wrap(ErrValidation, "INVALID_ROOT", "config root cannot contain empty, . or .. segments")
		}
	}
	return nil
}

// ValidTagKind reports whether name is a valid tag kind token.
func ValidTagKind(name string) bool { return tagKindRe.MatchString(name) }

// HasTag reports whether tags declares kind.
func HasTag(tags []string, kind string) bool {
	for _, t := range tags {
		if t == kind {
			return true
		}
	}
	return false
}

// VerifyPlan is the resolved list of required kinds and match mode for a unit
// or rule, given its optional verify list.
type VerifyPlan struct {
	Kinds []string
	Mode  string // "any" or "all"
}

// ResolveVerify computes the required verification kinds for an explicit
// verify list or the configuration defaults.
func (c Config) ResolveVerify(explicit []string) VerifyPlan {
	if len(explicit) > 0 {
		return VerifyPlan{Kinds: append([]string(nil), explicit...), Mode: "all"}
	}
	mode := c.Defaults.VerifyMode
	if mode != "all" {
		mode = "any"
	}
	return VerifyPlan{Kinds: append([]string(nil), c.Defaults.Verify...), Mode: mode}
}

// ParseConfigValue decodes a decoded YAML/JSON value into a Config. Missing
// optional fields receive the documented defaults. It is lenient about unknown
// fields; JSON Schema validation reports them.
func ParseConfigValue(v any) (Config, error) {
	cfg := Config{
		Defaults: Defaults{
			RuleImplementation: true,
		},
	}
	m, ok := v.(map[string]any)
	if !ok {
		return cfg, Wrap(ErrValidation, "INVALID_CONFIG", "configuration must be an object")
	}
	if root, ok := m["root"]; ok {
		if s, ok := root.(string); ok {
			cfg.Root = s
		}
	}
	if tags, ok := stringListValue(m["tags"]); ok {
		cfg.Tags = tags
	}
	if defs, ok := m["defaults"].(map[string]any); ok {
		if v, ok := stringListValue(defs["verify"]); ok {
			cfg.Defaults.Verify = v
		}
		if s, ok := defs["verify_mode"].(string); ok {
			cfg.Defaults.VerifyMode = s
		}
		if b, ok := defs["rule_implementation"].(bool); ok {
			cfg.Defaults.RuleImplementation = b
		}
	}
	if scan, ok := m["scan"].(map[string]any); ok {
		if v, ok := stringListValue(scan["exclude"]); ok {
			cfg.Scan.Exclude = v
		}
	}
	return cfg.ApplyDefaults(), nil
}

func stringListValue(v any) ([]string, bool) {
	arr, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		s, ok := item.(string)
		if !ok {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}
