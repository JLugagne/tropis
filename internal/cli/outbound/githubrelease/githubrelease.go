// Package githubrelease implements the CLI upgrade outbound port against
// GitHub Releases over HTTPS with atomic local binary replacement.
package githubrelease

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/JLugagne/tropis/internal/cli/domain"
	"github.com/JLugagne/tropis/internal/cli/domain/upgradeport"
)

const (
	defaultAPIBaseURL = "https://api.github.com"
	defaultOwner      = "JLugagne"
	defaultRepo       = "tropis"
	defaultTimeout    = 5 * time.Minute
	maxDownloadBytes  = 200 << 20 // 200 MiB download cap
	maxRedirects      = 10
	githubAPIVersion  = "2022-11-28"
	defaultUserAgent  = "tropis-upgrader"
)

var defaultAllowedHosts = []string{
	"api.github.com",
	"github.com",
	"objects.githubusercontent.com",
	"release-assets.githubusercontent.com",
	"codeload.github.com",
}

// Options configures the GitHub Releases upgrader adapter.
type Options struct {
	APIBaseURL   string
	Owner        string
	Repo         string
	Token        string
	UserAgent    string
	HTTPClient   *http.Client
	AllowedHosts []string
}

type client struct {
	apiBaseURL   string
	apiHost      string
	owner        string
	repo         string
	token        string
	userAgent    string
	httpClient   *http.Client
	allowedHosts map[string]struct{}
}

// New constructs an upgradeport.Upgrader backed by GitHub Releases over HTTPS.
func New(opts Options) upgradeport.Upgrader {
	apiBase := strings.TrimRight(strings.TrimSpace(opts.APIBaseURL), "/")
	if apiBase == "" {
		apiBase = defaultAPIBaseURL
	}
	owner := strings.TrimSpace(opts.Owner)
	if owner == "" {
		owner = defaultOwner
	}
	repo := strings.TrimSpace(opts.Repo)
	if repo == "" {
		repo = defaultRepo
	}
	ua := strings.TrimSpace(opts.UserAgent)
	if ua == "" {
		ua = defaultUserAgent
	}

	hosts := opts.AllowedHosts
	if len(hosts) == 0 {
		hosts = defaultAllowedHosts
	}
	allowed := make(map[string]struct{}, len(hosts))
	for _, h := range hosts {
		h = strings.ToLower(strings.TrimSpace(h))
		if h != "" {
			allowed[h] = struct{}{}
		}
	}

	var apiHost string
	if parsed, err := url.Parse(apiBase); err == nil {
		apiHost = strings.ToLower(parsed.Hostname())
	}

	var baseClient http.Client
	if opts.HTTPClient != nil {
		baseClient = *opts.HTTPClient
	} else {
		baseClient = http.Client{Timeout: defaultTimeout}
	}

	c := &client{
		apiBaseURL:   apiBase,
		apiHost:      apiHost,
		owner:        owner,
		repo:         repo,
		token:        strings.TrimSpace(opts.Token),
		userAgent:    ua,
		allowedHosts: allowed,
	}

	baseClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= maxRedirects {
			return errors.Join(domain.ErrUpgradeFailed, errors.New("too many redirects"))
		}
		if err := c.validateURL(req.URL); err != nil {
			return err
		}
		// Never forward Authorization to a different host (e.g. CDN/S3 redirects).
		if len(via) > 0 && !strings.EqualFold(req.URL.Hostname(), via[0].URL.Hostname()) {
			req.Header.Del("Authorization")
		}
		return nil
	}
	c.httpClient = &baseClient
	return c
}

type ghReleasePayload struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func (c *client) FetchRelease(ctx context.Context, version string) (*domain.Release, error) {
	endpoint := fmt.Sprintf("%s/repos/%s/%s/releases/latest", c.apiBaseURL, url.PathEscape(c.owner), url.PathEscape(c.repo))
	if strings.TrimSpace(version) != "" {
		endpoint = fmt.Sprintf("%s/repos/%s/%s/releases/tags/%s", c.apiBaseURL, url.PathEscape(c.owner), url.PathEscape(c.repo), url.PathEscape(version))
	}

	parsed, err := url.Parse(endpoint)
	if err != nil {
		return nil, errors.Join(domain.ErrUpgradeFailed, err)
	}
	if err := c.validateURL(parsed); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, errors.Join(domain.ErrUpgradeFailed, err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", githubAPIVersion)
	req.Header.Set("User-Agent", c.userAgent)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, wrapHTTPError(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.Join(domain.ErrReleaseNotFound, fmt.Errorf("github release not found (HTTP 404)"))
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.Join(domain.ErrUpgradeFailed, fmt.Errorf("github releases API returned HTTP %d", resp.StatusCode))
	}

	body, err := readLimited(resp.Body, 4<<20)
	if err != nil {
		return nil, errors.Join(domain.ErrUpgradeFailed, err)
	}

	var payload ghReleasePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, errors.Join(domain.ErrUpgradeFailed, fmt.Errorf("decode github release response: %w", err))
	}

	assets := make([]domain.ReleaseAsset, 0, len(payload.Assets))
	for _, a := range payload.Assets {
		assets = append(assets, domain.ReleaseAsset{
			Name:        a.Name,
			DownloadURL: a.BrowserDownloadURL,
		})
	}
	return &domain.Release{
		TagName: payload.TagName,
		Assets:  assets,
	}, nil
}

func (c *client) Download(ctx context.Context, rawURL string) ([]byte, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, errors.Join(domain.ErrInsecureURL, err)
	}
	if err := c.validateURL(parsed); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, errors.Join(domain.ErrUpgradeFailed, err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	if c.token != "" && strings.EqualFold(parsed.Hostname(), c.apiHost) {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, wrapHTTPError(err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.Join(domain.ErrReleaseNotFound, fmt.Errorf("release asset not found (HTTP 404)"))
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.Join(domain.ErrUpgradeFailed, fmt.Errorf("asset download returned HTTP %d", resp.StatusCode))
	}

	data, err := readLimited(resp.Body, maxDownloadBytes)
	if err != nil {
		return nil, errors.Join(domain.ErrUpgradeFailed, err)
	}
	return data, nil
}

func (c *client) CurrentExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return exe, nil
	}
	return resolved, nil
}

func (c *client) ReplaceExecutable(execPath string, binary []byte) error {
	mode := os.FileMode(0o755)
	if info, err := os.Stat(execPath); err == nil {
		mode = info.Mode().Perm()
		if runtime.GOOS != "windows" && mode&0o100 == 0 {
			mode |= 0o755
		}
	}

	dir := filepath.Dir(execPath)
	tmp, err := os.CreateTemp(dir, ".tropis-upgrade-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(binary); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, execPath); err != nil {
		if runtime.GOOS == "windows" {
			backup := execPath + ".old"
			_ = os.Remove(backup)
			if bErr := os.Rename(execPath, backup); bErr == nil {
				if rErr := os.Rename(tmpName, execPath); rErr == nil {
					_ = os.Remove(backup)
					return nil
				}
				_ = os.Rename(backup, execPath)
			}
		}
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

func (c *client) Platform() (goos, goarch string) {
	return runtime.GOOS, runtime.GOARCH
}

func (c *client) validateURL(u *url.URL) error {
	if u == nil || !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" {
		return errors.Join(domain.ErrInsecureURL, fmt.Errorf("refusing non-HTTPS URL %q", u))
	}
	host := strings.ToLower(u.Hostname())
	if _, ok := c.allowedHosts[host]; !ok {
		return errors.Join(domain.ErrInsecureURL, fmt.Errorf("refusing untrusted host %q", host))
	}
	return nil
}

func wrapHTTPError(err error) error {
	if errors.Is(err, domain.ErrInsecureURL) || errors.Is(err, domain.ErrUpgradeFailed) {
		return err
	}
	return errors.Join(domain.ErrUpgradeFailed, err)
}

func readLimited(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("response exceeds %d byte limit", limit)
	}
	return data, nil
}
