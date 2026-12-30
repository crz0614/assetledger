package audit

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/crz0614/assetledger/internal/deps"
	"github.com/crz0614/assetledger/internal/fonts"
	"github.com/crz0614/assetledger/internal/hashutil"
	"github.com/crz0614/assetledger/internal/ledger"
	"github.com/crz0614/assetledger/internal/media"
	"github.com/crz0614/assetledger/internal/model"
	"github.com/crz0614/assetledger/internal/webscan"
)

const (
	Version       = "0.1.0"
	maxFileBytes  = 32 << 20
	maxZipBytes   = 200 << 20
	maxFiles      = 8000
	httpTimeout   = 20 * time.Second
	maxFetchBytes = 20 << 20
)

type collected struct {
	Path string
	Data []byte
}

// Scan audits a local directory, file, ZIP archive, or live URL.
func Scan(opts model.ScanOptions) (*model.Report, error) {
	if opts.Lang == "" {
		opts.Lang = model.LangBilingual
	}
	if opts.Brand == "" {
		opts.Brand = "AssetLedger"
	}
	led, err := ledger.Load(opts.LedgerPath)
	if err != nil {
		return nil, err
	}

	rep := &model.Report{
		Tool:       "AssetLedger",
		Version:    Version,
		Target:     opts.Target,
		ScannedAt:  time.Now().UTC(),
		Brand:      opts.Brand,
		Client:     opts.Client,
		Lang:       opts.Lang,
		LedgerPath: opts.LedgerPath,
	}

	target := strings.TrimSpace(opts.Target)
	if target == "" {
		return nil, fmt.Errorf("scan target is required")
	}

	var files []collected
	switch {
	case isURL(target):
		rep.TargetKind = "url"
		files, err = collectURL(target)
	default:
		st, statErr := os.Stat(target)
		if statErr != nil {
			return nil, statErr
		}
		if st.IsDir() {
			rep.TargetKind = "directory"
			files, err = collectDir(target)
		} else if isZipPath(target) || looksLikeZipFile(target) {
			rep.TargetKind = "zip"
			files, err = collectZipFile(target)
		} else {
			rep.TargetKind = "file"
			files, err = collectSingle(target)
		}
	}
	if err != nil {
		return nil, err
	}

	findings, manifest := auditFiles(files, led)
	sortFindings(findings)
	sortManifest(manifest)
	rep.Findings = findings
	rep.Manifest = manifest
	for _, f := range findings {
		rep.Counts.Add(f.Bucket)
		if f.GDPR {
			rep.Counts.GDPR++
		}
	}
	rep.Verdict = model.VerdictFromCounts(rep.Counts)
	if len(findings) == 0 {
		rep.Notes = append(rep.Notes, "No fonts, images, remote font CDNs, or dependency manifests were found.")
	}
	return rep, nil
}

func auditFiles(files []collected, led *ledger.File) ([]model.Finding, []model.ManifestEntry) {
	var findings []model.Finding
	var manifest []model.ManifestEntry
	seenRemote := map[string]bool{}

	addRemote := func(ref webscan.Ref) {
		if !ref.Remote && !ref.Google && !ref.CDN {
			return
		}
		if ref.Kind != "font" && ref.Kind != "stylesheet" && ref.Kind != "import" && ref.Kind != "image" {
			if !(ref.Google || ref.CDN) {
				return
			}
		}
		key := ref.URL + "|" + ref.Source
		if seenRemote[key] {
			return
		}
		seenRemote[key] = true
		findings = append(findings, classifyRemote(ref))
	}

	for _, file := range files {
		name := file.Path
		sum := hashutil.SHA256Bytes(file.Data)
		lower := strings.ToLower(name)

		switch {
		case fonts.IsFontFile(name) || fonts.DetectFormat(file.Data, name) != fonts.FormatUnknown:
			info, err := fonts.Parse(file.Data, name)
			if err != nil {
				info = &fonts.Info{Format: fonts.DetectFormat(file.Data, name), Partial: true}
			}
			f := classifyFont(name, sum, info, led)
			findings = append(findings, f)
			manifest = append(manifest, model.ManifestEntry{Path: name, Kind: model.KindFont, SHA256: sum, Bucket: f.Bucket, Size: int64(len(file.Data))})
		case media.IsImageFile(name) || media.DetectFormat(file.Data, name) != "":
			info := media.Parse(file.Data, name)
			f := classifyImage(name, sum, info, led)
			findings = append(findings, f)
			manifest = append(manifest, model.ManifestEntry{Path: name, Kind: model.KindImage, SHA256: sum, Bucket: f.Bucket, Size: int64(len(file.Data))})
		}

		if webscan.IsHTML(name) || looksLikeHTML(file.Data, lower) {
			for _, ref := range webscan.ScanHTML(string(file.Data), name) {
				addRemote(ref)
			}
		}
		if webscan.IsCSS(name) || looksLikeCSS(file.Data, lower) {
			for _, ref := range webscan.ScanCSS(string(file.Data), name) {
				addRemote(ref)
			}
		}
		if deps.IsManifest(name) {
			for _, item := range deps.ScanFile(name, file.Data) {
				findings = append(findings, classifyDep(item))
			}
		}
	}
	return findings, manifest
}

func collectDir(root string) ([]collected, error) {
	var files []collected
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			base := info.Name()
			if base == ".git" || base == "node_modules" || base == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		if info.Size() > maxFileBytes {
			return nil
		}
		if len(files) >= maxFiles {
			return fmt.Errorf("too many files (limit %d)", maxFiles)
		}
		if !interesting(p) {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			rel = p
		}
		files = append(files, collected{Path: filepath.ToSlash(rel), Data: data})
		return nil
	})
	return files, err
}

func collectSingle(p string) ([]collected, error) {
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if len(data) > maxFileBytes {
		return nil, fmt.Errorf("file too large")
	}
	return []collected{{Path: filepath.Base(p), Data: data}}, nil
}

func collectZipFile(p string) ([]collected, error) {
	r, err := zip.OpenReader(p)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return collectZip(&r.Reader)
}

func CollectZipBytes(data []byte) ([]collected, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	return collectZip(zr)
}

func collectZip(zr *zip.Reader) ([]collected, error) {
	var files []collected
	var total int64
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		if strings.HasPrefix(name, "../") || strings.Contains(name, "/../") {
			continue
		}
		if !interesting(name) {
			continue
		}
		if f.UncompressedSize64 > uint64(maxFileBytes) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, maxFileBytes+1))
		rc.Close()
		if err != nil {
			return nil, err
		}
		if len(data) > maxFileBytes {
			continue
		}
		total += int64(len(data))
		if total > maxZipBytes {
			return nil, fmt.Errorf("zip uncompressed size exceeds limit")
		}
		files = append(files, collected{Path: name, Data: data})
		if len(files) >= maxFiles {
			return nil, fmt.Errorf("too many files in zip")
		}
	}
	return files, nil
}

func collectURL(raw string) ([]collected, error) {
	client := &http.Client{Timeout: httpTimeout}
	body, finalURL, ctype, err := fetch(client, raw)
	if err != nil {
		return nil, err
	}
	var files []collected
	name := "index.html"
	if strings.Contains(ctype, "css") || strings.HasSuffix(strings.ToLower(finalURL), ".css") {
		name = "index.css"
	}
	files = append(files, collected{Path: name, Data: body})

	var refs []webscan.Ref
	if name == "index.css" {
		refs = webscan.ScanCSS(string(body), finalURL)
	} else {
		refs = webscan.ScanHTML(string(body), finalURL)
	}

	fetched := map[string]bool{finalURL: true}
	queue := append([]webscan.Ref{}, refs...)
	for i := 0; i < len(queue) && i < 40; i++ {
		ref := queue[i]
		resolved := webscan.Resolve(finalURL, ref.URL)
		if resolved == "" || fetched[resolved] {
			continue
		}
		if !sameishHost(finalURL, resolved) && !(ref.Kind == "font" || ref.Kind == "image" || ref.Google) {
			// still record remote refs via the HTML/CSS content already collected
			continue
		}
		if !(ref.Kind == "stylesheet" || ref.Kind == "import" || ref.Kind == "font" || ref.Kind == "image" || webscan.IsCSS(resolved) || fonts.IsFontFile(resolved) || media.IsImageFile(resolved)) {
			continue
		}
		fetched[resolved] = true
		data, gotURL, ct, err := fetch(client, resolved)
		if err != nil {
			continue
		}
		base := path.Base(strings.Split(gotURL, "?")[0])
		if base == "" || base == "/" || base == "." {
			base = "asset"
		}
		files = append(files, collected{Path: base, Data: data})
		if webscan.IsCSS(base) || strings.Contains(ct, "css") {
			queue = append(queue, webscan.ScanCSS(string(data), gotURL)...)
		}
	}
	return files, nil
}

func fetch(client *http.Client, raw string) ([]byte, string, string, error) {
	req, err := http.NewRequest(http.MethodGet, raw, nil)
	if err != nil {
		return nil, "", "", err
	}
	req.Header.Set("User-Agent", "AssetLedger/"+Version+" (compliance auditor)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return nil, "", "", fmt.Errorf("GET %s: HTTP %d", raw, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFetchBytes+1))
	if err != nil {
		return nil, "", "", err
	}
	if len(data) > maxFetchBytes {
		return nil, "", "", fmt.Errorf("response too large")
	}
	final := raw
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL.String()
	}
	return data, final, resp.Header.Get("Content-Type"), nil
}

func interesting(name string) bool {
	l := strings.ToLower(name)
	if fonts.IsFontFile(l) || media.IsImageFile(l) || webscan.IsHTML(l) || webscan.IsCSS(l) || deps.IsManifest(l) {
		return true
	}
	base := path.Base(l)
	return strings.HasPrefix(base, "license") || strings.HasPrefix(base, "copying")
}

func isURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

func isZipPath(s string) bool {
	return strings.HasSuffix(strings.ToLower(s), ".zip")
}

func looksLikeZipFile(p string) bool {
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()
	var hdr [4]byte
	if _, err := io.ReadFull(f, hdr[:]); err != nil {
		return false
	}
	return hdr[0] == 'P' && hdr[1] == 'K'
}

func looksLikeHTML(data []byte, name string) bool {
	if webscan.IsHTML(name) {
		return true
	}
	s := strings.ToLower(string(data[:min(len(data), 200)]))
	return strings.Contains(s, "<html") || strings.Contains(s, "<!doctype html")
}

func looksLikeCSS(data []byte, name string) bool {
	if webscan.IsCSS(name) {
		return true
	}
	s := string(data[:min(len(data), 200)])
	return strings.Contains(s, "@font-face") || strings.Contains(s, "@import")
}

func sameishHost(a, b string) bool {
	ua, err1 := url.Parse(a)
	ub, err2 := url.Parse(b)
	if err1 != nil || err2 != nil {
		return false
	}
	return strings.EqualFold(ua.Hostname(), ub.Hostname())
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ScanCollected audits already-loaded files (used by the web UI upload path).
func ScanCollected(target, kind string, files []collected, opts model.ScanOptions) (*model.Report, error) {
	if opts.Lang == "" {
		opts.Lang = model.LangBilingual
	}
	if opts.Brand == "" {
		opts.Brand = "AssetLedger"
	}
	led, err := ledger.Load(opts.LedgerPath)
	if err != nil {
		return nil, err
	}
	rep := &model.Report{
		Tool:       "AssetLedger",
		Version:    Version,
		Target:     target,
		TargetKind: kind,
		ScannedAt:  time.Now().UTC(),
		Brand:      opts.Brand,
		Client:     opts.Client,
		Lang:       opts.Lang,
		LedgerPath: opts.LedgerPath,
	}
	findings, manifest := auditFiles(files, led)
	sortFindings(findings)
	sortManifest(manifest)
	rep.Findings = findings
	rep.Manifest = manifest
	for _, f := range findings {
		rep.Counts.Add(f.Bucket)
		if f.GDPR {
			rep.Counts.GDPR++
		}
	}
	rep.Verdict = model.VerdictFromCounts(rep.Counts)
	return rep, nil
}

func sortFindings(findings []model.Finding) {
	rank := map[string]int{
		model.BucketNoRedistribution:    0,
		model.BucketSourceUnknown:       1,
		model.BucketAttributionRequired: 2,
		model.BucketCommercialOK:        3,
	}
	sort.SliceStable(findings, func(i, j int) bool {
		ri, rj := rank[findings[i].Bucket], rank[findings[j].Bucket]
		if ri != rj {
			return ri < rj
		}
		if findings[i].Path != findings[j].Path {
			return findings[i].Path < findings[j].Path
		}
		return findings[i].Title < findings[j].Title
	})
}

func sortManifest(manifest []model.ManifestEntry) {
	sort.SliceStable(manifest, func(i, j int) bool {
		return manifest[i].Path < manifest[j].Path
	})
}

// ScanZipBytes scans an uploaded ZIP archive.
func ScanZipBytes(name string, data []byte, opts model.ScanOptions) (*model.Report, error) {
	files, err := CollectZipBytes(data)
	if err != nil {
		return nil, err
	}
	return ScanCollected(name, "zip", files, opts)
}
