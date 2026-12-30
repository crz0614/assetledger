package report

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/crz0614/assetledger/internal/model"
)

func JSON(rep *model.Report) ([]byte, error) {
	return json.MarshalIndent(rep, "", "  ")
}

func Text(rep *model.Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "AssetLedger %s\n", rep.Version)
	fmt.Fprintf(&b, "Target: %s (%s)\n", rep.Target, rep.TargetKind)
	fmt.Fprintf(&b, "Scanned: %s\n", rep.ScannedAt.Format(time.RFC3339))
	fmt.Fprintf(&b, "Brand: %s  Client: %s\n", dash(rep.Brand), dash(rep.Client))
	fmt.Fprintf(&b, "Verdict: %s\n", verdictLabel(rep.Verdict, rep.Lang))
	fmt.Fprintf(&b, "Counts: commercial_ok=%d attribution_required=%d no_redistribution=%d source_unknown=%d gdpr=%d total=%d\n\n",
		rep.Counts.CommercialOK, rep.Counts.AttributionRequired, rep.Counts.NoRedistribution, rep.Counts.SourceUnknown, rep.Counts.GDPR, rep.Counts.Total)
	for _, f := range rep.Findings {
		fmt.Fprintf(&b, "[%s] %s\n  %s\n", f.Bucket, f.Title, f.Path)
		if f.SHA256 != "" {
			fmt.Fprintf(&b, "  sha256=%s\n", f.SHA256)
		}
		for _, e := range evidence(f, rep.Lang) {
			fmt.Fprintf(&b, "  - %s\n", e)
		}
		fmt.Fprintf(&b, "  remediation: %s\n\n", remediation(f, rep.Lang))
	}
	if len(rep.Findings) == 0 {
		b.WriteString("No findings.\n")
	}
	return b.String()
}

func Markdown(rep *model.Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# AssetLedger Compliance Report\n\n")
	fmt.Fprintf(&b, "- **Target:** `%s` (%s)\n", rep.Target, rep.TargetKind)
	fmt.Fprintf(&b, "- **Scanned:** %s\n", rep.ScannedAt.Format(time.RFC3339))
	fmt.Fprintf(&b, "- **Brand:** %s\n", dash(rep.Brand))
	fmt.Fprintf(&b, "- **Client:** %s\n", dash(rep.Client))
	fmt.Fprintf(&b, "- **Verdict:** %s\n\n", verdictLabel(rep.Verdict, rep.Lang))
	fmt.Fprintf(&b, "## Summary\n\n")
	fmt.Fprintf(&b, "| Bucket | Count |\n|---|---:|\n")
	fmt.Fprintf(&b, "| commercial_ok | %d |\n", rep.Counts.CommercialOK)
	fmt.Fprintf(&b, "| attribution_required | %d |\n", rep.Counts.AttributionRequired)
	fmt.Fprintf(&b, "| no_redistribution | %d |\n", rep.Counts.NoRedistribution)
	fmt.Fprintf(&b, "| source_unknown | %d |\n", rep.Counts.SourceUnknown)
	fmt.Fprintf(&b, "| GDPR / remote CDN | %d |\n\n", rep.Counts.GDPR)
	fmt.Fprintf(&b, "## Findings\n\n")
	if len(rep.Findings) == 0 {
		b.WriteString("_No findings._\n")
		return b.String()
	}
	for _, f := range rep.Findings {
		fmt.Fprintf(&b, "### %s\n\n", title(f, rep.Lang))
		fmt.Fprintf(&b, "- Bucket: `%s`\n- Kind: `%s`\n- Path: `%s`\n", f.Bucket, f.Kind, f.Path)
		if f.SHA256 != "" {
			fmt.Fprintf(&b, "- SHA-256: `%s`\n", f.SHA256)
		}
		b.WriteString("- Evidence:\n")
		for _, e := range evidence(f, rep.Lang) {
			fmt.Fprintf(&b, "  - %s\n", e)
		}
		fmt.Fprintf(&b, "- Remediation: %s\n\n", remediation(f, rep.Lang))
	}
	fmt.Fprintf(&b, "## SHA-256 Manifest\n\n| Path | Kind | Bucket | SHA-256 |\n|---|---|---|---|\n")
	for _, m := range rep.Manifest {
		fmt.Fprintf(&b, "| `%s` | %s | %s | `%s` |\n", m.Path, m.Kind, m.Bucket, m.SHA256)
	}
	return b.String()
}

func HTML(rep *model.Report) string {
	lang := rep.Lang
	if lang == "" {
		lang = model.LangBilingual
	}
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"")
	if lang == model.LangZH {
		b.WriteString("zh-CN")
	} else {
		b.WriteString("en")
	}
	b.WriteString("\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">")
	fmt.Fprintf(&b, "<title>%s — Compliance Certificate</title>", html.EscapeString(dash(rep.Brand)))
	b.WriteString(certCSS)
	b.WriteString("</head><body><article class=\"cert\">")

	b.WriteString("<header class=\"cert-head\">")
	b.WriteString("<div class=\"brand-block\">")
	fmt.Fprintf(&b, "<p class=\"kicker\">%s</p>", pair(lang, "Compliance Certificate", "合规证书"))
	fmt.Fprintf(&b, "<h1>%s</h1>", html.EscapeString(dash(rep.Brand)))
	fmt.Fprintf(&b, "<p class=\"client\">%s %s</p>", pair(lang, "Prepared for", "呈交客户"), html.EscapeString(dash(rep.Client)))
	b.WriteString("</div>")
	fmt.Fprintf(&b, "<div class=\"badge badge-%s\"><span>%s</span><strong>%s</strong></div>",
		html.EscapeString(rep.Verdict), pair(lang, "Executive verdict", "总体结论"), html.EscapeString(verdictLabel(rep.Verdict, lang)))
	b.WriteString("</header>")

	b.WriteString("<section class=\"meta-grid\">")
	meta := [][2]string{
		{pair(lang, "Target", "审计对象"), html.EscapeString(rep.Target)},
		{pair(lang, "Target type", "对象类型"), html.EscapeString(rep.TargetKind)},
		{pair(lang, "Scanned at", "扫描时间"), html.EscapeString(rep.ScannedAt.Format(time.RFC3339))},
		{pair(lang, "Tool", "工具"), "AssetLedger " + html.EscapeString(rep.Version)},
	}
	for _, m := range meta {
		fmt.Fprintf(&b, "<div><span>%s</span><strong>%s</strong></div>", m[0], m[1])
	}
	b.WriteString("</section>")

	b.WriteString("<section class=\"counts\">")
	countCards := []struct {
		key, en, zh string
		n           int
	}{
		{model.BucketCommercialOK, "Commercial OK", "可商用", rep.Counts.CommercialOK},
		{model.BucketAttributionRequired, "Attribution required", "需署名", rep.Counts.AttributionRequired},
		{model.BucketNoRedistribution, "No redistribution", "禁止再分发", rep.Counts.NoRedistribution},
		{model.BucketSourceUnknown, "Source unknown", "来源不明", rep.Counts.SourceUnknown},
	}
	for _, c := range countCards {
		fmt.Fprintf(&b, "<div class=\"count %s\"><span>%s</span><strong>%d</strong></div>", c.key, pair(lang, c.en, c.zh), c.n)
	}
	b.WriteString("</section>")

	if rep.Counts.GDPR > 0 {
		fmt.Fprintf(&b, "<p class=\"gdpr-note\">%s</p>", pair(lang,
			fmt.Sprintf("%d remote font/CDN finding(s) include GDPR self-hosting guidance.", rep.Counts.GDPR),
			fmt.Sprintf("%d 项远程字体/CDN 发现附带 GDPR 自托管整改建议。", rep.Counts.GDPR)))
	}

	buckets := []string{model.BucketNoRedistribution, model.BucketSourceUnknown, model.BucketAttributionRequired, model.BucketCommercialOK}
	for _, bucket := range buckets {
		fmt.Fprintf(&b, "<section class=\"bucket\"><h2>%s</h2>", pair(lang, bucketTitleEN(bucket), bucketTitleZH(bucket)))
		n := 0
		for _, f := range rep.Findings {
			if f.Bucket != bucket {
				continue
			}
			n++
			b.WriteString("<article class=\"finding\">")
			fmt.Fprintf(&b, "<h3>%s</h3>", html.EscapeString(title(f, lang)))
			fmt.Fprintf(&b, "<p class=\"path\">%s</p>", html.EscapeString(f.Path))
			if f.SHA256 != "" {
				fmt.Fprintf(&b, "<p class=\"sha\">SHA-256 %s</p>", html.EscapeString(f.SHA256))
			}
			b.WriteString("<ul>")
			for _, e := range evidence(f, lang) {
				fmt.Fprintf(&b, "<li>%s</li>", html.EscapeString(e))
			}
			b.WriteString("</ul>")
			fmt.Fprintf(&b, "<p class=\"fix\"><strong>%s</strong> %s</p>", pair(lang, "Remediation:", "整改："), html.EscapeString(remediation(f, lang)))
			b.WriteString("</article>")
		}
		if n == 0 {
			fmt.Fprintf(&b, "<p class=\"empty\">%s</p>", pair(lang, "None.", "无。"))
		}
		b.WriteString("</section>")
	}

	fmt.Fprintf(&b, "<section class=\"manifest\"><h2>%s</h2>", pair(lang, "SHA-256 asset manifest", "SHA-256 资产清单"))
	if len(rep.Manifest) == 0 {
		fmt.Fprintf(&b, "<p class=\"empty\">%s</p>", pair(lang, "No hashed font or image files.", "没有可哈希的字体或图片文件。"))
	} else {
		b.WriteString("<table><thead><tr>")
		fmt.Fprintf(&b, "<th>%s</th><th>%s</th><th>%s</th><th>SHA-256</th>", pair(lang, "Path", "路径"), pair(lang, "Kind", "类型"), pair(lang, "Bucket", "分类"))
		b.WriteString("</tr></thead><tbody>")
		for _, m := range rep.Manifest {
			fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td>%s</td><td class=\"mono\">%s</td></tr>",
				html.EscapeString(m.Path), html.EscapeString(m.Kind), html.EscapeString(m.Bucket), html.EscapeString(m.SHA256))
		}
		b.WriteString("</tbody></table>")
	}
	b.WriteString("</section>")

	b.WriteString("<section class=\"signoff\">")
	fmt.Fprintf(&b, "<h2>%s</h2>", pair(lang, "Sign-off", "签核"))
	fmt.Fprintf(&b, "<p>%s</p>", pair(lang,
		"This certificate records an automated licensing audit of the named delivery package. It is not a substitute for legal advice. Restricted and unknown assets must be cleared before client handover.",
		"本证书记录对指定交付包的自动化授权审计，不构成法律意见。限制再分发与来源不明资产须在交付客户前完成清权。"))
	b.WriteString("<div class=\"sign-grid\">")
	fmt.Fprintf(&b, "<div><span>%s</span><em></em></div>", pair(lang, "Auditor", "审计人"))
	fmt.Fprintf(&b, "<div><span>%s</span><em></em></div>", pair(lang, "Date", "日期"))
	fmt.Fprintf(&b, "<div><span>%s</span><em></em></div>", pair(lang, "Client acknowledgement", "客户确认"))
	b.WriteString("</div></section>")

	b.WriteString("<p class=\"print-hint noprint\">")
	b.WriteString(pair(lang, "Use the browser print dialog and choose Save as PDF.", "使用浏览器打印并选择“另存为 PDF”。"))
	b.WriteString("</p>")
	b.WriteString("</article></body></html>")
	return b.String()
}

func Render(rep *model.Report, format string) ([]byte, string, error) {
	switch strings.ToLower(format) {
	case "", "text", "txt":
		return []byte(Text(rep)), "text/plain; charset=utf-8", nil
	case "json":
		data, err := JSON(rep)
		return data, "application/json; charset=utf-8", err
	case "md", "markdown":
		return []byte(Markdown(rep)), "text/markdown; charset=utf-8", nil
	case "html":
		return []byte(HTML(rep)), "text/html; charset=utf-8", nil
	default:
		return nil, "", fmt.Errorf("unknown format %q", format)
	}
}

func pair(lang, en, zh string) string {
	switch lang {
	case model.LangZH:
		return zh
	case model.LangEN:
		return en
	default:
		return en + " / " + zh
	}
}

func title(f model.Finding, lang string) string {
	switch lang {
	case model.LangZH:
		return f.TitleZH
	case model.LangEN:
		return f.Title
	default:
		if f.TitleZH != "" && f.TitleZH != f.Title {
			return f.Title + " / " + f.TitleZH
		}
		return f.Title
	}
}

func evidence(f model.Finding, lang string) []string {
	switch lang {
	case model.LangZH:
		if len(f.EvidenceZH) > 0 {
			return f.EvidenceZH
		}
		return f.Evidence
	case model.LangEN:
		return f.Evidence
	default:
		if len(f.EvidenceZH) == 0 {
			return f.Evidence
		}
		out := make([]string, 0, len(f.Evidence))
		for i, e := range f.Evidence {
			if i < len(f.EvidenceZH) && f.EvidenceZH[i] != e {
				out = append(out, e+" / "+f.EvidenceZH[i])
			} else {
				out = append(out, e)
			}
		}
		return out
	}
}

func remediation(f model.Finding, lang string) string {
	switch lang {
	case model.LangZH:
		if f.RemediationZH != "" {
			return f.RemediationZH
		}
		return f.Remediation
	case model.LangEN:
		return f.Remediation
	default:
		if f.RemediationZH != "" && f.RemediationZH != f.Remediation {
			return f.Remediation + " / " + f.RemediationZH
		}
		return f.Remediation
	}
}

func verdictLabel(v, lang string) string {
	en, zh := v, v
	switch v {
	case model.VerdictPass:
		en, zh = "PASS — commercial delivery OK", "通过 — 可商业交付"
	case model.VerdictPassWithAttribution:
		en, zh = "PASS WITH ATTRIBUTION", "通过（需署名）"
	case model.VerdictReview:
		en, zh = "REVIEW — unknown sources remain", "复核 — 仍有来源不明资产"
	case model.VerdictFail:
		en, zh = "FAIL — redistribution blocked", "不通过 — 存在禁止再分发资产"
	}
	return pair(lang, en, zh)
}

func bucketTitleEN(b string) string {
	switch b {
	case model.BucketCommercialOK:
		return "Commercial OK"
	case model.BucketAttributionRequired:
		return "Attribution required"
	case model.BucketNoRedistribution:
		return "No redistribution"
	default:
		return "Source unknown"
	}
}

func bucketTitleZH(b string) string {
	switch b {
	case model.BucketCommercialOK:
		return "可商用"
	case model.BucketAttributionRequired:
		return "需署名"
	case model.BucketNoRedistribution:
		return "禁止再分发"
	default:
		return "来源不明"
	}
}

func dash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

const certCSS = `<style>
:root { --ink:#1b1a17; --muted:#5c584f; --line:#d9d1c3; --paper:#f7f1e6; --card:#fffdf8; --fail:#8f1d1d; --review:#8a5a00; --ok:#1f5c3a; --attr:#1d4e89; }
* { box-sizing:border-box; }
body { margin:0; background:#ece4d6; color:var(--ink); font:15px/1.5 "Iowan Old Style","Palatino Linotype",Palatino,"Songti SC",serif; }
.cert { max-width:920px; margin:32px auto; background:var(--card); border:1px solid var(--line); padding:40px 48px 56px; box-shadow:0 18px 50px rgba(40,30,10,.08); }
.cert-head { display:flex; justify-content:space-between; gap:24px; border-bottom:2px solid var(--ink); padding-bottom:20px; }
.kicker { letter-spacing:.16em; text-transform:uppercase; font-size:11px; color:var(--muted); margin:0 0 8px; }
h1 { margin:0; font-size:34px; letter-spacing:-.02em; }
.client { margin:8px 0 0; color:var(--muted); }
.badge { min-width:220px; border:1px solid var(--line); padding:14px 16px; text-align:right; }
.badge span { display:block; font-size:11px; letter-spacing:.12em; text-transform:uppercase; color:var(--muted); }
.badge strong { display:block; margin-top:6px; font-size:16px; }
.badge-fail { border-color:var(--fail); color:var(--fail); }
.badge-review { border-color:var(--review); color:var(--review); }
.badge-pass, .badge-pass_with_attribution { border-color:var(--ok); color:var(--ok); }
.meta-grid, .counts, .sign-grid { display:grid; gap:12px; }
.meta-grid { grid-template-columns:repeat(2,1fr); margin:22px 0; }
.meta-grid span, .count span, .sign-grid span { display:block; font-size:11px; letter-spacing:.04em; text-transform:uppercase; color:var(--muted); }
.counts { grid-template-columns:repeat(4,1fr); margin:8px 0 24px; }
.count { background:var(--paper); padding:12px 14px; border-top:3px solid var(--line); }
.count strong { font-size:28px; }
.count.no_redistribution { border-color:var(--fail); }
.count.source_unknown { border-color:var(--review); }
.count.attribution_required { border-color:var(--attr); }
.count.commercial_ok { border-color:var(--ok); }
h2 { font-size:18px; margin:28px 0 10px; border-bottom:1px solid var(--line); padding-bottom:6px; }
.finding { padding:12px 0; border-bottom:1px dashed var(--line); }
.finding h3 { margin:0 0 4px; font-size:16px; }
.path, .sha, .empty, .gdpr-note { color:var(--muted); }
.sha, .mono { font-family:ui-monospace,SFMono-Regular,Menlo,monospace; font-size:12px; word-break:break-all; }
.fix { margin:8px 0 0; }
table { width:100%; border-collapse:collapse; font-size:13px; }
th, td { border-bottom:1px solid var(--line); text-align:left; padding:6px 4px; vertical-align:top; }
.sign-grid { grid-template-columns:repeat(3,1fr); margin-top:16px; }
.sign-grid em { display:block; height:42px; border-bottom:1px solid var(--ink); }
.print-hint { margin-top:28px; color:var(--muted); }
@media print {
  body { background:#fff; }
  .cert { margin:0; box-shadow:none; border:none; max-width:none; padding:0; }
  .noprint { display:none; }
  .finding, .bucket, .manifest { break-inside:avoid; }
  a { color:inherit; text-decoration:none; }
}
@media (max-width:720px) {
  .cert { margin:0; padding:24px 18px; }
  .cert-head, .meta-grid, .counts, .sign-grid { grid-template-columns:1fr; display:grid; }
  .badge { text-align:left; }
}
</style>`
