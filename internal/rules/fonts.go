package rules

import (
	"strings"
	"unicode"
)

const (
	RiskHighCommercial = "high_risk_commercial"
	RiskCommercialOK   = "commercial_ok"
)

// FontRule is a curated commercial-risk or commercial-OK font match.
type FontRule struct {
	ID      string
	Names   []string
	Vendor  string
	Risk    string
	License string
	NotesEN string
	NotesZH string
}

// Catalog is the built-in font ruleset.
var Catalog = []FontRule{
	// Global high-risk commercial families
	rule("helvetica", RiskHighCommercial, "Monotype / Linotype", "Commercial",
		[]string{"helvetica", "helvetica neue", "helveticaneue"},
		"Helvetica is a commercial Monotype/Linotype family. Bundling the font files requires a redistribution or webfont license.",
		"Helvetica 为 Monotype/Linotype 商业字体。交付包内嵌字体文件需要再分发或 webfont 授权。"),
	rule("neue-haas", RiskHighCommercial, "Linotype", "Commercial",
		[]string{"neue haas", "neuehaas", "neue haas grotesk", "neue haas unica"},
		"Neue Haas Grotesk/Unica is commercially licensed. Do not redistribute without a valid webfont license.",
		"Neue Haas Grotesk/Unica 为商业授权字体，未经 webfont 许可不得再分发。"),
	rule("avenir", RiskHighCommercial, "Linotype", "Commercial",
		[]string{"avenir", "avenir next", "avenirnext"},
		"Avenir is a commercial Linotype family. Self-hosting requires a purchased webfont license.",
		"Avenir 为 Linotype 商业字体，自托管需要购买 webfont 授权。"),
	rule("futura", RiskHighCommercial, "Bauer / Neufville / Linotype", "Commercial",
		[]string{"futura", "futura pt", "futura now"},
		"Futura is commercially licensed. Confirm a webfont/redistribution grant before shipping files.",
		"Futura 为商业授权字体，交付文件前需确认 webfont/再分发授权。"),
	rule("gotham", RiskHighCommercial, "Hoefler&Co", "Commercial",
		[]string{"gotham"},
		"Gotham is a commercial Hoefler&Co family and is not freely redistributable.",
		"Gotham 为 Hoefler&Co 商业字体，不可自由再分发。"),
	rule("proxima-nova", RiskHighCommercial, "Mark Simonson Studio", "Commercial",
		[]string{"proxima nova", "proximanova", "proxima-nova"},
		"Proxima Nova is commercially licensed. Adobe Fonts web use does not grant file redistribution.",
		"Proxima Nova 为商业字体。Adobe Fonts 网页使用授权不等于允许再分发字体文件。"),
	rule("din", RiskHighCommercial, "Linotype / FontFont", "Commercial",
		[]string{"din", "din next", "ff din", "din 1451", "dinpro", "din pro"},
		"DIN families from Linotype/FontFont are commercial. A desktop license does not cover webfont redistribution.",
		"Linotype/FontFont 的 DIN 系列为商业字体，桌面授权不覆盖 webfont 再分发。"),
	rule("frutiger", RiskHighCommercial, "Linotype", "Commercial",
		[]string{"frutiger", "neue frutiger"},
		"Frutiger is a commercial Linotype family.",
		"Frutiger 为 Linotype 商业字体。"),
	rule("univers", RiskHighCommercial, "Linotype", "Commercial",
		[]string{"univers"},
		"Univers is a commercial Linotype family.",
		"Univers 为 Linotype 商业字体。"),
	rule("gill-sans", RiskHighCommercial, "Monotype", "Commercial",
		[]string{"gill sans", "gillsans"},
		"Gill Sans is a commercial Monotype family.",
		"Gill Sans 为 Monotype 商业字体。"),
	rule("monotype", RiskHighCommercial, "Monotype", "Commercial",
		[]string{"monotype"},
		"Monotype commercial fonts require a specific embedding or webfont license.",
		"Monotype 商业字体需要单独的嵌入或 webfont 授权。"),
	rule("myriad", RiskHighCommercial, "Adobe", "Commercial",
		[]string{"myriad", "myriad pro", "myriadpro"},
		"Myriad is an Adobe commercial family. Creative Cloud sync is not a redistribution license.",
		"Myriad 为 Adobe 商业字体。Creative Cloud 同步不等于再分发授权。"),
	rule("minion", RiskHighCommercial, "Adobe", "Commercial",
		[]string{"minion", "minion pro"},
		"Minion is an Adobe commercial family.",
		"Minion 为 Adobe 商业字体。"),
	rule("trajan", RiskHighCommercial, "Adobe", "Commercial",
		[]string{"trajan", "trajan pro"},
		"Trajan is an Adobe commercial family.",
		"Trajan 为 Adobe 商业字体。"),
	rule("adobe-garamond", RiskHighCommercial, "Adobe", "Commercial",
		[]string{"adobe garamond", "adobe caslon", "adobe jenson"},
		"Adobe Originals families are commercial and not freely redistributable.",
		"Adobe Originals 系列为商业字体，不可自由再分发。"),
	rule("itc", RiskHighCommercial, "ITC / Monotype", "Commercial",
		[]string{"itc ", "itc-"},
		"ITC commercial families require a redistribution license.",
		"ITC 商业字体需要再分发授权。"),
	rule("brandon", RiskHighCommercial, "HVD Fonts", "Commercial",
		[]string{"brandon grotesque", "brandon"},
		"Brandon Grotesque is commercially licensed.",
		"Brandon Grotesque 为商业授权字体。"),
	rule("sofia-pro", RiskHighCommercial, "Mostardesign", "Commercial",
		[]string{"sofia pro", "sofiapro"},
		"Sofia Pro is commercially licensed.",
		"Sofia Pro 为商业授权字体。"),

	// Chinese high-risk commercial families
	rule("founder", RiskHighCommercial, "方正 Founder", "Commercial",
		[]string{"方正", "founder", "fzlanting", "fzhei", "fzsong", "fzkai", "fzfangsong", "fangzheng", "fz "},
		"方正/Founder fonts are commercial Chinese families. Web embedding requires a Founder webfont license.",
		"方正字体为商业中文字库，网页嵌入需要方正 webfont 授权。"),
	rule("hanyi", RiskHighCommercial, "汉仪 Hanyi", "Commercial",
		[]string{"汉仪", "hanyi", "hyqihei", "hy "},
		"汉仪/Hanyi fonts are commercial. Confirm a webfont grant before delivery.",
		"汉仪字体为商业中文字库，交付前需确认 webfont 授权。"),
	rule("dynafont", RiskHighCommercial, "华康 DynaFont", "Commercial",
		[]string{"华康", "dynafont", "dfkai", "df "},
		"华康/DynaFont fonts are commercial Chinese families.",
		"华康字体为商业中文字库。"),
	rule("yahei", RiskHighCommercial, "Microsoft", "Microsoft YaHei EULA",
		[]string{"微软雅黑", "microsoft yahei", "microsoftyahei", "msyh"},
		"微软雅黑/Microsoft YaHei is licensed with Windows. Redistributing the font files in a web package is not permitted.",
		"微软雅黑随 Windows 授权，不允许将字体文件随网页交付包再分发。"),
	rule("makefont", RiskHighCommercial, "造字工房", "Commercial",
		[]string{"造字工房", "makefont", "zzgf"},
		"造字工房 fonts are commercial Chinese display families.",
		"造字工房字体为商业中文标题字库。"),
	rule("huawen", RiskHighCommercial, "华文 SinoType", "Commercial",
		[]string{"华文", "stsong", "stheiti", "stkaiti", "stfangsong", "stxihei", "stzhongsong", "huawen", "sinotype"},
		"Huawen/SinoType commercial families (Song, Hei, Kai, FangSong) are not freely redistributable.",
		"华文商业系列（华文宋体/黑体/楷体/仿宋等）为商业中文字库，不可随交付包再分发。"),
	rule("pingfang", RiskHighCommercial, "Apple", "Apple system font",
		[]string{"pingfang", "苹方", "hiragino"},
		"PingFang / Hiragino are system fonts. Extracting and redistributing the files is not licensed.",
		"苹方/冬青为系统字体，提取并再分发字体文件不在授权范围内。"),

	// Commercial-OK open / free families
	rule("inter", RiskCommercialOK, "Rasmus Andersson", "SIL OFL 1.1",
		[]string{"inter"},
		"Inter is licensed under SIL OFL 1.1 and may be used commercially and self-hosted.",
		"Inter 采用 SIL OFL 1.1，可商用并自托管。"),
	rule("noto", RiskCommercialOK, "Google", "SIL OFL 1.1",
		[]string{"noto sans", "noto serif", "noto sans sc", "noto serif sc", "noto sans cjk", "noto serif cjk", "notosans", "notoserif"},
		"Noto Sans/Serif is licensed under SIL OFL 1.1.",
		"Noto Sans/Serif 采用 SIL OFL 1.1。"),
	rule("source-han", RiskCommercialOK, "Adobe / Google", "SIL OFL 1.1",
		[]string{"source han sans", "source han serif", "sourcehansans", "sourcehanserif", "思源黑体", "思源宋体", "源ノ"},
		"Source Han Sans/Serif (思源黑体/思源宋体) is licensed under SIL OFL 1.1.",
		"思源黑体/思源宋体采用 SIL OFL 1.1，可商用。"),
	rule("roboto", RiskCommercialOK, "Google", "Apache 2.0",
		[]string{"roboto"},
		"Roboto is licensed under Apache 2.0.",
		"Roboto 采用 Apache 2.0。"),
	rule("open-sans", RiskCommercialOK, "Steve Matteson", "SIL OFL 1.1",
		[]string{"open sans", "opensans"},
		"Open Sans is licensed under SIL OFL 1.1.",
		"Open Sans 采用 SIL OFL 1.1。"),
	rule("jetbrains-mono", RiskCommercialOK, "JetBrains", "SIL OFL 1.1",
		[]string{"jetbrains mono", "jetbrainsmono"},
		"JetBrains Mono is licensed under SIL OFL 1.1.",
		"JetBrains Mono 采用 SIL OFL 1.1。"),
	rule("space-grotesk", RiskCommercialOK, "Florian Karsten", "SIL OFL 1.1",
		[]string{"space grotesk", "spacegrotesk"},
		"Space Grotesk is licensed under SIL OFL 1.1.",
		"Space Grotesk 采用 SIL OFL 1.1。"),
	rule("plus-jakarta", RiskCommercialOK, "Tokotype", "SIL OFL 1.1",
		[]string{"plus jakarta sans", "plusjakartasans", "plus jakarta"},
		"Plus Jakarta Sans is licensed under SIL OFL 1.1.",
		"Plus Jakarta Sans 采用 SIL OFL 1.1。"),
	rule("playfair", RiskCommercialOK, "Claus Eggers Sørensen", "SIL OFL 1.1",
		[]string{"playfair display", "playfairdisplay", "playfair"},
		"Playfair Display is licensed under SIL OFL 1.1.",
		"Playfair Display 采用 SIL OFL 1.1。"),
	rule("lxgw", RiskCommercialOK, "LXGW", "SIL OFL 1.1",
		[]string{"lxgw wenkai", "lxgwwenkai", "霞鹜文楷", "lxgw"},
		"LXGW WenKai / 霞鹜文楷 is licensed under SIL OFL 1.1.",
		"霞鹜文楷采用 SIL OFL 1.1，可商用。"),
	rule("puhuiti", RiskCommercialOK, "Alibaba", "Alibaba PuHuiTi License",
		[]string{"alibaba puhuiti", "alibabapuhuiti", "阿里巴巴普惠体", "普惠体", "puhuiti"},
		"阿里巴巴普惠体 is free for commercial use under the Alibaba PuHuiTi license; retain the license notice.",
		"阿里巴巴普惠体可免费商用，需保留许可声明。"),
	rule("misans", RiskCommercialOK, "Xiaomi", "MiSans License",
		[]string{"misans", "mi sans"},
		"MiSans is free for commercial use under Xiaomi's MiSans license; retain the notice.",
		"MiSans 可按小米 MiSans 许可免费商用，需保留声明。"),
	rule("harmonyos", RiskCommercialOK, "Huawei", "HarmonyOS Sans License",
		[]string{"harmonyos sans", "harmonyossans", "harmonyos"},
		"HarmonyOS Sans is free for commercial use under Huawei's license; retain the notice.",
		"HarmonyOS Sans 可按华为许可免费商用，需保留声明。"),
	rule("source-sans", RiskCommercialOK, "Adobe", "SIL OFL 1.1",
		[]string{"source sans", "sourcesans", "source serif", "sourceserif", "source code"},
		"Adobe Source Sans/Serif/Code are licensed under SIL OFL 1.1.",
		"Adobe Source Sans/Serif/Code 采用 SIL OFL 1.1。"),
	rule("ibm-plex", RiskCommercialOK, "IBM", "SIL OFL 1.1",
		[]string{"ibm plex", "ibmplex"},
		"IBM Plex is licensed under SIL OFL 1.1.",
		"IBM Plex 采用 SIL OFL 1.1。"),
	rule("lato", RiskCommercialOK, "Łukasz Dziedzic", "SIL OFL 1.1",
		[]string{"lato"},
		"Lato is licensed under SIL OFL 1.1.",
		"Lato 采用 SIL OFL 1.1。"),
	rule("montserrat", RiskCommercialOK, "Julieta Ulanovsky", "SIL OFL 1.1",
		[]string{"montserrat"},
		"Montserrat is licensed under SIL OFL 1.1.",
		"Montserrat 采用 SIL OFL 1.1。"),
}

func rule(id, risk, vendor, license string, names []string, en, zh string) FontRule {
	return FontRule{ID: id, Names: names, Vendor: vendor, Risk: risk, License: license, NotesEN: en, NotesZH: zh}
}

// MatchFont returns the best catalog rule for the given names/filename.
func MatchFont(candidates ...string) *FontRule {
	haystacks := make([]string, 0, len(candidates))
	for _, c := range candidates {
		n := normalize(c)
		if n != "" {
			haystacks = append(haystacks, n)
		}
	}
	if len(haystacks) == 0 {
		return nil
	}
	var best *FontRule
	bestLen := 0
	for i := range Catalog {
		r := &Catalog[i]
		for _, name := range r.Names {
			nn := normalize(name)
			if nn == "" {
				continue
			}
			for _, h := range haystacks {
				if matchName(h, nn) && len(nn) > bestLen {
					best = r
					bestLen = len(nn)
				}
			}
		}
	}
	return best
}

func matchName(haystack, needle string) bool {
	if haystack == needle {
		return true
	}
	// Short tokens such as "din" or "lato" must be whole words.
	if len([]rune(needle)) <= 4 && isASCII(needle) {
		return hasWord(haystack, needle)
	}
	if strings.Contains(haystack, needle) {
		// Avoid Inter matching Interstate: require a boundary after short ASCII names.
		if len([]rune(needle)) <= 5 && isASCII(needle) {
			return hasWord(haystack, needle) || boundedContains(haystack, needle)
		}
		return true
	}
	compactH := strings.ReplaceAll(haystack, " ", "")
	compactN := strings.ReplaceAll(needle, " ", "")
	if compactN == "" || !strings.Contains(compactH, compactN) {
		return false
	}
	if len([]rune(compactN)) <= 5 && isASCII(compactN) {
		return compactH == compactN || strings.HasPrefix(compactH, compactN) && !unicode.IsLetter(rune(compactH[len(compactN)]))
	}
	return true
}

func boundedContains(haystack, needle string) bool {
	idx := strings.Index(haystack, needle)
	if idx < 0 {
		return false
	}
	beforeOK := idx == 0 || !unicode.IsLetter(rune(haystack[idx-1]))
	after := idx + len(needle)
	afterOK := after == len(haystack) || !unicode.IsLetter(rune(haystack[after]))
	return beforeOK && afterOK
}

func hasWord(haystack, needle string) bool {
	fields := strings.FieldsFunc(haystack, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	for _, f := range fields {
		if f == needle {
			return true
		}
	}
	// Also allow compact filename prefixes: din-regular, lato_bold
	compact := strings.ReplaceAll(haystack, " ", "")
	if compact == needle || strings.HasPrefix(compact, needle) && len(compact) > len(needle) {
		rest := compact[len(needle):]
		if rest == "" {
			return true
		}
		r := rune(rest[0])
		if !unicode.IsLetter(r) {
			return true
		}
		// regular/bold/italic suffixes
		for _, suf := range []string{"regular", "bold", "italic", "medium", "light", "black", "thin", "next", "pro"} {
			if strings.HasPrefix(rest, suf) {
				return true
			}
		}
	}
	return false
}

func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.Join(strings.Fields(s), " ")
	return s
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > 127 {
			return false
		}
	}
	return true
}

// ClassifyLicenseText maps a free-text license string onto a bucket hint.
func ClassifyLicenseText(text string) (bucket string, label string) {
	t := strings.ToLower(text)
	if t == "" {
		return "", ""
	}
	switch {
	case containsAny(t, "agpl", "gnu affero"):
		return "no_redistribution", "AGPL"
	case containsAny(t, "cc-by-nc", "cc by-nc", "noncommercial", "non-commercial", "非商业", "不得用于商业"):
		return "no_redistribution", "Non-commercial"
	case containsAny(t, "all rights reserved", "proprietary", "commercial license required"):
		return "no_redistribution", "Proprietary"
	case containsAny(t, "sil open font", "open font license", "ofl-1", "ofl 1"):
		return "commercial_ok", "SIL OFL"
	case containsAny(t, "apache license", "apache-2", "apache 2"):
		return "commercial_ok", "Apache-2.0"
	case containsAny(t, "mit license", "permission is hereby granted, free of charge"):
		return "commercial_ok", "MIT"
	case containsAny(t, "bsd 3", "bsd-3", "bsd 2", "bsd-2", "isc license"):
		return "commercial_ok", "BSD/ISC"
	case containsAny(t, "cc0", "public domain", "unlicense"):
		return "commercial_ok", "CC0/Public Domain"
	case containsAny(t, "cc-by", "cc by", "creative commons attribution"):
		return "attribution_required", "CC-BY"
	case containsAny(t, "lgpl", "gnu lesser"):
		return "attribution_required", "LGPL"
	case containsAny(t, "gpl", "gnu general public"):
		return "attribution_required", "GPL"
	case containsAny(t, "mpl", "mozilla public"):
		return "attribution_required", "MPL"
	case containsAny(t, "alibaba puhuiti", "misans", "harmonyos"):
		return "commercial_ok", "Vendor free-commercial"
	}
	return "", ""
}

func containsAny(s string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}
