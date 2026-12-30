package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/crz0614/assetledger/internal/fonts"
)

func TestScanExitCodes(t *testing.T) {
	dir := t.TempDir()
	okDir := filepath.Join(dir, "ok")
	badDir := filepath.Join(dir, "bad")
	_ = os.MkdirAll(okDir, 0o755)
	_ = os.MkdirAll(badDir, 0o755)
	if err := os.WriteFile(filepath.Join(okDir, "Inter.ttf"), fonts.BuildTTF(fonts.SynthOptions{
		Family: "Inter", License: "SIL Open Font License 1.1", FSType: 0,
	}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "Helvetica.ttf"), fonts.BuildTTF(fonts.SynthOptions{
		Family: "Helvetica", FSType: 0x0002,
	}), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := Run([]string{"scan", okDir, "--ledger", filepath.Join(dir, "none.json"), "--format", "json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("ok scan exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Run([]string{"scan", badDir, "--ledger", filepath.Join(dir, "none.json"), "--format", "text"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("restricted scan exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}

	unkDir := filepath.Join(dir, "unk")
	_ = os.MkdirAll(unkDir, 0o755)
	if err := os.WriteFile(filepath.Join(unkDir, "Mystery.ttf"), fonts.BuildTTF(fonts.SynthOptions{
		Family: "Mystery Sans", FSType: 0,
	}), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code = Run([]string{"scan", unkDir, "--ledger", filepath.Join(dir, "none.json")}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("unknown without strict should exit 0, got %d stdout=%s", code, stdout.String())
	}
	stdout.Reset()
	stderr.Reset()
	code = Run([]string{"scan", unkDir, "--ledger", filepath.Join(dir, "none.json"), "--strict"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("strict unknown exit=%d stdout=%s", code, stdout.String())
	}
}

func TestLedgerCLI(t *testing.T) {
	dir := t.TempDir()
	led := filepath.Join(dir, "assetledger.ledger.json")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"ledger", "init", "--ledger", led}, &stdout, &stderr); code != 0 {
		t.Fatalf("init %d %s", code, stderr.String())
	}
	font := filepath.Join(dir, "a.ttf")
	if err := os.WriteFile(font, fonts.BuildTTF(fonts.SynthOptions{Family: "Inter", FSType: 0}), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	code := Run([]string{"ledger", "approve", font, "--ledger", led, "--license", "SIL OFL 1.1", "--note", "ok"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("approve %d %s", code, stderr.String())
	}
}
