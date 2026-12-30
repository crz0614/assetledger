package ledger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/crz0614/assetledger/internal/hashutil"
	"github.com/crz0614/assetledger/internal/model"
	"github.com/crz0614/assetledger/internal/rules"
)

const DefaultPath = "assetledger.ledger.json"

// Record is a rights approval keyed by SHA-256.
type Record struct {
	SHA256     string `json:"sha256"`
	Path       string `json:"path,omitempty"`
	License    string `json:"license"`
	Note       string `json:"note,omitempty"`
	Bucket     string `json:"bucket"`
	ApprovedAt string `json:"approved_at"`
}

// File is the on-disk ledger.
type File struct {
	Version int               `json:"version"`
	Records map[string]Record `json:"records"`
}

func New() *File {
	return &File{Version: 1, Records: map[string]Record{}}
}

func Load(path string) (*File, error) {
	if path == "" {
		path = DefaultPath
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return New(), nil
		}
		return nil, err
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parse ledger: %w", err)
	}
	if f.Records == nil {
		f.Records = map[string]Record{}
	}
	if f.Version == 0 {
		f.Version = 1
	}
	return &f, nil
}

func (f *File) Save(path string) error {
	if path == "" {
		path = DefaultPath
	}
	if f.Records == nil {
		f.Records = map[string]Record{}
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0o644)
}

func Init(path string) error {
	if path == "" {
		path = DefaultPath
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("ledger already exists: %s", path)
	}
	return New().Save(path)
}

func Approve(ledgerPath, filePath, note, license string) (*Record, error) {
	if license == "" {
		return nil, fmt.Errorf("--license is required")
	}
	sum, _, err := hashutil.SHA256File(filePath)
	if err != nil {
		return nil, err
	}
	led, err := Load(ledgerPath)
	if err != nil {
		return nil, err
	}
	bucket, _ := rules.ClassifyLicenseText(license)
	if bucket == "" {
		// Approved commercial grant recorded by the operator.
		bucket = model.BucketCommercialOK
	}
	rec := Record{
		SHA256:     sum,
		Path:       filePath,
		License:    license,
		Note:       note,
		Bucket:     bucket,
		ApprovedAt: time.Now().UTC().Format(time.RFC3339),
	}
	led.Records[sum] = rec
	if err := led.Save(ledgerPath); err != nil {
		return nil, err
	}
	return &rec, nil
}

func (f *File) Lookup(sha string) (Record, bool) {
	if f == nil {
		return Record{}, false
	}
	r, ok := f.Records[sha]
	return r, ok
}
