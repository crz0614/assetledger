package model

import "time"

const (
	BucketCommercialOK        = "commercial_ok"
	BucketAttributionRequired = "attribution_required"
	BucketNoRedistribution    = "no_redistribution"
	BucketSourceUnknown       = "source_unknown"

	KindFont        = "font"
	KindImage       = "image"
	KindRemoteFont  = "remote_font"
	KindRemoteAsset = "remote_asset"
	KindDependency  = "dependency"
	KindLicense     = "license"
	KindStylesheet  = "stylesheet"

	VerdictPass                = "pass"
	VerdictPassWithAttribution = "pass_with_attribution"
	VerdictReview              = "review"
	VerdictFail                = "fail"

	LangEN        = "en"
	LangZH        = "zh"
	LangBilingual = "bilingual"
)

// Finding is a single classified asset or compliance issue.
type Finding struct {
	ID            string            `json:"id"`
	Kind          string            `json:"kind"`
	Path          string            `json:"path"`
	SHA256        string            `json:"sha256,omitempty"`
	Bucket        string            `json:"bucket"`
	Title         string            `json:"title"`
	TitleZH       string            `json:"title_zh"`
	Evidence      []string          `json:"evidence"`
	EvidenceZH    []string          `json:"evidence_zh"`
	Remediation   string            `json:"remediation"`
	RemediationZH string            `json:"remediation_zh"`
	License       string            `json:"license,omitempty"`
	Rule          string            `json:"rule,omitempty"`
	GDPR          bool              `json:"gdpr,omitempty"`
	Meta          map[string]string `json:"meta,omitempty"`
}

// ManifestEntry is a hashed asset listed on the certificate.
type ManifestEntry struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	SHA256 string `json:"sha256"`
	Bucket string `json:"bucket"`
	Size   int64  `json:"size"`
}

// Counts tallies findings by bucket.
type Counts struct {
	CommercialOK        int `json:"commercial_ok"`
	AttributionRequired int `json:"attribution_required"`
	NoRedistribution    int `json:"no_redistribution"`
	SourceUnknown       int `json:"source_unknown"`
	Total               int `json:"total"`
	GDPR                int `json:"gdpr"`
}

// Report is the full audit result.
type Report struct {
	Tool       string          `json:"tool"`
	Version    string          `json:"version"`
	Target     string          `json:"target"`
	TargetKind string          `json:"target_kind"`
	ScannedAt  time.Time       `json:"scanned_at"`
	Brand      string          `json:"brand"`
	Client     string          `json:"client"`
	Lang       string          `json:"lang"`
	Verdict    string          `json:"verdict"`
	Counts     Counts          `json:"counts"`
	Findings   []Finding       `json:"findings"`
	Manifest   []ManifestEntry `json:"manifest"`
	LedgerPath string          `json:"ledger_path,omitempty"`
	Notes      []string        `json:"notes,omitempty"`
}

// ScanOptions controls a scan run.
type ScanOptions struct {
	Target     string
	LedgerPath string
	Brand      string
	Client     string
	Lang       string
	Strict     bool
}

func (c *Counts) Add(bucket string) {
	c.Total++
	switch bucket {
	case BucketCommercialOK:
		c.CommercialOK++
	case BucketAttributionRequired:
		c.AttributionRequired++
	case BucketNoRedistribution:
		c.NoRedistribution++
	default:
		c.SourceUnknown++
	}
}

func VerdictFromCounts(c Counts) string {
	if c.NoRedistribution > 0 {
		return VerdictFail
	}
	if c.SourceUnknown > 0 {
		return VerdictReview
	}
	if c.AttributionRequired > 0 {
		return VerdictPassWithAttribution
	}
	return VerdictPass
}

func Blocking(findings []Finding, strict bool) bool {
	for _, f := range findings {
		if f.Bucket == BucketNoRedistribution {
			return true
		}
		if strict && f.Bucket == BucketSourceUnknown {
			return true
		}
	}
	return false
}
