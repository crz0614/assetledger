package webscan

import (
	"net/url"
	"path"
	"regexp"
	"strings"
)

// Ref is an external or local asset reference discovered in HTML/CSS.
type Ref struct {
	Kind     string // font, image, stylesheet, import, script
	URL      string
	Family   string
	Source   string // file path or page URL
	Remote   bool
	Google   bool
	CDN      bool
	CDNName  string
	Evidence string
}

var (
	reLink      = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	reHref      = regexp.MustCompile(`(?is)\bhref\s*=\s*["']([^"']+)["']`)
	reRel       = regexp.MustCompile(`(?is)\brel\s*=\s*["']([^"']+)["']`)
	reImg       = regexp.MustCompile(`(?is)<img\b[^>]*\bsrc\s*=\s*["']([^"']+)["']`)
	reSrcset    = regexp.MustCompile(`(?is)\bsrcset\s*=\s*["']([^"']+)["']`)
	reStyleTag  = regexp.MustCompile(`(?is)<style\b[^>]*>(.*?)</style>`)
	reFontFace  = regexp.MustCompile(`(?is)@font-face\s*\{(.*?)\}`)
	reImport    = regexp.MustCompile(`(?is)@import\s+(?:url\()?["']?([^"')\s]+)["']?\)?`)
	reURL       = regexp.MustCompile(`(?is)url\(\s*["']?([^"')]+)["']?\s*\)`)
	reFamily    = regexp.MustCompile(`(?is)font-family\s*:\s*["']?([^;"'}]+)`)
	reGoogleCSS = regexp.MustCompile(`(?i)family=([^&:"']+)`)
)

var fontCDNs = []struct {
	host string
	name string
}{
	{"fonts.googleapis.com", "Google Fonts"},
	{"fonts.gstatic.com", "Google Fonts"},
	{"use.typekit.net", "Adobe Fonts"},
	{"p.typekit.net", "Adobe Fonts"},
	{"fonts.adobe.com", "Adobe Fonts"},
	{"fast.fonts.net", "Fonts.com"},
	{"cloud.typography.com", "Hoefler Cloud"},
	{"use.fontawesome.com", "Font Awesome CDN"},
	{"kit.fontawesome.com", "Font Awesome CDN"},
	{"cdn.jsdelivr.net", "jsDelivr"},
	{"unpkg.com", "unpkg"},
	{"fonts.bunny.net", "Bunny Fonts"},
}

// ScanHTML extracts stylesheet, font, and image references from HTML.
func ScanHTML(html, source string) []Ref {
	var refs []Ref
	for _, tag := range reLink.FindAllString(html, -1) {
		href := firstGroup(reHref, tag)
		if href == "" {
			continue
		}
		rel := strings.ToLower(firstGroup(reRel, tag))
		kind := "stylesheet"
		if strings.Contains(rel, "icon") {
			kind = "image"
		} else if !strings.Contains(rel, "stylesheet") && !strings.Contains(rel, "preload") && !isFontURL(href) && !isCSSURL(href) {
			if isImageURL(href) {
				kind = "image"
			} else {
				continue
			}
		}
		if isFontURL(href) {
			kind = "font"
		}
		refs = append(refs, makeRef(kind, href, "", source, tag))
	}
	for _, m := range reImg.FindAllStringSubmatch(html, -1) {
		refs = append(refs, makeRef("image", m[1], "", source, m[0]))
	}
	for _, m := range reSrcset.FindAllStringSubmatch(html, -1) {
		for _, part := range strings.Split(m[1], ",") {
			u := strings.Fields(strings.TrimSpace(part))
			if len(u) > 0 {
				refs = append(refs, makeRef("image", u[0], "", source, part))
			}
		}
	}
	for _, m := range reStyleTag.FindAllStringSubmatch(html, -1) {
		refs = append(refs, ScanCSS(m[1], source)...)
	}
	// Inline Google Fonts URLs that may appear in unusual markup.
	for _, raw := range extractLooseURLs(html) {
		if isGoogleFontHost(raw) || isFontCDN(raw) != "" {
			kind := "font"
			if isCSSURL(raw) || strings.Contains(raw, "fonts.googleapis.com") {
				kind = "stylesheet"
			}
			refs = append(refs, makeRef(kind, raw, googleFamily(raw), source, raw))
		}
	}
	return dedupe(refs)
}

// ScanCSS extracts @font-face, @import, and url() references.
func ScanCSS(css, source string) []Ref {
	var refs []Ref
	for _, m := range reImport.FindAllStringSubmatch(css, -1) {
		refs = append(refs, makeRef("import", m[1], googleFamily(m[1]), source, m[0]))
	}
	for _, block := range reFontFace.FindAllStringSubmatch(css, -1) {
		body := block[1]
		family := strings.TrimSpace(firstGroup(reFamily, body))
		family = strings.Trim(family, `"'`)
		urls := reURL.FindAllStringSubmatch(body, -1)
		if len(urls) == 0 {
			refs = append(refs, Ref{Kind: "font", Family: family, Source: source, Evidence: "@font-face " + family})
			continue
		}
		for _, u := range urls {
			refs = append(refs, makeRef("font", u[1], family, source, "@font-face "+family+" "+u[1]))
		}
	}
	for _, m := range reURL.FindAllStringSubmatch(css, -1) {
		u := m[1]
		if isFontURL(u) {
			refs = append(refs, makeRef("font", u, "", source, m[0]))
		} else if isImageURL(u) {
			refs = append(refs, makeRef("image", u, "", source, m[0]))
		} else if isCSSURL(u) || isGoogleFontHost(u) {
			refs = append(refs, makeRef("stylesheet", u, googleFamily(u), source, m[0]))
		}
	}
	return dedupe(refs)
}

func makeRef(kind, raw, family, source, evidence string) Ref {
	raw = strings.TrimSpace(raw)
	r := Ref{Kind: kind, URL: raw, Family: family, Source: source, Evidence: evidence}
	if family == "" {
		r.Family = googleFamily(raw)
	}
	if isRemote(raw) {
		r.Remote = true
		if isGoogleFontHost(raw) {
			r.Google = true
			r.CDN = true
			r.CDNName = "Google Fonts"
		} else if name := isFontCDN(raw); name != "" {
			r.CDN = true
			r.CDNName = name
		}
	}
	return r
}

func isRemote(raw string) bool {
	l := strings.ToLower(raw)
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://") || strings.HasPrefix(l, "//")
}

func isGoogleFontHost(raw string) bool {
	h := hostOf(raw)
	return h == "fonts.googleapis.com" || h == "fonts.gstatic.com"
}

func isFontCDN(raw string) string {
	h := hostOf(raw)
	for _, c := range fontCDNs {
		if h == c.host || strings.HasSuffix(h, "."+c.host) {
			return c.name
		}
	}
	return ""
}

func hostOf(raw string) string {
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

func googleFamily(raw string) string {
	m := reGoogleCSS.FindStringSubmatch(raw)
	if len(m) < 2 {
		return ""
	}
	fam := m[1]
	fam = strings.ReplaceAll(fam, "+", " ")
	if i := strings.Index(fam, ":"); i >= 0 {
		fam = fam[:i]
	}
	return fam
}

func isFontURL(u string) bool {
	l := strings.ToLower(strings.Split(u, "?")[0])
	for _, ext := range []string{".ttf", ".otf", ".woff", ".woff2", ".eot"} {
		if strings.HasSuffix(l, ext) {
			return true
		}
	}
	return false
}

func isCSSURL(u string) bool {
	l := strings.ToLower(strings.Split(u, "?")[0])
	return strings.HasSuffix(l, ".css")
}

func isImageURL(u string) bool {
	l := strings.ToLower(strings.Split(u, "?")[0])
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".avif"} {
		if strings.HasSuffix(l, ext) {
			return true
		}
	}
	return false
}

func firstGroup(re *regexp.Regexp, s string) string {
	m := re.FindStringSubmatch(s)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func extractLooseURLs(s string) []string {
	re := regexp.MustCompile(`https?://[^\s"'<>]+`)
	return re.FindAllString(s, -1)
}

func dedupe(refs []Ref) []Ref {
	seen := map[string]bool{}
	var out []Ref
	for _, r := range refs {
		key := r.Kind + "|" + r.URL + "|" + r.Family + "|" + r.Source
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, r)
	}
	return out
}

// Resolve joins a relative reference against a base URL or file path.
func Resolve(base, ref string) string {
	if ref == "" {
		return ""
	}
	if isRemote(ref) {
		if strings.HasPrefix(ref, "//") {
			if strings.HasPrefix(base, "http://") {
				return "http:" + ref
			}
			return "https:" + ref
		}
		return ref
	}
	if strings.HasPrefix(base, "http://") || strings.HasPrefix(base, "https://") {
		bu, err := url.Parse(base)
		if err != nil {
			return ref
		}
		ru, err := url.Parse(ref)
		if err != nil {
			return ref
		}
		return bu.ResolveReference(ru).String()
	}
	if strings.HasPrefix(ref, "/") {
		return ref
	}
	return path.Clean(path.Join(path.Dir(base), ref))
}

// IsHTML reports whether a filename looks like HTML.
func IsHTML(name string) bool {
	l := strings.ToLower(name)
	return strings.HasSuffix(l, ".html") || strings.HasSuffix(l, ".htm") || strings.HasSuffix(l, ".xhtml")
}

// IsCSS reports whether a filename looks like CSS.
func IsCSS(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".css")
}
