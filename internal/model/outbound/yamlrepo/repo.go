// Package yamlrepo implements the tropisrepo persistence port on YAML files in
// the repository. It writes files atomically inside the configured roots.
package yamlrepo

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/repositories/tropisrepo"
	"github.com/JLugagne/tropis/internal/pkg/atomicfile"
	"github.com/JLugagne/tropis/internal/pkg/yamlutil"
)

type repository struct {
	root string // canonical absolute repository root
}

// New returns the YAML repository confined to repoRoot.
// @implements(MDL-FILE-001#1ee50090)
func New(repoRoot string) tropisrepo.Repository {
	root, err := atomicfile.ResolveRoot(repoRoot)
	if err != nil {
		root = repoRoot
	}
	return &repository{root: root}
}

func (r *repository) LoadConfig(ctx context.Context) (tropisrepo.ConfigDocument, error) {
	path, err := atomicfile.ResolveWithin(r.root, ".tropis.yaml")
	if err != nil {
		return tropisrepo.ConfigDocument{}, err
	}
	raw, err := os.ReadFile(path) //nolint:gosec // path is resolved and confined to the repository root
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return tropisrepo.ConfigDocument{}, domain.ErrConfigMissing
		}
		return tropisrepo.ConfigDocument{}, errors.Join(domain.ErrConfigMissing, err)
	}
	doc := tropisrepo.ConfigDocument{Raw: raw, Config: domain.DefaultConfig()}
	value, err := yamlutil.ToJSONValue(raw)
	if err != nil {
		doc.DecodeErr = err
		return doc, nil
	}
	cfg, err := domain.ParseConfigValue(value)
	if err != nil {
		doc.DecodeErr = err
		return doc, nil
	}
	doc.Config = cfg
	return doc, nil
}

func (r *repository) ReadSchemas(ctx context.Context, tropisRoot string) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, name := range []string{"config", "domain", "glossary", "rule", "ingress", "decision", "inbox", "comment"} {
		rel := tropisRoot + "/schema/" + name + ".json"
		path, err := atomicfile.ResolveWithin(r.root, rel)
		if err != nil {
			return nil, errors.Join(domain.ErrSchemaMissing, err)
		}
		data, err := os.ReadFile(path) //nolint:gosec // path is resolved and confined to the tropis root
		if err != nil {
			return nil, errors.Join(domain.ErrSchemaMissing, err)
		}
		if !isWithinTropisRoot(r.root, tropisRoot, path) {
			return nil, domain.ErrSchemaMissing
		}
		out[name] = data
	}
	return out, nil
}

func (r *repository) List(ctx context.Context, tropisRoot string) ([]tropisrepo.Document, error) {
	rootPath, err := atomicfile.ResolveWithin(r.root, tropisRoot)
	if err != nil {
		return nil, err
	}
	var docs []tropisrepo.Document
	walkErr := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 || !d.Type().IsRegular() {
			return nil
		}
		relToTropis, err := filepath.Rel(rootPath, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(relToTropis)
		kind := classify(relSlash)
		if kind == "" {
			return nil
		}
		relRepo := tropisRoot + "/" + relSlash
		if hasGitSegment(relRepo) {
			return nil
		}
		resolved, err := atomicfile.ResolveWithin(r.root, relRepo)
		if err != nil {
			docs = append(docs, tropisrepo.Document{Kind: kind, Path: relRepo, DecodeErr: err})
			return nil
		}
		if resolved != path || !atomicfile.Within(rootPath, resolved) {
			return nil
		}
		raw, err := os.ReadFile(resolved) //nolint:gosec // resolved is confined to the tropis root
		if err != nil {
			docs = append(docs, tropisrepo.Document{Kind: kind, Path: relRepo, DecodeErr: err})
			return nil
		}
		doc := decodeDocument(kind, relRepo, raw)
		docs = append(docs, doc)
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].Path < docs[j].Path })
	return docs, nil
}

func decodeDocument(kind, relPath string, raw []byte) tropisrepo.Document {
	doc := tropisrepo.Document{Kind: kind, Path: relPath, Raw: raw}
	switch kind {
	case "rule":
		doc.Rule, doc.DecodeErr = decodeRule(raw)
	case "ingress":
		doc.Ingress, doc.DecodeErr = decodeIngress(raw)
	case "decision":
		doc.Decision, doc.DecodeErr = decodeDecision(raw)
	case "inbox":
		doc.InboxItem, doc.DecodeErr = decodeInboxItem(raw)
	case "comment":
		doc.Comment, doc.DecodeErr = decodeComment(raw)
	case "domain":
		d, err := decodeDomain(raw)
		doc.Domain, doc.DecodeErr = &d, err
	case "glossary":
		g, err := decodeGlossary(raw)
		doc.Glossary, doc.DecodeErr = &g, err
	default:
		doc.DecodeErr = domain.ErrUnknownSchema
	}
	return doc
}

func (r *repository) Decode(ctx context.Context, relToTropis string, raw []byte) (tropisrepo.Document, error) {
	kind := classify(relToTropis)
	if kind == "" {
		return tropisrepo.Document{}, domain.ErrUnknownSchema
	}
	doc := decodeDocument(kind, relToTropis, raw)
	return doc, doc.DecodeErr
}

func (r *repository) FileExists(ctx context.Context, relPath string) (bool, error) {
	clean, err := atomicfile.CleanRelative(relPath)
	if err != nil {
		return false, nil
	}
	if hasGitSegment(clean) {
		return false, nil
	}
	path, err := atomicfile.ResolveWithin(r.root, clean)
	if err != nil {
		return false, nil
	}
	relResolved, err := filepath.Rel(r.root, path)
	if err != nil {
		return false, nil
	}
	relResolvedSlash := filepath.ToSlash(relResolved)
	if relResolvedSlash == "." || strings.HasPrefix(relResolvedSlash, "..") || hasGitSegment(relResolvedSlash) {
		return false, nil
	}
	cfg := r.configOrDefaults(ctx)
	directCandidate := filepath.Clean(filepath.Join(r.root, filepath.FromSlash(clean)))
	isSymlinkAlias := directCandidate != path
	editable := false
	if !isSymlinkAlias {
		if tropisDir, terr := atomicfile.ResolveWithin(r.root, cfg.Root); terr == nil {
			editable = atomicfile.Within(tropisDir, path)
		}
	}
	if !editable && (isExcluded(clean, cfg.Scan.Exclude) || isExcluded(relResolvedSlash, cfg.Scan.Exclude)) {
		return false, nil
	}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	if info.IsDir() || !info.Mode().IsRegular() {
		return false, nil
	}
	return true, nil
}

func (r *repository) configOrDefaults(ctx context.Context) domain.Config {
	doc, err := r.LoadConfig(ctx)
	if err != nil {
		return domain.DefaultConfig()
	}
	cfg := doc.Config
	def := domain.DefaultConfig()
	if cfg.Root == "" {
		cfg.Root = def.Root
	}
	if cfg.Scan.Exclude == nil {
		cfg.Scan.Exclude = def.Scan.Exclude
	}
	return cfg
}

func hasGitSegment(rel string) bool {
	for _, seg := range strings.Split(rel, "/") {
		if strings.EqualFold(seg, ".git") {
			return true
		}
	}
	return false
}

func isExcluded(rel string, excluded []string) bool {
	rel = strings.TrimPrefix(rel, "./")
	for _, pattern := range excluded {
		p := strings.TrimSpace(strings.ReplaceAll(pattern, "\\", "/"))
		p = strings.TrimPrefix(p, "./")
		p = strings.TrimSuffix(p, "/")
		if p == "" {
			continue
		}
		if rel == p || strings.HasPrefix(rel, p+"/") {
			return true
		}
		if !strings.Contains(p, "/") {
			for _, seg := range strings.Split(rel, "/") {
				if seg == p {
					return true
				}
			}
		}
	}
	return false
}

func (r *repository) SaveRule(ctx context.Context, tropisRoot string, rule *domain.Rule) error {
	data, err := encodeRule(rule)
	if err != nil {
		return err
	}
	rel := tropisRoot + "/domains/" + rule.Domain() + "/rules/" + string(rule.ID()) + ".yaml"
	return r.writeWithinTropisRoot(tropisRoot, rel, data)
}

func (r *repository) SaveIngress(ctx context.Context, tropisRoot, domainName string, in *domain.Ingress) error {
	data, err := encodeIngress(in)
	if err != nil {
		return err
	}
	rel := tropisRoot + "/domains/" + domainName + "/ingress/" + string(in.ID()) + ".yaml"
	return r.writeWithinTropisRoot(tropisRoot, rel, data)
}

func (r *repository) SaveDecision(ctx context.Context, tropisRoot string, d *domain.Decision) error {
	data, err := encodeDecision(d)
	if err != nil {
		return err
	}
	rel := tropisRoot + "/decisions/" + string(d.ID()) + ".yaml"
	return r.writeWithinTropisRoot(tropisRoot, rel, data)
}

func (r *repository) SaveInboxItem(ctx context.Context, tropisRoot string, it *domain.InboxItem) error {
	data, err := encodeInboxItem(it)
	if err != nil {
		return err
	}
	rel := tropisRoot + "/inbox/" + string(it.ID()) + ".yaml"
	return r.writeWithinTropisRoot(tropisRoot, rel, data)
}

func (r *repository) SaveComment(ctx context.Context, tropisRoot string, c *domain.Comment) error {
	data, err := encodeComment(c)
	if err != nil {
		return err
	}
	rel := tropisRoot + "/comments/" + string(c.ID()) + ".yaml"
	return r.writeWithinTropisRoot(tropisRoot, rel, data)
}

func (r *repository) SaveDomain(ctx context.Context, tropisRoot string, d domain.DomainDef) error {
	data, err := encodeDomain(d)
	if err != nil {
		return err
	}
	rel := tropisRoot + "/domains/" + d.Domain + "/domain.yaml"
	return r.writeWithinTropisRoot(tropisRoot, rel, data)
}

func (r *repository) SaveGlossary(ctx context.Context, tropisRoot string, g domain.Glossary) error {
	data, err := encodeGlossary(g)
	if err != nil {
		return err
	}
	rel := tropisRoot + "/domains/" + g.Domain + "/glossary.yaml"
	return r.writeWithinTropisRoot(tropisRoot, rel, data)
}

func (r *repository) writeWithinTropisRoot(tropisRoot, relRepo string, data []byte) error {
	return atomicfile.WithLock(atomicfile.RepoLockPath(r.root), func() error {
		tropisRootAbs, err := atomicfile.ResolveWithin(r.root, tropisRoot)
		if err != nil {
			return err
		}
		target, err := atomicfile.ResolveWithin(r.root, relRepo)
		if err != nil {
			return err
		}
		if !atomicfile.Within(tropisRootAbs, target) {
			return atomicfile.ErrOutsideRoot
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil { //nolint:gosec // specification directories match the repository layout
			return err
		}
		return atomicfile.WriteFile(target, data)
	})
}

func isWithinTropisRoot(repoRoot, tropisRoot, path string) bool {
	rootAbs, err := atomicfile.ResolveWithin(repoRoot, tropisRoot)
	if err != nil {
		return false
	}
	return atomicfile.Within(rootAbs, path)
}
