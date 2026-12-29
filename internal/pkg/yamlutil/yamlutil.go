// Package yamlutil holds strict YAML helpers shared by adapters.
package yamlutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

// Marshal serializes v as YAML with two-space indentation.
func Marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Unmarshal decodes one YAML document into out.
func Unmarshal(data []byte, out any) error {
	return yaml.Unmarshal(data, out)
}

// ToJSONValue parses one YAML document and returns a JSON-compatible value
// with json.Number for numbers, suitable for JSON Schema validation.
// Unquoted YAML timestamps (e.g. YYYY-MM-DD dates) keep their exact lexical
// string form rather than being coerced to RFC 3339 timestamps.
const (
	maxYAMLDepth      = 128
	maxYAMLNodes      = 100000
	maxYAMLAliasRatio = 10
)

type walkState struct {
	depth       int
	expanded    int
	sourceNodes int
	active      map[*yaml.Node]bool
}

func (s *walkState) enter(n *yaml.Node) error {
	if s.active[n] {
		return fmt.Errorf("yaml: alias cycle detected")
	}
	if s.depth >= maxYAMLDepth {
		return fmt.Errorf("yaml: document nesting exceeds %d levels", maxYAMLDepth)
	}
	s.depth++
	s.active[n] = true
	s.expanded++
	if s.expanded > maxYAMLNodes {
		return fmt.Errorf("yaml: expanded document exceeds %d nodes", maxYAMLNodes)
	}
	if s.sourceNodes > 0 && s.expanded > maxYAMLAliasRatio*s.sourceNodes {
		return fmt.Errorf("yaml: alias expansion exceeds %d times the source node count", maxYAMLAliasRatio)
	}
	return nil
}

func (s *walkState) leave(n *yaml.Node) {
	delete(s.active, n)
	s.depth--
}

func countSourceNodes(n *yaml.Node, seen map[*yaml.Node]bool) int {
	if n == nil || seen[n] {
		return 0
	}
	seen[n] = true
	count := 1
	if n.Kind == yaml.AliasNode {
		return count
	}
	for _, child := range n.Content {
		count += countSourceNodes(child, seen)
	}
	return count
}

func ToJSONValue(data []byte) (any, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return nil, fmt.Errorf("document is empty")
	}
	root := doc.Content[0]
	state := &walkState{
		sourceNodes: countSourceNodes(root, map[*yaml.Node]bool{}),
		active:      map[*yaml.Node]bool{},
	}
	normalized, err := nodeToValue(root, state)
	if err != nil {
		return nil, err
	}
	if normalized == nil {
		return nil, fmt.Errorf("document is empty")
	}
	return normalized, nil
}

func nodeToValue(n *yaml.Node, state *walkState) (any, error) {
	if n == nil {
		return nil, nil
	}
	if err := state.enter(n); err != nil {
		return nil, err
	}
	defer state.leave(n)
	if n.Kind == yaml.AliasNode {
		if n.Alias == nil {
			return nil, nil
		}
		return nodeToValue(n.Alias, state)
	}
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) == 0 {
			return nil, nil
		}
		return nodeToValue(n.Content[0], state)
	case yaml.MappingNode:
		out := make(map[string]any, len(n.Content)/2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, err := nodeToValue(n.Content[i], state)
			if err != nil {
				return nil, err
			}
			key, ok := k.(string)
			if !ok {
				return nil, fmt.Errorf("mapping key %v is not a string", k)
			}
			val, err := nodeToValue(n.Content[i+1], state)
			if err != nil {
				return nil, err
			}
			out[key] = val
		}
		return out, nil
	case yaml.SequenceNode:
		out := make([]any, len(n.Content))
		for i, item := range n.Content {
			v, err := nodeToValue(item, state)
			if err != nil {
				return nil, err
			}
			out[i] = v
		}
		return out, nil
	case yaml.ScalarNode:
		switch n.ShortTag() {
		case "!!str", "!!timestamp":
			return n.Value, nil
		case "!!null":
			return nil, nil
		}
		var v any
		if err := n.Decode(&v); err != nil {
			return nil, err
		}
		switch x := v.(type) {
		case int:
			return json.Number(strconv.Itoa(x)), nil
		case int64:
			return json.Number(strconv.FormatInt(x, 10)), nil
		case uint64:
			return json.Number(strconv.FormatUint(x, 10)), nil
		case float64:
			if math.IsNaN(x) || math.IsInf(x, 0) {
				return nil, fmt.Errorf("json: unsupported value: %v", x)
			}
			return json.Number(strconv.FormatFloat(x, 'g', -1, 64)), nil
		case time.Time:
			return x.Format(time.RFC3339Nano), nil
		default:
			return v, nil
		}
	default:
		return nil, nil
	}
}

// DecodeMapping parses a YAML mapping into a JSON-compatible map.
func DecodeMapping(data []byte) (map[string]any, error) {
	value, err := ToJSONValue(data)
	if err != nil {
		return nil, err
	}
	m, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("document is not a YAML mapping")
	}
	return m, nil
}

// SetMappingString sets a top-level string field of a YAML document while
// keeping the node order and comments as far as yaml.v3 keeps them.
func SetMappingString(data []byte, key, value string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 {
		return nil, fmt.Errorf("document is empty")
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("document is not a YAML mapping")
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == key {
			root.Content[i+1].Kind = yaml.ScalarNode
			root.Content[i+1].Tag = "!!str"
			root.Content[i+1].Value = value
			root.Content[i+1].Style = 0
			return encodeNode(&doc)
		}
	}
	root.Content = append(root.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value},
	)
	return encodeNode(&doc)
}

func encodeNode(doc *yaml.Node) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
