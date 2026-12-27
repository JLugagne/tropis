package app

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"

	"github.com/JLugagne/tropis/internal/cli/domain"
)

const (
	checksumsAssetName = "checksums.txt"
	maxBinaryBytes     = 200 << 20 // 200 MiB decompression cap
)

// Version returns the running tropis binary version.
func (a *App) Version(_ context.Context) domain.VersionInfo {
	return domain.VersionInfo{Version: a.version}
}

// Upgrade checks GitHub Releases, verifies SHA-256 checksums and atomically
// replaces the current executable when an upgrade is needed.
func (a *App) Upgrade(ctx context.Context, in domain.UpgradeInput) (*domain.UpgradeReport, error) {
	if a.upgrader == nil {
		return nil, domain.Wrap(domain.ErrUpgradeFailed, "UPGRADER_UNAVAILABLE", "the self-upgrader is not configured")
	}

	reqTag := normalizeTag(in.Version)
	release, err := a.upgrader.FetchRelease(ctx, reqTag)
	if err != nil {
		return nil, err
	}
	if release == nil || strings.TrimSpace(release.TagName) == "" {
		return nil, errors.Join(domain.ErrReleaseNotFound, errors.New("release tag is empty"))
	}

	execPath, err := a.upgrader.CurrentExecutable()
	if err != nil {
		return nil, errors.Join(domain.ErrUpgradeFailed, err)
	}

	target := strings.TrimSpace(release.TagName)
	available := isUpdateAvailable(a.version, target, reqTag != "")
	report := &domain.UpgradeReport{
		CurrentVersion:  a.version,
		TargetVersion:   target,
		UpdateAvailable: available,
		Upgraded:        false,
		Path:            execPath,
	}

	if in.Check || (!available && !in.Force) {
		return report, nil
	}

	goos, goarch := a.upgrader.Platform()
	archiveName, binaryName := releaseFileNames(target, goos, goarch)

	archiveAsset, ok := findAsset(release.Assets, archiveName)
	if !ok {
		return nil, errors.Join(domain.ErrReleaseNotFound, fmt.Errorf("release %s has no asset %s", target, archiveName))
	}
	checksumsAsset, ok := findAsset(release.Assets, checksumsAssetName)
	if !ok {
		return nil, errors.Join(domain.ErrChecksumFailed, fmt.Errorf("release %s lacks %s", target, checksumsAssetName))
	}

	checksumsBytes, err := a.upgrader.Download(ctx, checksumsAsset.DownloadURL)
	if err != nil {
		return nil, errors.Join(domain.ErrChecksumFailed, err)
	}
	expectedHash, ok := parseChecksum(checksumsBytes, archiveName)
	if !ok {
		return nil, errors.Join(domain.ErrChecksumFailed, fmt.Errorf("%s has no SHA-256 entry for %s", checksumsAssetName, archiveName))
	}

	archiveBytes, err := a.upgrader.Download(ctx, archiveAsset.DownloadURL)
	if err != nil {
		return nil, err
	}
	actualSum := sha256.Sum256(archiveBytes)
	actualHash := hex.EncodeToString(actualSum[:])
	if subtle.ConstantTimeCompare([]byte(actualHash), []byte(expectedHash)) != 1 {
		return nil, errors.Join(domain.ErrChecksumFailed, fmt.Errorf("expected SHA-256 %s for %s, got %s", expectedHash, archiveName, actualHash))
	}

	var binaryBytes []byte
	if strings.HasSuffix(archiveName, ".zip") {
		binaryBytes, err = extractFromZip(archiveBytes, binaryName)
	} else {
		binaryBytes, err = extractFromTarGz(archiveBytes, binaryName)
	}
	if err != nil {
		return nil, errors.Join(domain.ErrUpgradeFailed, err)
	}

	if err := a.upgrader.ReplaceExecutable(execPath, binaryBytes); err != nil {
		return nil, errors.Join(domain.ErrUpgradeFailed, err)
	}

	report.Upgraded = true
	return report, nil
}

func normalizeTag(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if !strings.HasPrefix(s, "v") {
		return "v" + s
	}
	return s
}

func releaseFileNames(tag, goos, goarch string) (archiveName, binaryName string) {
	ver := strings.TrimPrefix(tag, "v")
	if goos == "windows" {
		return fmt.Sprintf("tropis_%s_%s_%s.zip", ver, goos, goarch), "tropis.exe"
	}
	return fmt.Sprintf("tropis_%s_%s_%s.tar.gz", ver, goos, goarch), "tropis"
}

func findAsset(assets []domain.ReleaseAsset, name string) (domain.ReleaseAsset, bool) {
	for _, asset := range assets {
		if asset.Name == name {
			return asset, true
		}
	}
	return domain.ReleaseAsset{}, false
}

func parseChecksum(data []byte, filename string) (string, bool) {
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		digest := strings.ToLower(fields[0])
		name := strings.TrimPrefix(fields[1], "*")
		if name != filename && path.Base(name) != filename {
			continue
		}
		if len(digest) != 64 {
			continue
		}
		if _, err := hex.DecodeString(digest); err != nil {
			continue
		}
		return digest, true
	}
	return "", false
}

func extractFromTarGz(archive []byte, binaryName string) ([]byte, error) {
	gr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("open gzip archive: %w", err)
	}
	defer func() { _ = gr.Close() }()

	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read tar archive: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if !safeArchiveEntryMatches(hdr.Name, binaryName) {
			continue
		}
		data, err := readBounded(tr, maxBinaryBytes)
		if err != nil {
			return nil, err
		}
		return data, nil
	}
	return nil, fmt.Errorf("archive does not contain %s", binaryName)
}

func extractFromZip(archive []byte, binaryName string) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("open zip archive: %w", err)
	}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !safeArchiveEntryMatches(f.Name, binaryName) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("open zip entry %s: %w", f.Name, err)
		}
		data, readErr := readBounded(rc, maxBinaryBytes)
		_ = rc.Close()
		if readErr != nil {
			return nil, readErr
		}
		return data, nil
	}
	return nil, fmt.Errorf("archive does not contain %s", binaryName)
}

func safeArchiveEntryMatches(entryName, binaryName string) bool {
	cleaned := strings.ReplaceAll(entryName, "\\", "/")
	if strings.HasPrefix(cleaned, "/") {
		return false
	}
	for _, seg := range strings.Split(cleaned, "/") {
		if seg == ".." {
			return false
		}
	}
	return path.Base(cleaned) == binaryName
}

func readBounded(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("extracted binary exceeds %d byte limit", limit)
	}
	return data, nil
}

type semver struct {
	major int
	minor int
	patch int
	pre   string
}

func parseSemver(raw string) (semver, bool) {
	s := strings.TrimSpace(strings.TrimPrefix(raw, "v"))
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	var pre string
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return semver{}, false
	}
	maj, err1 := strconv.Atoi(parts[0])
	min, err2 := strconv.Atoi(parts[1])
	pat, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil || maj < 0 || min < 0 || pat < 0 {
		return semver{}, false
	}
	return semver{major: maj, minor: min, patch: pat, pre: pre}, true
}

func compareSemver(a, b semver) int {
	if a.major != b.major {
		return cmpInt(a.major, b.major)
	}
	if a.minor != b.minor {
		return cmpInt(a.minor, b.minor)
	}
	if a.patch != b.patch {
		return cmpInt(a.patch, b.patch)
	}
	switch {
	case a.pre == "" && b.pre != "":
		return 1
	case a.pre != "" && b.pre == "":
		return -1
	default:
		return strings.Compare(a.pre, b.pre)
	}
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func isUpdateAvailable(current, target string, explicitTarget bool) bool {
	curNorm := normalizeTag(current)
	tgtNorm := normalizeTag(target)
	if explicitTarget {
		return curNorm != tgtNorm
	}
	curVer, curOK := parseSemver(current)
	tgtVer, tgtOK := parseSemver(target)
	if !curOK {
		return true
	}
	if !tgtOK {
		return curNorm != tgtNorm
	}
	return compareSemver(tgtVer, curVer) > 0
}
