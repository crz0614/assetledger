package deps

import "testing"

func TestPackageJSONLicense(t *testing.T) {
	data := []byte(`{"name":"demo","license":"MIT","dependencies":{"left-pad":"1.3.0"}}`)
	items := ScanFile("package.json", data)
	if len(items) < 2 {
		t.Fatalf("items=%+v", items)
	}
	if items[0].Bucket != "commercial_ok" {
		t.Fatalf("license bucket=%s", items[0].Bucket)
	}
}

func TestGPLAndAGPL(t *testing.T) {
	gpl := ScanFile("LICENSE", []byte("GNU GENERAL PUBLIC LICENSE Version 3"))
	if gpl[0].Bucket != "attribution_required" {
		t.Fatalf("gpl=%s", gpl[0].Bucket)
	}
	agpl := ScanFile("LICENSE", []byte("GNU AFFERO GENERAL PUBLIC LICENSE"))
	if agpl[0].Bucket != "no_redistribution" {
		t.Fatalf("agpl=%s", agpl[0].Bucket)
	}
}

func TestGoMod(t *testing.T) {
	data := []byte("module github.com/example/demo\n\ngo 1.22\n\nrequire github.com/pkg/errors v0.9.1\n")
	items := ScanFile("go.mod", data)
	if len(items) < 2 {
		t.Fatalf("%+v", items)
	}
}
