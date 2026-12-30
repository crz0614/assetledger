package report

import (
	"strings"
	"testing"
	"time"

	"github.com/crz0614/assetledger/internal/model"
)

func sample() *model.Report {
	return &model.Report{
		Tool:       "AssetLedger",
		Version:    "0.1.0",
		Target:     "./pkg",
		TargetKind: "directory",
		ScannedAt:  time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC),
		Brand:      "Northwind",
		Client:     "Contoso",
		Lang:       model.LangBilingual,
		Verdict:    model.VerdictFail,
		Counts:     model.Counts{NoRedistribution: 1, Total: 1},
		Findings: []model.Finding{{
			Kind: model.KindFont, Path: "fonts/helvetica.ttf", Bucket: model.BucketNoRedistribution,
			Title: "High-risk commercial font: Helvetica", TitleZH: "高风险商业字体：Helvetica",
			Evidence: []string{"name.family=Helvetica"}, EvidenceZH: []string{"name 表字体族=Helvetica"},
			Remediation: "Remove the file.", RemediationZH: "请移除该文件。",
			SHA256: "abc",
		}},
		Manifest: []model.ManifestEntry{{Path: "fonts/helvetica.ttf", Kind: "font", SHA256: "abc", Bucket: model.BucketNoRedistribution, Size: 12}},
	}
}

func TestHTMLCertificateBilingual(t *testing.T) {
	html := HTML(sample())
	for _, needle := range []string{"Northwind", "Contoso", "Compliance Certificate", "合规证书", "SHA-256", "@media print", "Sign-off", "签核"} {
		if !strings.Contains(html, needle) {
			t.Fatalf("missing %q", needle)
		}
	}
}

func TestMarkdownAndJSON(t *testing.T) {
	md := Markdown(sample())
	if !strings.Contains(md, "no_redistribution") {
		t.Fatal(md)
	}
	data, err := JSON(sample())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Northwind") {
		t.Fatal(string(data))
	}
}
