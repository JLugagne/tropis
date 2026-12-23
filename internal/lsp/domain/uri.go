package domain

import (
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
)

// PathToFileURI converts a local path to an absolute file:// URI.
func PathToFileURI(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = p
	}
	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(filepath.Clean(abs))}).String()
}

// FileURIToPath converts a file:// document URI to a local path. It returns
// false for a non-file URI or a URI with unsupported components.
func FileURIToPath(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "file") {
		return "", false
	}
	if u.Opaque != "" || u.User != nil {
		return "", false
	}
	if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
		return "", false
	}
	if u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", false
	}
	p := u.Path
	if p == "" || strings.ContainsRune(p, '\x00') {
		return "", false
	}
	escaped := strings.ToLower(u.EscapedPath())
	if strings.Contains(escaped, "%2f") || strings.Contains(escaped, "%5c") {
		return "", false
	}
	if !strings.HasPrefix(p, "/") {
		return "", false
	}
	if runtime.GOOS == "windows" && len(p) >= 3 &&
		((p[1] >= 'a' && p[1] <= 'z') || (p[1] >= 'A' && p[1] <= 'Z')) &&
		p[2] == ':' {
		p = p[1:]
	}
	return filepath.FromSlash(p), true
}
