// Package schema compiles the JSON Schemas of a tropis repository and validates
// decoded YAML documents against them.
package schema

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Names lists every schema file that a tropis repository contains.
var Names = []string{
	"config", "domain", "glossary", "rule", "ingress", "decision", "inbox", "comment",
}

// Problem is one schema violation.
type Problem struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

// Validator holds compiled schemas keyed by their short name.
type Validator struct {
	schemas map[string]*jsonschema.Schema
}

func schemaURL(name string) string {
	return "https://tropis.local/schema/" + name + ".json"
}

type restrictedLoader struct {
	docs map[string]any
}

func (l restrictedLoader) Load(url string) (any, error) {
	if doc, ok := l.docs[url]; ok {
		return doc, nil
	}
	return nil, fmt.Errorf("schema loader: unsupported schema URL %q", url)
}

var (
	printer       = message.NewPrinter(language.English)
	compiledCache sync.Map // [32]byte sha256 -> *Validator
)

// Load reads and compiles <dir>/<name>.json for each schema name.
func Load(dir string) (*Validator, error) {
	files := make(map[string][]byte, len(Names))
	for _, name := range Names {
		path := filepath.Join(dir, name+".json")
		data, err := os.ReadFile(path) //nolint:gosec // schema files are loaded from the configured schema directory
		if err != nil {
			return nil, fmt.Errorf("schema %s: %w", path, err)
		}
		files[name] = data
	}
	return CompileBytes(files)
}

func schemaFingerprint(files map[string][]byte) ([32]byte, string, bool) {
	h := sha256.New()
	var lenBuf [8]byte
	for _, name := range Names {
		data, ok := files[name]
		if !ok {
			return [32]byte{}, name, false
		}
		binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(name)))
		_, _ = h.Write(lenBuf[:])
		_, _ = h.Write([]byte(name))
		binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(data)))
		_, _ = h.Write(lenBuf[:])
		_, _ = h.Write(data)
	}
	var sum [32]byte
	h.Sum(sum[:0])
	return sum, "", true
}

// CompileBytes compiles the schema files keyed by schema name. Every schema in
// Names must be present.
func CompileBytes(files map[string][]byte) (*Validator, error) {
	key, missing, ok := schemaFingerprint(files)
	if !ok {
		return nil, fmt.Errorf("schema %s: %w", missing, ErrMissingSchema)
	}
	if cached, found := compiledCache.Load(key); found {
		return cached.(*Validator), nil
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	docs := make(map[string]any, len(Names))
	for _, name := range Names {
		data := files[name]
		doc, err := jsonschema.UnmarshalJSON(strings.NewReader(string(data)))
		if err != nil {
			return nil, fmt.Errorf("schema %s: %w", name, err)
		}
		if err := compiler.AddResource(schemaURL(name), doc); err != nil {
			return nil, fmt.Errorf("schema %s: %w", name, err)
		}
		docs[schemaURL(name)] = doc
	}
	compiler.UseLoader(restrictedLoader{docs: docs})
	v := &Validator{schemas: make(map[string]*jsonschema.Schema, len(Names))}
	for _, name := range Names {
		sch, err := compiler.Compile(schemaURL(name))
		if err != nil {
			return nil, fmt.Errorf("schema %s: %w", name, err)
		}
		v.schemas[name] = sch
	}
	actual, _ := compiledCache.LoadOrStore(key, v)
	return actual.(*Validator), nil
}

// ErrMissingSchema is returned when a schema file is absent.
var ErrMissingSchema = errors.New("schema file is absent")

// Has reports whether name is a known schema.
func (v *Validator) Has(name string) bool {
	_, ok := v.schemas[name]
	return ok
}

// Validate validates doc against the named schema and returns every leaf
// violation in a stable order.
func (v *Validator) Validate(name string, doc any) []Problem {
	sch, ok := v.schemas[name]
	if !ok {
		return []Problem{{Message: "unknown schema " + name}}
	}
	err := sch.Validate(doc)
	if err == nil {
		return nil
	}
	var verr *jsonschema.ValidationError
	if !errors.As(err, &verr) {
		return []Problem{{Message: err.Error()}}
	}
	var out []Problem
	collect(verr, &out)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Field != out[j].Field {
			return out[i].Field < out[j].Field
		}
		return out[i].Message < out[j].Message
	})
	return out
}

func collect(e *jsonschema.ValidationError, out *[]Problem) {
	if len(e.Causes) > 0 {
		for _, c := range e.Causes {
			collect(c, out)
		}
		return
	}
	*out = append(*out, Problem{
		Field:   fieldPath(e.InstanceLocation),
		Message: e.ErrorKind.LocalizedString(printer),
	})
}

func fieldPath(loc []string) string {
	var b strings.Builder
	for _, seg := range loc {
		if _, err := strconv.Atoi(seg); err == nil {
			b.WriteString("[" + seg + "]")
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(seg)
	}
	return b.String()
}
