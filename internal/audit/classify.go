package audit

import (
	"fmt"
	"path"
	"strings"

	"github.com/crz0614/assetledger/internal/deps"
	"github.com/crz0614/assetledger/internal/fonts"
	"github.com/crz0614/assetledger/internal/ledger"
	"github.com/crz0614/assetledger/internal/media"
	"github.com/crz0614/assetledger/internal/model"
	"github.com/crz0614/assetledger/internal/rules"
	"github.com/crz0614/assetledger/internal/webscan"
)

func classifyFont(filePath, sha string, info *fonts.Info, led *ledger.File) model.Finding {
	f := model.Finding{
		ID:     "font:" + sha[:12],
		Kind:   model.KindFont,
		Path:   filePath,
		SHA256: sha,
		Meta:   map[string]string{},
	}
	if info != nil {
		f.Meta["format"] = info.Format
		f.Meta["family"] = info.Family
		f.Meta["subfamily"] = info.Subfamily
		f.Meta["fstype"] = info.Embedding.Label
		if info.License != "" {
			f.License = info.License
		}
		if info.Family != "" {
			f.Evidence = append(f.Evidence, "name.family="+info.Family)
			f.EvidenceZH = append(f.EvidenceZH, "name 表字体族="+info.Family)
		}
		if info.Copyright != "" {
			f.Evidence = append(f.Evidence, "copyright="+trim(info.Copyright, 180))
			f.EvidenceZH = append(f.EvidenceZH, "版权声明="+trim(info.Copyright, 180))
		}
		if info.Manufacturer != "" {
			f.Evidence = append(f.Evidence, "manufacturer="+info.Manufacturer)
			f.EvidenceZH = append(f.EvidenceZH, "厂商="+info.Manufacturer)
		}
		if info.License != "" {
			f.Evidence = append(f.Evidence, "license="+trim(info.License, 180))
			f.EvidenceZH = append(f.EvidenceZH, "许可说明="+trim(info.License, 180))
		}
		if info.LicenseURL != "" {
			f.Evidence = append(f.Evidence, "license_url="+info.LicenseURL)
			f.EvidenceZH = append(f.EvidenceZH, "许可链接="+info.LicenseURL)
		}
		if info.HasOS2 {
			f.Evidence = append(f.Evidence, fmt.Sprintf("OS/2 fsType=0x%04X (%s)", info.Embedding.Raw, info.Embedding.Label))
			f.EvidenceZH = append(f.EvidenceZH, fmt.Sprintf("OS/2 fsType=0x%04X（%s）", info.Embedding.Raw, embeddingZH(info.Embedding.Label)))
		}
		if info.Partial {
			f.Evidence = append(f.Evidence, info.Notes...)
			f.EvidenceZH = append(f.EvidenceZH, "WOFF2 仅解析文件头/文件名，完整表数据未解压")
		}
	}
	f.Evidence = append(f.Evidence, "sha256="+sha, "path="+filePath)
	f.EvidenceZH = append(f.EvidenceZH, "SHA-256="+sha, "路径="+filePath)

	if rec, ok := led.Lookup(sha); ok {
		f.Bucket = rec.Bucket
		f.License = rec.License
		f.Rule = "ledger"
		f.Title = "Ledger-approved font: " + displayName(info, filePath)
		f.TitleZH = "权利账本已批准字体：" + displayName(info, filePath)
		f.Evidence = append(f.Evidence, "ledger license="+rec.License, "ledger note="+rec.Note)
		f.EvidenceZH = append(f.EvidenceZH, "账本许可="+rec.License, "账本备注="+rec.Note)
		f.Remediation = "Keep the ledger record with the delivery package and retain the approved license notice."
		f.RemediationZH = "请将权利账本记录随交付包一并保留，并保留已批准的许可声明。"
		return f
	}

	rule := rules.MatchFont(safe(info, func(i *fonts.Info) string { return i.Family }),
		safe(info, func(i *fonts.Info) string { return i.FullName }),
		safe(info, func(i *fonts.Info) string { return i.PostScript }),
		safe(info, func(i *fonts.Info) string { return i.Manufacturer }),
		path.Base(filePath))

	if info != nil && info.HasOS2 && info.Embedding.Restricted {
		f.Bucket = model.BucketNoRedistribution
		f.Rule = "fstype-restricted"
		f.Title = "Restricted embedding: " + displayName(info, filePath)
		f.TitleZH = "限制嵌入字体：" + displayName(info, filePath)
		f.Remediation = "OS/2 fsType marks this font as Restricted License embedding. Remove the file from the delivery package or replace it with an OFL/Apache font, unless a ledger-approved webfont license exists."
		f.RemediationZH = "OS/2 fsType 标记为限制嵌入。请从交付包移除该文件，或替换为 OFL/Apache 字体，除非权利账本中已有 webfont 授权记录。"
		return f
	}

	if rule != nil && rule.Risk == rules.RiskHighCommercial {
		f.Bucket = model.BucketNoRedistribution
		f.Rule = rule.ID
		f.License = rule.License
		f.Title = "High-risk commercial font: " + displayName(info, filePath)
		f.TitleZH = "高风险商业字体：" + displayName(info, filePath)
		f.Evidence = append(f.Evidence, "matched rule "+rule.ID+" ("+rule.Vendor+")")
		f.EvidenceZH = append(f.EvidenceZH, "命中规则 "+rule.ID+"（"+rule.Vendor+"）")
		f.Remediation = rule.NotesEN + " Record a purchased license in assetledger.ledger.json with `assetledger ledger approve` if redistribution is granted."
		f.RemediationZH = rule.NotesZH + " 若已获得再分发授权，请使用 `assetledger ledger approve` 写入 assetledger.ledger.json。"
		return f
	}

	if rule != nil && rule.Risk == rules.RiskCommercialOK {
		f.Bucket = model.BucketCommercialOK
		f.Rule = rule.ID
		f.License = first(f.License, rule.License)
		f.Title = "Commercial-OK font: " + displayName(info, filePath)
		f.TitleZH = "可商用字体：" + displayName(info, filePath)
		f.Evidence = append(f.Evidence, "matched rule "+rule.ID)
		f.EvidenceZH = append(f.EvidenceZH, "命中规则 "+rule.ID)
		f.Remediation = rule.NotesEN + " Keep the original license notice with the font files."
		f.RemediationZH = rule.NotesZH + " 请随字体文件保留原始许可声明。"
		return f
	}

	licenseText := ""
	if info != nil {
		licenseText = info.License + " " + info.LicenseURL + " " + info.Copyright
	}
	if bucket, label := rules.ClassifyLicenseText(licenseText); bucket != "" {
		f.Bucket = bucket
		f.License = first(f.License, label)
		f.Rule = "license-text"
		f.Title = "Font license text: " + displayName(info, filePath)
		f.TitleZH = "字体许可文本：" + displayName(info, filePath)
		f.Remediation = remediationForBucket(bucket)
		f.RemediationZH = remediationForBucketZH(bucket)
		return f
	}

	if info != nil && info.HasOS2 && info.Embedding.PreviewPrint {
		f.Bucket = model.BucketAttributionRequired
		f.Rule = "fstype-preview-print"
		f.Title = "Preview & print embedding: " + displayName(info, filePath)
		f.TitleZH = "预览与打印嵌入字体：" + displayName(info, filePath)
		f.Remediation = "fsType allows preview & print embedding only. Document the restriction, avoid editable redistribution, and confirm the webfont grant."
		f.RemediationZH = "fsType 仅允许预览与打印嵌入。请书面记录该限制，避免可编辑再分发，并确认 webfont 授权。"
		return f
	}

	f.Bucket = model.BucketSourceUnknown
	f.Rule = "unmatched-font"
	f.Title = "Unknown font source: " + displayName(info, filePath)
	f.TitleZH = "来源不明字体：" + displayName(info, filePath)
	f.Remediation = "No commercial-OK rule, open license text, or ledger approval was found. Identify the foundry license or replace the font before delivery."
	f.RemediationZH = "未匹配到可商用规则、开源许可文本或账本批准记录。交付前请确认厂商许可，或更换字体。"
	return f
}

func classifyRemote(ref webscan.Ref) model.Finding {
	family := ref.Family
	if family == "" {
		family = path.Base(ref.URL)
	}
	f := model.Finding{
		ID:   "remote:" + shortHash(ref.URL+ref.Source),
		Kind: model.KindRemoteFont,
		Path: ref.Source + " -> " + ref.URL,
		GDPR: ref.Remote,
		Meta: map[string]string{"url": ref.URL, "family": family, "cdn": ref.CDNName},
		Rule: "remote-cdn",
	}
	if ref.Kind == "image" {
		f.Kind = model.KindRemoteAsset
	}
	f.Evidence = []string{ref.Evidence, "url=" + ref.URL, "source=" + ref.Source}
	f.EvidenceZH = []string{ref.Evidence, "链接=" + ref.URL, "来源=" + ref.Source}

	rule := rules.MatchFont(family, ref.URL)
	switch {
	case rule != nil && rule.Risk == rules.RiskHighCommercial:
		f.Bucket = model.BucketNoRedistribution
		f.License = rule.License
		f.Title = "Remote commercial font: " + family
		f.TitleZH = "远程商业字体：" + family
		f.Remediation = rule.NotesEN + " Self-host only with a valid webfont license."
		f.RemediationZH = rule.NotesZH + " 仅在持有有效 webfont 授权时自托管。"
	case rule != nil && rule.Risk == rules.RiskCommercialOK:
		f.Bucket = model.BucketCommercialOK
		f.License = rule.License
		f.Title = "Remote open font: " + family
		f.TitleZH = "远程开源字体：" + family
		f.Remediation = rule.NotesEN + " Self-host the files to avoid third-party font CDNs."
		f.RemediationZH = rule.NotesZH + " 请自托管字体文件，避免第三方字体 CDN。"
	default:
		f.Bucket = model.BucketSourceUnknown
		f.Title = "Remote font/CDN: " + family
		f.TitleZH = "远程字体/CDN：" + family
		f.Remediation = "Identify the remote font license and self-host the files."
		f.RemediationZH = "请确认远程字体许可并改为自托管。"
	}
	if ref.Google {
		f.GDPR = true
		f.Evidence = append(f.Evidence, "Google Fonts CDN detected (fonts.googleapis.com / fonts.gstatic.com)")
		f.EvidenceZH = append(f.EvidenceZH, "检测到 Google Fonts CDN（fonts.googleapis.com / fonts.gstatic.com）")
		f.Remediation += " GDPR: loading Google Fonts sends visitor IP addresses to Google. Download the files and serve them from your own origin."
		f.RemediationZH += " GDPR：加载 Google Fonts 会将访客 IP 发送至 Google。请下载字体并改为同源自托管。"
	} else if ref.CDN {
		f.GDPR = true
		f.Evidence = append(f.Evidence, "third-party font CDN: "+ref.CDNName)
		f.EvidenceZH = append(f.EvidenceZH, "第三方字体 CDN："+ref.CDNName)
		f.Remediation += " GDPR: third-party font CDNs disclose visitor IPs. Self-host after confirming the license."
		f.RemediationZH += " GDPR：第三方字体 CDN 会暴露访客 IP。确认许可后请自托管。"
	}
	return f
}

func classifyImage(filePath, sha string, info *media.Info, led *ledger.File) model.Finding {
	f := model.Finding{
		ID:     "image:" + sha[:12],
		Kind:   model.KindImage,
		Path:   filePath,
		SHA256: sha,
		Meta:   map[string]string{},
	}
	if info != nil {
		f.Meta["format"] = info.Format
		if info.Copyright != "" {
			f.Evidence = append(f.Evidence, "copyright="+info.Copyright)
			f.EvidenceZH = append(f.EvidenceZH, "版权="+info.Copyright)
		}
		if info.Creator != "" {
			f.Evidence = append(f.Evidence, "creator="+info.Creator)
			f.EvidenceZH = append(f.EvidenceZH, "创作者="+info.Creator)
		}
		if info.License != "" {
			f.License = info.License
			f.Evidence = append(f.Evidence, "license="+trim(info.License, 180))
			f.EvidenceZH = append(f.EvidenceZH, "许可="+trim(info.License, 180))
		}
		if info.LicenseURL != "" {
			f.Evidence = append(f.Evidence, "license_url="+info.LicenseURL)
			f.EvidenceZH = append(f.EvidenceZH, "许可链接="+info.LicenseURL)
		}
	}
	f.Evidence = append(f.Evidence, "sha256="+sha, "path="+filePath)
	f.EvidenceZH = append(f.EvidenceZH, "SHA-256="+sha, "路径="+filePath)

	if rec, ok := led.Lookup(sha); ok {
		f.Bucket = rec.Bucket
		f.License = rec.License
		f.Rule = "ledger"
		f.Title = "Ledger-approved image: " + path.Base(filePath)
		f.TitleZH = "权利账本已批准图片：" + path.Base(filePath)
		f.Evidence = append(f.Evidence, "ledger license="+rec.License)
		f.EvidenceZH = append(f.EvidenceZH, "账本许可="+rec.License)
		f.Remediation = "Retain the ledger approval and license notice with the delivery."
		f.RemediationZH = "请随交付保留账本批准记录与许可声明。"
		return f
	}

	text := ""
	if info != nil {
		text = info.License + " " + info.LicenseURL + " " + info.Copyright + " " + info.Description
	}
	if bucket, label := rules.ClassifyLicenseText(text); bucket != "" {
		f.Bucket = bucket
		f.License = first(f.License, label)
		f.Rule = "image-metadata"
		f.Title = "Image metadata license: " + path.Base(filePath)
		f.TitleZH = "图片元数据许可：" + path.Base(filePath)
		f.Remediation = remediationForBucket(bucket)
		f.RemediationZH = remediationForBucketZH(bucket)
		return f
	}
	if info != nil && info.Copyright != "" && strings.Contains(strings.ToLower(info.Copyright), "all rights reserved") {
		f.Bucket = model.BucketNoRedistribution
		f.Rule = "all-rights-reserved"
		f.Title = "All-rights-reserved image: " + path.Base(filePath)
		f.TitleZH = "保留所有权利的图片：" + path.Base(filePath)
		f.Remediation = "The image claims all rights reserved. Obtain a commercial license or replace the asset."
		f.RemediationZH = "该图片声明保留所有权利。请取得商业授权或更换素材。"
		return f
	}

	f.Bucket = model.BucketSourceUnknown
	f.Rule = "image-unknown"
	f.Title = "Unknown image rights: " + path.Base(filePath)
	f.TitleZH = "权利不明图片：" + path.Base(filePath)
	f.Remediation = "No copyright/license metadata or ledger record was found. Confirm the stock/license source or replace the image. Approve cleared files with `assetledger ledger approve`."
	f.RemediationZH = "未发现版权/许可元数据或账本记录。请确认图库/许可来源或更换图片。已清权文件可用 `assetledger ledger approve` 批准。"
	return f
}

func classifyDep(item deps.Item) model.Finding {
	f := model.Finding{
		ID:       "dep:" + shortHash(item.Path+item.Name+item.Version),
		Kind:     item.Kind,
		Path:     item.Path,
		Bucket:   item.Bucket,
		License:  item.License,
		Rule:     "dependency-license",
		Evidence: item.Evidence,
	}
	if f.Kind == "" {
		f.Kind = model.KindDependency
	}
	if f.Bucket == "" {
		f.Bucket = model.BucketSourceUnknown
	}
	name := item.Name
	if item.Version != "" {
		name += "@" + item.Version
	}
	f.Title = "Dependency/license: " + name
	f.TitleZH = "依赖/许可：" + name
	f.EvidenceZH = append([]string{}, item.Evidence...)
	f.Remediation = remediationForBucket(f.Bucket)
	f.RemediationZH = remediationForBucketZH(f.Bucket)
	if f.Bucket == model.BucketAttributionRequired {
		f.Remediation = "Copyleft license detected (" + first(item.License, "GPL/LGPL/MPL") + "). Ship corresponding source or notices as required, or replace the dependency."
		f.RemediationZH = "检测到著佐权许可（" + first(item.License, "GPL/LGPL/MPL") + "）。请按许可提供对应源码或声明，或更换依赖。"
	}
	if f.Bucket == model.BucketNoRedistribution {
		f.Remediation = "AGPL or non-commercial license detected. Do not ship this dependency in a commercial delivery without a compatible grant."
		f.RemediationZH = "检测到 AGPL 或非商业许可。未获得兼容授权前，不要将其放入商业交付包。"
	}
	return f
}

func displayName(info *fonts.Info, filePath string) string {
	if info != nil && info.Family != "" {
		return info.Family
	}
	return path.Base(filePath)
}

func embeddingZH(label string) string {
	switch label {
	case "restricted_license":
		return "限制许可嵌入"
	case "preview_print":
		return "预览与打印"
	case "editable":
		return "可编辑嵌入"
	default:
		return "可安装嵌入"
	}
}

func remediationForBucket(bucket string) string {
	switch bucket {
	case model.BucketCommercialOK:
		return "Retain the license notice with the delivered files."
	case model.BucketAttributionRequired:
		return "Provide the required attribution and license notice in the delivery package."
	case model.BucketNoRedistribution:
		return "Remove the asset or replace it with a commercially licensed alternative."
	default:
		return "Identify the rights holder and license before delivery, then record approval in the ledger."
	}
}

func remediationForBucketZH(bucket string) string {
	switch bucket {
	case model.BucketCommercialOK:
		return "请随交付文件保留许可声明。"
	case model.BucketAttributionRequired:
		return "请在交付包中提供所需署名与许可声明。"
	case model.BucketNoRedistribution:
		return "请移除该资产，或替换为具备商业授权的替代品。"
	default:
		return "交付前确认权利人与许可，并在权利账本中记录批准。"
	}
}

func trim(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func first(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func safe(info *fonts.Info, fn func(*fonts.Info) string) string {
	if info == nil {
		return ""
	}
	return fn(info)
}

func shortHash(s string) string {
	// stable short id from content without importing extra packages
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return fmt.Sprintf("%08x", h)
}
