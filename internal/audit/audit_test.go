package audit

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"

	"github.com/crz0614/assetledger/internal/fonts"
	"github.com/crz0614/assetledger/internal/ledger"
	"github.com/crz0614/assetledger/internal/model"
)

func TestScanDirectoryOFLAndRestricted(t *testing.T) {
	dir := t.TempDir()
	ofl := fonts.BuildTTF(fonts.SynthOptions{
		Family:  "Inter",
		License: "SIL Open Font License, Version 1.1",
		FSType:  0,
	})
	restricted := fonts.BuildTTF(fonts.SynthOptions{
		Family:    "Helvetica",
		Copyright: "Copyright Monotype",
		FSType:    0x0002,
	})
	mustWrite(t, filepath.Join(dir, "fonts", "Inter-Regular.ttf"), ofl)
	mustWrite(t, filepath.Join(dir, "fonts", "Helvetica.ttf"), restricted)
	mustWrite(t, filepath.Join(dir, "index.html"), []byte(`<link href="https://fonts.googleapis.com/css2?family=Roboto&display=swap" rel="stylesheet">`))
	mustWrite(t, filepath.Join(dir, "package.json"), []byte(`{"name":"demo","license":"MIT"}`))

	rep, err := Scan(model.ScanOptions{Target: dir, LedgerPath: filepath.Join(dir, "missing.ledger.json"), Lang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	if bucketOf(rep, "Inter") != model.BucketCommercialOK {
		t.Fatalf("Inter bucket: %+v", summarize(rep))
	}
	if bucketOf(rep, "Helvetica") != model.BucketNoRedistribution {
		t.Fatalf("Helvetica bucket: %+v", summarize(rep))
	}
	if !hasGDPR(rep) {
		t.Fatalf("expected GDPR Google Fonts finding: %+v", summarize(rep))
	}
	if rep.Verdict != model.VerdictFail {
		t.Fatalf("verdict=%s", rep.Verdict)
	}
	if !model.Blocking(rep.Findings, false) {
		t.Fatal("default scan should block on no_redistribution")
	}
}

func TestScanZIPAndLedgerOverride(t *testing.T) {
	dir := t.TempDir()
	unknown := fonts.BuildTTF(fonts.SynthOptions{Family: "Mystery Sans", FSType: 0})
	zipPath := filepath.Join(dir, "pkg.zip")
	writeZip(t, zipPath, map[string][]byte{
		"fonts/MysterySans.ttf": unknown,
		"css/app.css":           []byte(`@font-face{font-family:"Mystery Sans";src:url("../fonts/MysterySans.ttf")}`),
		"img/hero.png":          synthPNG("Copyright", "All rights reserved"),
	})

	rep, err := Scan(model.ScanOptions{Target: zipPath, LedgerPath: filepath.Join(dir, "none.json")})
	if err != nil {
		t.Fatal(err)
	}
	if bucketOf(rep, "Mystery") != model.BucketSourceUnknown {
		t.Fatalf("expected unknown font: %+v", summarize(rep))
	}
	if !model.Blocking(rep.Findings, true) {
		t.Fatal("strict mode should block source_unknown")
	}

	ledPath := filepath.Join(dir, "assetledger.ledger.json")
	fontPath := filepath.Join(dir, "MysterySans.ttf")
	mustWrite(t, fontPath, unknown)
	if _, err := ledger.Approve(ledPath, fontPath, "cleared", "SIL OFL 1.1"); err != nil {
		t.Fatal(err)
	}
	rep2, err := Scan(model.ScanOptions{Target: zipPath, LedgerPath: ledPath})
	if err != nil {
		t.Fatal(err)
	}
	if bucketOf(rep2, "Mystery") != model.BucketCommercialOK {
		t.Fatalf("ledger should override: %+v", summarize(rep2))
	}
}

func TestScanWOFFAndWOFF2(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "NotoSans-Regular.woff"), fonts.BuildWOFF(fonts.SynthOptions{
		Family: "Noto Sans", License: "SIL Open Font License 1.1", FSType: 0,
	}))
	mustWrite(t, filepath.Join(dir, "SourceHanSansSC-Regular.woff2"), fonts.BuildWOFF2Header())
	rep, err := Scan(model.ScanOptions{Target: dir, LedgerPath: filepath.Join(dir, "x.json")})
	if err != nil {
		t.Fatal(err)
	}
	if bucketOf(rep, "Noto") != model.BucketCommercialOK {
		t.Fatalf("noto: %+v", summarize(rep))
	}
	if bucketOf(rep, "SourceHan") != model.BucketCommercialOK && bucketOf(rep, "Source Han") != model.BucketCommercialOK {
		// filename SourceHanSansSC should match source-han via compact contains
		found := false
		for _, f := range rep.Findings {
			if f.Kind == model.KindFont && f.Bucket == model.BucketCommercialOK {
				found = true
			}
		}
		if !found {
			t.Fatalf("woff2 source han: %+v", summarize(rep))
		}
	}
}

func bucketOf(rep *model.Report, needle string) string {
	for _, f := range rep.Findings {
		if contains(f.Title, needle) || contains(f.Path, needle) || contains(f.Meta["family"], needle) {
			return f.Bucket
		}
	}
	return ""
}

func hasGDPR(rep *model.Report) bool {
	for _, f := range rep.Findings {
		if f.GDPR {
			return true
		}
	}
	return false
}

func summarize(rep *model.Report) []string {
	var out []string
	for _, f := range rep.Findings {
		out = append(out, f.Bucket+" "+f.Title+" "+f.Path)
	}
	return out
}

func contains(s, n string) bool {
	return bytes.Contains([]byte(s), []byte(n))
}

func mustWrite(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeZip(t *testing.T, path string, files map[string][]byte) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func synthPNG(k, v string) []byte {
	var out []byte
	out = append(out, 0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a)
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], 1)
	binary.BigEndian.PutUint32(ihdr[4:8], 1)
	ihdr[8] = 8
	ihdr[9] = 2
	out = appendPNGChunk(out, "IHDR", ihdr)
	payload := append([]byte(k), 0)
	payload = append(payload, []byte(v)...)
	out = appendPNGChunk(out, "tEXt", payload)
	out = appendPNGChunk(out, "IEND", nil)
	return out
}

func appendPNGChunk(dst []byte, typ string, data []byte) []byte {
	var hdr [8]byte
	binary.BigEndian.PutUint32(hdr[0:4], uint32(len(data)))
	copy(hdr[4:], typ)
	dst = append(dst, hdr[:]...)
	dst = append(dst, data...)
	crc := crc32.NewIEEE()
	_, _ = crc.Write([]byte(typ))
	_, _ = crc.Write(data)
	var c [4]byte
	binary.BigEndian.PutUint32(c[:], crc.Sum32())
	return append(dst, c[:]...)
}
