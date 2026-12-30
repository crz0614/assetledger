package deps

import (
	"encoding/json"
	"path"
	"regexp"
	"strings"

	"github.com/crz0614/assetledger/internal/rules"
)

// Item is a dependency or license file discovered in a package.
type Item struct {
	Path     string
	Name     string
	Version  string
	License  string
	Bucket   string
	Evidence []string
	Kind     string
}

type packageJSON struct {
	Name            string            `json:"name"`
	License         any               `json:"license"`
	Licenses        []licenseObj      `json:"licenses"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

type licenseObj struct {
	Type string `json:"type"`
}

var (
	reGoRequire = regexp.MustCompile(`(?m)^\s*(?:require\s+)?([^\s]+)\s+v[0-9][^\s]*`)
	reSPDX      = regexp.MustCompile(`(?i)SPDX-License-Identifier:\s*([A-Za-z0-9.\-+]+)`)
)

func IsManifest(name string) bool {
	base := strings.ToLower(path.Base(name))
	return base == "package.json" || base == "go.mod" || strings.HasPrefix(base, "license") || base == "copying" || strings.HasPrefix(base, "copying")
}

func ScanFile(filename string, data []byte) []Item {
	base := strings.ToLower(path.Base(filename))
	switch {
	case base == "package.json":
		return scanPackageJSON(filename, data)
	case base == "go.mod":
		return scanGoMod(filename, data)
	case strings.HasPrefix(base, "license") || strings.HasPrefix(base, "copying"):
		return scanLicenseFile(filename, data)
	}
	return nil
}

func scanPackageJSON(filename string, data []byte) []Item {
	var pkg packageJSON
	if err := json.Unmarshal(data, &pkg); err != nil {
		return []Item{{
			Path: filename, Name: "package.json", Kind: "license",
			Bucket: "source_unknown", Evidence: []string{"package.json could not be parsed"},
		}}
	}
	var items []Item
	lic := licenseString(pkg)
	bucket, label := classifyDepLicense(lic)
	if lic != "" {
		items = append(items, Item{
			Path: filename, Name: pkg.Name, License: lic, Bucket: bucket, Kind: "license",
			Evidence: []string{"package.json license: " + lic, "normalized: " + label},
		})
	} else {
		items = append(items, Item{
			Path: filename, Name: pkg.Name, Kind: "license", Bucket: "source_unknown",
			Evidence: []string{"package.json has no license field"},
		})
	}
	addDeps := func(m map[string]string, scope string) {
		for name, ver := range m {
			items = append(items, Item{
				Path: filename, Name: name, Version: ver, Kind: "dependency",
				Bucket:   "source_unknown",
				Evidence: []string{scope + " dependency " + name + "@" + ver + " (license not resolved offline; inspect node_modules or lockfile notices)"},
			})
		}
	}
	addDeps(pkg.Dependencies, "runtime")
	addDeps(pkg.DevDependencies, "dev")
	return items
}

func licenseString(pkg packageJSON) string {
	switch v := pkg.License.(type) {
	case string:
		return v
	case map[string]any:
		if t, ok := v["type"].(string); ok {
			return t
		}
	}
	if len(pkg.Licenses) > 0 {
		return pkg.Licenses[0].Type
	}
	return ""
}

func scanGoMod(filename string, data []byte) []Item {
	text := string(data)
	var items []Item
	mod := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			mod = strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	items = append(items, Item{
		Path: filename, Name: mod, Kind: "license", Bucket: "source_unknown",
		Evidence: []string{"go.mod module " + mod + "; license is taken from LICENSE* files when present"},
	})
	for _, m := range reGoRequire.FindAllStringSubmatch(text, -1) {
		name := m[1]
		if name == "require" || name == "module" || name == "go" || name == "toolchain" || name == "(" || name == ")" || strings.HasPrefix(name, "//") {
			continue
		}
		items = append(items, Item{
			Path: filename, Name: name, Kind: "dependency", Bucket: "source_unknown",
			Evidence: []string{"go.mod require " + name + " (resolve license from module cache or NOTICE files)"},
		})
	}
	return items
}

func scanLicenseFile(filename string, data []byte) []Item {
	text := string(data)
	if len(text) > 8000 {
		text = text[:8000]
	}
	label := ""
	if m := reSPDX.FindStringSubmatch(text); len(m) == 2 {
		label = m[1]
	}
	bucket, classified := classifyDepLicense(text + " " + label)
	if classified != "" {
		label = classified
	}
	if bucket == "" {
		bucket = "source_unknown"
	}
	return []Item{{
		Path: filename, Name: path.Base(filename), License: label, Bucket: bucket, Kind: "license",
		Evidence: []string{"license file " + filename, "classified as " + empty(label, "unknown")},
	}}
}

func classifyDepLicense(text string) (string, string) {
	t := strings.ToLower(strings.TrimSpace(text))
	if t == "" {
		return "source_unknown", ""
	}
	// SPDX short ids
	switch {
	case t == "mit" || strings.HasPrefix(t, "mit "):
		return "commercial_ok", "MIT"
	case strings.Contains(t, "apache-2") || t == "apache 2.0" || t == "apache-2.0":
		return "commercial_ok", "Apache-2.0"
	case t == "bsd-2-clause" || t == "bsd-3-clause" || t == "isc" || t == "0bsd" || t == "unlicense":
		return "commercial_ok", strings.ToUpper(t)
	case strings.Contains(t, "agpl"):
		return "no_redistribution", "AGPL"
	case strings.Contains(t, "gpl"):
		return "attribution_required", "GPL"
	case strings.Contains(t, "lgpl"):
		return "attribution_required", "LGPL"
	case strings.Contains(t, "mpl"):
		return "attribution_required", "MPL"
	case strings.Contains(t, "cc-by-nc") || strings.Contains(t, "non-commercial") || strings.Contains(t, "noncommercial"):
		return "no_redistribution", "Non-commercial"
	}
	if b, label := rules.ClassifyLicenseText(text); b != "" {
		return b, label
	}
	return "source_unknown", ""
}

func empty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
