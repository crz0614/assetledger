package ledger

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInitAndApprove(t *testing.T) {
	dir := t.TempDir()
	led := filepath.Join(dir, "assetledger.ledger.json")
	if err := Init(led); err != nil {
		t.Fatal(err)
	}
	font := filepath.Join(dir, "font.ttf")
	if err := os.WriteFile(font, []byte("fake-font-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec, err := Approve(led, font, "client grant", "SIL OFL 1.1")
	if err != nil {
		t.Fatal(err)
	}
	if rec.SHA256 == "" || rec.Bucket != "commercial_ok" {
		t.Fatalf("%+v", rec)
	}
	loaded, err := Load(led)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := loaded.Lookup(rec.SHA256)
	if !ok || got.License != "SIL OFL 1.1" {
		t.Fatalf("lookup %+v ok=%v", got, ok)
	}
}
