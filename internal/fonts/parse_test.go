package fonts

import (
	"testing"
)

func TestParseOFLInstallableTTF(t *testing.T) {
	data := BuildTTF(SynthOptions{
		Family:       "Inter",
		Copyright:    "Copyright 2020 The Inter Project Authors",
		License:      "This Font Software is licensed under the SIL Open Font License, Version 1.1.",
		LicenseURL:   "https://scripts.sil.org/OFL",
		Manufacturer: "Rasmus Andersson",
		FSType:       0,
	})
	info, err := Parse(data, "Inter-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	if info.Family != "Inter" {
		t.Fatalf("family=%q", info.Family)
	}
	if !info.Embedding.Installable {
		t.Fatalf("expected installable, got %+v", info.Embedding)
	}
	if info.License == "" || info.LicenseURL == "" {
		t.Fatalf("missing license fields: %+v", info)
	}
}

func TestParseRestrictedFSType(t *testing.T) {
	data := BuildTTF(SynthOptions{
		Family:    "Helvetica",
		Copyright: "Copyright Monotype",
		FSType:    0x0002, // restricted license embedding
	})
	info, err := Parse(data, "Helvetica.ttf")
	if err != nil {
		t.Fatal(err)
	}
	if !info.Embedding.Restricted {
		t.Fatalf("expected restricted embedding, got %+v", info.Embedding)
	}
	if info.Embedding.Label != "restricted_license" {
		t.Fatalf("label=%s", info.Embedding.Label)
	}
}

func TestParsePreviewPrintAndNoSubsetting(t *testing.T) {
	e := DecodeFSType(0x0004 | 0x0100)
	if !e.PreviewPrint || !e.NoSubsetting || e.Installable {
		t.Fatalf("%+v", e)
	}
	ed := DecodeFSType(0x0008)
	if !ed.Editable {
		t.Fatalf("%+v", ed)
	}
}

func TestParseWOFF(t *testing.T) {
	data := BuildWOFF(SynthOptions{
		Family:  "Noto Sans",
		License: "SIL Open Font License 1.1",
		FSType:  0,
	})
	info, err := Parse(data, "NotoSans-Regular.woff")
	if err != nil {
		t.Fatal(err)
	}
	if info.Format != FormatWOFF {
		t.Fatalf("format=%s", info.Format)
	}
	if info.Family != "Noto Sans" {
		t.Fatalf("family=%q", info.Family)
	}
	if !info.HasOS2 || !info.Embedding.Installable {
		t.Fatalf("os2 %+v", info.Embedding)
	}
}

func TestParseWOFF2Header(t *testing.T) {
	info, err := Parse(BuildWOFF2Header(), "SourceHanSansSC-Regular.woff2")
	if err != nil {
		t.Fatal(err)
	}
	if info.Format != FormatWOFF2 || !info.Partial {
		t.Fatalf("%+v", info)
	}
	if info.Family == "" {
		t.Fatal("expected family guessed from filename")
	}
}

func TestDetectFormat(t *testing.T) {
	if DetectFormat([]byte("wOF2xxxx"), "x") != FormatWOFF2 {
		t.Fatal("woff2 magic")
	}
	if !IsFontFile("foo.WOFF2") {
		t.Fatal("font file")
	}
}
