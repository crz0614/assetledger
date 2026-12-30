package media

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"regexp"
	"strings"
	"unicode/utf16"
)

// Info holds extracted image rights metadata.
type Info struct {
	Format      string            `json:"format"`
	Copyright   string            `json:"copyright,omitempty"`
	Creator     string            `json:"creator,omitempty"`
	License     string            `json:"license,omitempty"`
	LicenseURL  string            `json:"license_url,omitempty"`
	Description string            `json:"description,omitempty"`
	Software    string            `json:"software,omitempty"`
	Fields      map[string]string `json:"fields,omitempty"`
}

func IsImageFile(name string) bool {
	l := strings.ToLower(name)
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".webp", ".svg", ".gif"} {
		if strings.HasSuffix(l, ext) {
			return true
		}
	}
	return false
}

func DetectFormat(data []byte, filename string) string {
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) {
		return "png"
	}
	if len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff {
		return "jpeg"
	}
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "webp"
	}
	trim := bytes.TrimSpace(data)
	if bytes.HasPrefix(trim, []byte("<svg")) || bytes.HasPrefix(trim, []byte("<?xml")) || bytes.Contains(trim[:min(len(trim), 256)], []byte("<svg")) {
		return "svg"
	}
	l := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(l, ".png"):
		return "png"
	case strings.HasSuffix(l, ".jpg"), strings.HasSuffix(l, ".jpeg"):
		return "jpeg"
	case strings.HasSuffix(l, ".webp"):
		return "webp"
	case strings.HasSuffix(l, ".svg"):
		return "svg"
	}
	return ""
}

func Parse(data []byte, filename string) *Info {
	format := DetectFormat(data, filename)
	info := &Info{Format: format, Fields: map[string]string{}}
	switch format {
	case "png":
		parsePNG(data, info)
	case "jpeg":
		parseJPEG(data, info)
	case "webp":
		parseWEBP(data, info)
	case "svg":
		parseSVG(data, info)
	}
	harvest(info)
	return info
}

func parsePNG(data []byte, info *Info) {
	if len(data) < 8 {
		return
	}
	off := 8
	for off+12 <= len(data) {
		n := int(binary.BigEndian.Uint32(data[off : off+4]))
		typ := string(data[off+4 : off+8])
		start := off + 8
		end := start + n
		if n < 0 || end+4 > len(data) {
			break
		}
		chunk := data[start:end]
		switch typ {
		case "tEXt":
			k, v := splitPNGText(chunk)
			if k != "" {
				info.Fields[k] = v
			}
		case "iTXt":
			k, v := parseITXt(chunk)
			if k != "" {
				info.Fields[k] = v
			}
		case "zTXt":
			k, _ := splitPNGText(chunk)
			if k != "" {
				info.Fields[k] = "(compressed zTXt)"
			}
		}
		if typ == "IEND" {
			break
		}
		off = end + 4
	}
}

func splitPNGText(chunk []byte) (string, string) {
	i := bytes.IndexByte(chunk, 0)
	if i < 0 {
		return "", ""
	}
	return string(chunk[:i]), string(chunk[i+1:])
}

func parseITXt(chunk []byte) (string, string) {
	i := bytes.IndexByte(chunk, 0)
	if i < 0 || i+3 >= len(chunk) {
		return "", ""
	}
	key := string(chunk[:i])
	rest := chunk[i+1:]
	if len(rest) < 2 {
		return key, ""
	}
	compFlag := rest[0]
	rest = rest[2:]
	// language tag
	j := bytes.IndexByte(rest, 0)
	if j < 0 {
		return key, ""
	}
	rest = rest[j+1:]
	k := bytes.IndexByte(rest, 0)
	if k < 0 {
		return key, ""
	}
	text := rest[k+1:]
	if compFlag != 0 {
		return key, "(compressed iTXt)"
	}
	return key, string(text)
}

func parseJPEG(data []byte, info *Info) {
	if len(data) < 4 {
		return
	}
	i := 2
	for i+4 <= len(data) {
		if data[i] != 0xff {
			i++
			continue
		}
		marker := data[i+1]
		if marker == 0xd8 || marker == 0xd9 || (marker >= 0xd0 && marker <= 0xd7) {
			i += 2
			continue
		}
		if marker == 0xda { // SOS
			break
		}
		if i+4 > len(data) {
			break
		}
		seglen := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if seglen < 2 || i+2+seglen > len(data) {
			break
		}
		payload := data[i+4 : i+2+seglen]
		switch marker {
		case 0xe1: // APP1 EXIF or XMP
			if bytes.HasPrefix(payload, []byte("Exif\x00\x00")) {
				parseEXIF(payload[6:], info)
			} else if bytes.Contains(payload[:min(len(payload), 40)], []byte("http://ns.adobe.com/xap/1.0/")) {
				parseXMP(payload, info)
			}
		case 0xed: // APP13 IPTC / Photoshop
			parseIPTC(payload, info)
		case 0xfe: // COM
			info.Fields["Comment"] = string(payload)
		}
		i += 2 + seglen
	}
}

func parseWEBP(data []byte, info *Info) {
	if len(data) < 12 {
		return
	}
	off := 12
	for off+8 <= len(data) {
		tag := string(data[off : off+4])
		n := int(binary.LittleEndian.Uint32(data[off+4 : off+8]))
		start := off + 8
		end := start + n
		if n < 0 || end > len(data) {
			break
		}
		chunk := data[start:end]
		switch tag {
		case "EXIF":
			payload := chunk
			if bytes.HasPrefix(payload, []byte("Exif\x00\x00")) {
				payload = payload[6:]
			}
			parseEXIF(payload, info)
		case "XMP ":
			parseXMP(chunk, info)
		}
		off = end
		if n%2 == 1 {
			off++
		}
	}
}

func parseSVG(data []byte, info *Info) {
	text := string(data)
	parseXMP([]byte(text), info)
	// Pull common RDF/DC tags even without a full XMP packet.
	for _, pair := range []struct{ tag, key string }{
		{"dc:rights", "Copyright"},
		{"dc:creator", "Creator"},
		{"cc:license", "License"},
		{"dc:title", "Title"},
	} {
		if v := innerXML(text, pair.tag); v != "" {
			info.Fields[pair.key] = v
		}
	}
	if m := regexp.MustCompile(`(?is)<metadata\b[^>]*>(.*?)</metadata>`).FindStringSubmatch(text); len(m) == 2 {
		info.Fields["SVGMetadata"] = strings.TrimSpace(stripTags(m[1]))
	}
	if m := regexp.MustCompile(`(?i)license[:\s]+([^\n<]+)`).FindStringSubmatch(text); len(m) == 2 {
		if info.Fields["License"] == "" {
			info.Fields["License"] = strings.TrimSpace(m[1])
		}
	}
}

func parseXMP(payload []byte, info *Info) {
	text := string(payload)
	info.Fields["XMP"] = "present"
	extract := func(keys ...string) string {
		for _, k := range keys {
			if v := innerXML(text, k); v != "" {
				return v
			}
			re := regexp.MustCompile(k + `="([^"]+)"`)
			if m := re.FindStringSubmatch(text); len(m) == 2 {
				return m[1]
			}
		}
		return ""
	}
	if v := extract("dc:rights", "photoshop:Credit"); v != "" {
		info.Fields["Copyright"] = stripTags(v)
	}
	if v := extract("dc:creator"); v != "" {
		info.Fields["Creator"] = stripTags(v)
	}
	if v := extract("cc:license", "xmpRights:WebStatement"); v != "" {
		info.Fields["License"] = v
	}
	if v := extract("dc:description"); v != "" {
		info.Fields["Description"] = stripTags(v)
	}
}

func parseIPTC(payload []byte, info *Info) {
	// Photoshop IRB: look for IPTC IIM marker 0x1C
	idx := bytes.Index(payload, []byte{0x1c})
	if idx < 0 {
		if bytes.Contains(payload, []byte("Photoshop 3.0")) {
			info.Fields["IPTC"] = "photoshop-irb"
		}
		return
	}
	data := payload[idx:]
	for len(data) >= 5 {
		if data[0] != 0x1c {
			data = data[1:]
			continue
		}
		record := data[1]
		dataset := data[2]
		n := int(binary.BigEndian.Uint16(data[3:5]))
		if n < 0 || 5+n > len(data) {
			break
		}
		val := string(data[5 : 5+n])
		if record == 2 {
			switch dataset {
			case 80:
				info.Fields["Creator"] = val
			case 116:
				info.Fields["Copyright"] = val
			case 120:
				info.Fields["Description"] = val
			case 5:
				info.Fields["Title"] = val
			}
		}
		data = data[5+n:]
	}
}

func parseEXIF(tiff []byte, info *Info) {
	if len(tiff) < 8 {
		return
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return
	}
	ifdOff := int(order.Uint32(tiff[4:8]))
	readIFD(tiff, ifdOff, order, info, 0)
}

func readIFD(tiff []byte, off int, order binary.ByteOrder, info *Info, depth int) {
	if depth > 4 || off < 0 || off+2 > len(tiff) {
		return
	}
	n := int(order.Uint16(tiff[off : off+2]))
	if n < 0 || off+2+n*12 > len(tiff) {
		return
	}
	for i := 0; i < n; i++ {
		e := off + 2 + i*12
		tag := order.Uint16(tiff[e : e+2])
		typ := order.Uint16(tiff[e+2 : e+4])
		count := int(order.Uint32(tiff[e+4 : e+8]))
		valOff := e + 8
		switch tag {
		case 0x010e:
			info.Fields["ImageDescription"] = readASCII(tiff, typ, count, valOff, order)
		case 0x0131:
			info.Fields["Software"] = readASCII(tiff, typ, count, valOff, order)
		case 0x013b:
			info.Fields["Artist"] = readASCII(tiff, typ, count, valOff, order)
		case 0x8298:
			info.Fields["Copyright"] = readASCII(tiff, typ, count, valOff, order)
		case 0x8769: // Exif IFD pointer
			ptr := int(order.Uint32(tiff[valOff : valOff+4]))
			readIFD(tiff, ptr, order, info, depth+1)
		}
	}
}

func readASCII(tiff []byte, typ uint16, count, valOff int, order binary.ByteOrder) string {
	if count <= 0 {
		return ""
	}
	size := count
	if typ == 3 {
		size = count * 2
	}
	var raw []byte
	if size <= 4 {
		raw = tiff[valOff : valOff+size]
	} else {
		ptr := int(order.Uint32(tiff[valOff : valOff+4]))
		if ptr < 0 || ptr+count > len(tiff) {
			return ""
		}
		raw = tiff[ptr : ptr+count]
	}
	if typ == 1 && len(raw) >= 2 && (raw[0] == 0xff && raw[1] == 0xfe || raw[1] == 0) {
		return decodeMaybeUTF16(raw)
	}
	return strings.TrimRight(string(raw), "\x00")
}

func decodeMaybeUTF16(raw []byte) string {
	if len(raw)%2 == 1 {
		raw = raw[:len(raw)-1]
	}
	u := make([]uint16, 0, len(raw)/2)
	for i := 0; i+1 < len(raw); i += 2 {
		u = append(u, binary.LittleEndian.Uint16(raw[i:i+2]))
	}
	return strings.TrimRight(string(utf16.Decode(u)), "\x00")
}

func harvest(info *Info) {
	get := func(keys ...string) string {
		for _, k := range keys {
			if v := strings.TrimSpace(info.Fields[k]); v != "" {
				return v
			}
		}
		return ""
	}
	info.Copyright = get("Copyright", "copyright")
	info.Creator = get("Creator", "Artist", "Author", "author", "creator")
	info.License = get("License", "license", "Copyright")
	info.LicenseURL = get("LicenseURL", "License Url")
	info.Description = get("Description", "ImageDescription", "Comment", "Title")
	info.Software = get("Software")
	if info.LicenseURL == "" {
		if u := regexp.MustCompile(`https?://[^\s]+`).FindString(info.License + " " + info.Copyright); u != "" {
			info.LicenseURL = u
		}
	}
}

func innerXML(text, tag string) string {
	re := regexp.MustCompile(`(?is)<` + regexp.QuoteMeta(tag) + `\b[^>]*>(.*?)</` + regexp.QuoteMeta(tag) + `>`)
	m := re.FindStringSubmatch(text)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(stripTags(m[1]))
}

func stripTags(s string) string {
	re := regexp.MustCompile(`(?is)<[^>]+>`)
	s = re.ReplaceAllString(s, " ")
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(strings.Join(strings.Fields(s), " ")))
	// unescape for display
	out := buf.String()
	out = strings.ReplaceAll(out, "&amp;", "&")
	out = strings.ReplaceAll(out, "&lt;", "<")
	out = strings.ReplaceAll(out, "&gt;", ">")
	return strings.TrimSpace(strings.Join(strings.Fields(s), " "))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
