package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/crz0614/assetledger/internal/fonts"
	"github.com/crz0614/assetledger/internal/model"
)

func TestHealthAndUI(t *testing.T) {
	s := New()
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("health %d", res.StatusCode)
	}

	res, err = http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || !bytes.Contains(body, []byte("AssetLedger")) {
		t.Fatalf("ui status=%d body=%s", res.StatusCode, body)
	}

	res, err = http.Get(ts.URL + "/favicon.svg")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("favicon %d", res.StatusCode)
	}
}

func TestScanUploadZIPAndReport(t *testing.T) {
	s := New()
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()

	zipBytes := buildZip(t, map[string][]byte{
		"fonts/Inter-Regular.ttf": fonts.BuildTTF(fonts.SynthOptions{Family: "Inter", License: "SIL Open Font License 1.1", FSType: 0}),
		"index.html":              []byte(`<link rel="stylesheet" href="https://fonts.googleapis.com/css?family=Open+Sans">`),
	})

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("brand", "Northwind")
	_ = mw.WriteField("client", "Contoso")
	_ = mw.WriteField("lang", "bilingual")
	_ = mw.WriteField("ledger", filepath.Join(t.TempDir(), "none.json"))
	fw, err := mw.CreateFormFile("file", "delivery.zip")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(zipBytes); err != nil {
		t.Fatal(err)
	}
	_ = mw.Close()

	res, err := http.Post(ts.URL+"/api/scan", mw.FormDataContentType(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var payload struct {
		ID     string       `json:"id"`
		Report model.Report `json:"report"`
		HTML   string       `json:"html"`
		Error  string       `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Fatalf("scan %d %s", res.StatusCode, payload.Error)
	}
	if payload.ID == "" || payload.Report.Brand != "Northwind" {
		t.Fatalf("%+v", payload)
	}
	if payload.Report.Counts.GDPR == 0 {
		t.Fatalf("expected GDPR finding: %+v", payload.Report.Findings)
	}
	if !bytes.Contains([]byte(payload.HTML), []byte("Compliance Certificate")) {
		t.Fatal("missing certificate html")
	}

	res, err = http.Get(ts.URL + "/api/report/" + payload.ID + "/html")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	html, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || !bytes.Contains(html, []byte("Contoso")) {
		t.Fatalf("report html %d", res.StatusCode)
	}

	res, err = http.Get(ts.URL + "/api/report/" + payload.ID + "/html?lang=zh")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	zh, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || !bytes.Contains(zh, []byte("合规证书")) {
		t.Fatalf("zh certificate missing")
	}
}

func TestScanJSONPath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Inter.ttf"), fonts.BuildTTF(fonts.SynthOptions{Family: "Inter", License: "OFL", FSType: 0}), 0o644); err != nil {
		t.Fatal(err)
	}
	s := New()
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	body, _ := json.Marshal(map[string]any{"target": dir, "brand": "Studio", "ledger": filepath.Join(dir, "none.json")})
	res, err := http.Post(ts.URL+"/api/scan", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("status %d %s", res.StatusCode, b)
	}
}

func TestScanMissingTarget(t *testing.T) {
	s := New()
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	res, err := http.Post(ts.URL+"/api/scan", "application/json", bytes.NewReader([]byte(`{}`)))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 400 {
		t.Fatalf("status %d", res.StatusCode)
	}
}

func buildZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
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
	return buf.Bytes()
}
