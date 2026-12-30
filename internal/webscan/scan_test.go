package webscan

import "testing"

func TestScanHTMLGoogleFonts(t *testing.T) {
	html := `<!doctype html><html><head>
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Roboto:wght@400;700&display=swap">
<link rel="preconnect" href="https://fonts.gstatic.com">
<style>@font-face { font-family: "Brand"; src: url("/fonts/brand.woff2") format("woff2"); }</style>
</head><body><img src="https://cdn.example.com/hero.jpg"></body></html>`
	refs := ScanHTML(html, "index.html")
	var google, localFont, img bool
	for _, r := range refs {
		if r.Google {
			google = true
		}
		if r.Family == "Brand" || (r.Kind == "font" && r.URL == "/fonts/brand.woff2") {
			localFont = true
		}
		if r.Kind == "image" {
			img = true
		}
	}
	if !google {
		t.Fatalf("expected Google Fonts ref, got %+v", refs)
	}
	if !localFont {
		t.Fatalf("expected local @font-face, got %+v", refs)
	}
	if !img {
		t.Fatalf("expected image ref, got %+v", refs)
	}
}

func TestScanCSSImportAndCDN(t *testing.T) {
	css := `@import url("https://use.typekit.net/abc.css");
@font-face { font-family: "Inter"; src: url("https://fonts.gstatic.com/s/inter/v12/inter.woff2"); }`
	refs := ScanCSS(css, "app.css")
	var typekit, gstatic bool
	for _, r := range refs {
		if r.CDNName == "Adobe Fonts" {
			typekit = true
		}
		if r.Google {
			gstatic = true
		}
	}
	if !typekit || !gstatic {
		t.Fatalf("cdn flags missing: %+v", refs)
	}
}

func TestResolve(t *testing.T) {
	got := Resolve("https://example.com/css/app.css", "../fonts/a.woff2")
	if got != "https://example.com/fonts/a.woff2" {
		t.Fatalf("got %s", got)
	}
}
