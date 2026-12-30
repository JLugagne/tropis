// Package yamlrepo implements the tropisrepo persistence port on YAML files in
// the repository. It writes files atomically inside the configured roots.
package yamlrepo

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/JLugagne/tropis/internal/model/domain"
	"github.com/JLugagne/tropis/internal/model/domain/repositories/tropisrepo"
	"github.com/JLugagne/tropis/internal/pkg/atomicfile"
	"github.com/JLugagne/tropis/internal/pkg/reqcache"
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
	type docEntry struct {
		absPath string
		relRepo string
		kind    string
	}
	var entries []docEntry
	walkErr := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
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
		entries = append(entries, docEntry{absPath: path, relRepo: relRepo, kind: kind})
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	if len(entries) == 0 {
		return nil, nil
	}
	docs := make([]tropisrepo.Document, len(entries))
	readOne := func(e docEntry) tropisrepo.Document {
		raw, rerr := os.ReadFile(e.absPath) //nolint:gosec // path comes from WalkDir under the resolved confined tropis root
		if rerr != nil {
			return tropisrepo.Document{Kind: e.kind, Path: e.relRepo, DecodeErr: rerr}
		}
		return decodeDocument(e.kind, e.relRepo, raw)
	}
	if len(entries) < 16 {
		for i, e := range entries {
			if cerr := ctx.Err(); cerr != nil {
				return nil, cerr
			}
			docs[i] = readOne(e)
		}
	} else {
		workers := min(max(runtime.GOMAXPROCS(0), 1), 8, len(entries))
		jobs := make(chan int, workers*2)
		var wg sync.WaitGroup
		wg.Add(workers)
		for range workers {
			go func() {
				defer wg.Done()
				for idx := range jobs {
					if ctx.Err() != nil {
						continue
					}
					docs[idx] = readOne(entries[idx])
				}
			}()
		}
		for i := range entries {
			if cerr := ctx.Err(); cerr != nil {
				close(jobs)
				wg.Wait()
				return nil, cerr
			}
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		if cerr := ctx.Err(); cerr != nil {
			return nil, cerr
		}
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
	if !filepath.IsLocal(clean) {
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
	cfg, err := reqcache.GetOrLoad(ctx, "yamlrepo.config:"+r.root, func() (domain.Config, error) {
		doc, lerr := r.LoadConfig(ctx)
		if lerr != nil {
			return domain.DefaultConfig(), nil
		}
		c := doc.Config
		def := domain.DefaultConfig()
		if c.Root == "" {
			c.Root = def.Root
		}
		if c.Scan.Exclude == nil {
			c.Scan.Exclude = def.Scan.Exclude
		}
		return c, nil
	})
	if err != nil {
		return domain.DefaultConfig()
	}
	return cfg
}

func hasGitSegment(rel string) bool {
	for seg := range strings.SplitSeq(rel, "/") {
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
			for seg := range strings.SplitSeq(rel, "/") {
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
