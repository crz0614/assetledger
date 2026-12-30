package fonts

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unicode/utf16"
)

const (
	FormatTTF     = "ttf"
	FormatOTF     = "otf"
	FormatWOFF    = "woff"
	FormatWOFF2   = "woff2"
	FormatUnknown = "unknown"
)

// Embedding describes OS/2 fsType bits.
type Embedding struct {
	Raw          uint16 `json:"raw"`
	Restricted   bool   `json:"restricted"`
	PreviewPrint bool   `json:"preview_print"`
	Editable     bool   `json:"editable"`
	Installable  bool   `json:"installable"`
	NoSubsetting bool   `json:"no_subsetting"`
	BitmapOnly   bool   `json:"bitmap_only"`
	Label        string `json:"label"`
}

// Info is the parsed font metadata used by the auditor.
type Info struct {
	Format       string    `json:"format"`
	Flavor       string    `json:"flavor,omitempty"`
	Family       string    `json:"family,omitempty"`
	Subfamily    string    `json:"subfamily,omitempty"`
	FullName     string    `json:"full_name,omitempty"`
	PostScript   string    `json:"postscript,omitempty"`
	Copyright    string    `json:"copyright,omitempty"`
	Trademark    string    `json:"trademark,omitempty"`
	Manufacturer string    `json:"manufacturer,omitempty"`
	Designer     string    `json:"designer,omitempty"`
	Description  string    `json:"description,omitempty"`
	License      string    `json:"license,omitempty"`
	LicenseURL   string    `json:"license_url,omitempty"`
	VendorURL    string    `json:"vendor_url,omitempty"`
	Version      string    `json:"version,omitempty"`
	Embedding    Embedding `json:"embedding"`
	HasOS2       bool      `json:"has_os2"`
	HasName      bool      `json:"has_name"`
	Partial      bool      `json:"partial"`
	Notes        []string  `json:"notes,omitempty"`
}

// DetectFormat inspects magic bytes and optional filename.
func DetectFormat(data []byte, filename string) string {
	if len(data) >= 4 {
		sig := string(data[:4])
		switch sig {
		case "wOFF":
			return FormatWOFF
		case "wOF2":
			return FormatWOFF2
		case "OTTO":
			return FormatOTF
		case "true", "typ1":
			return FormatTTF
		}
		if binary.BigEndian.Uint32(data[:4]) == 0x00010000 {
			return FormatTTF
		}
	}
	lower := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(lower, ".woff2"):
		return FormatWOFF2
	case strings.HasSuffix(lower, ".woff"):
		return FormatWOFF
	case strings.HasSuffix(lower, ".otf"):
		return FormatOTF
	case strings.HasSuffix(lower, ".ttf"), strings.HasSuffix(lower, ".ttc"):
		return FormatTTF
	}
	return FormatUnknown
}

func IsFontFile(name string) bool {
	lower := strings.ToLower(name)
	for _, ext := range []string{".ttf", ".otf", ".woff", ".woff2", ".ttc", ".eot"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

// Parse extracts name and OS/2 metadata from TTF/OTF/WOFF/WOFF2 bytes.
func Parse(data []byte, filename string) (*Info, error) {
	format := DetectFormat(data, filename)
	switch format {
	case FormatWOFF:
		return parseWOFF(data)
	case FormatWOFF2:
		return parseWOFF2(data, filename)
	case FormatTTF, FormatOTF:
		info, err := parseSFNT(data)
		if info != nil {
			info.Format = format
		}
		return info, err
	default:
		if IsFontFile(filename) {
			return &Info{Format: format, Partial: true, Notes: []string{"unrecognized font container"}}, nil
		}
		return nil, fmt.Errorf("not a font")
	}
}

func parseSFNT(data []byte) (*Info, error) {
	if len(data) < 12 {
		return nil, fmt.Errorf("sfnt too short")
	}
	numTables := int(binary.BigEndian.Uint16(data[4:6]))
	if numTables <= 0 || 12+numTables*16 > len(data) {
		return nil, fmt.Errorf("invalid table directory")
	}
	tables := map[string][]byte{}
	for i := 0; i < numTables; i++ {
		off := 12 + i*16
		tag := string(data[off : off+4])
		toffset := int(binary.BigEndian.Uint32(data[off+8 : off+12]))
		tlen := int(binary.BigEndian.Uint32(data[off+12 : off+16]))
		if toffset < 0 || tlen < 0 || toffset+tlen > len(data) {
			continue
		}
		tables[tag] = data[toffset : toffset+tlen]
	}
	info := &Info{Flavor: string(data[:4])}
	if name, ok := tables["name"]; ok {
		parseNameTable(name, info)
		info.HasName = true
	}
	if os2, ok := tables["OS/2"]; ok {
		parseOS2(os2, info)
		info.HasOS2 = true
	}
	return info, nil
}

func parseNameTable(data []byte, info *Info) {
	if len(data) < 6 {
		return
	}
	count := int(binary.BigEndian.Uint16(data[2:4]))
	stringOffset := int(binary.BigEndian.Uint16(data[4:6]))
	if 6+count*12 > len(data) {
		return
	}
	type rec struct {
		platform, encoding, language, nameID uint16
		length, offset                       uint16
	}
	best := map[uint16]rec{}
	score := func(r rec) int {
		s := 0
		if r.platform == 3 && (r.encoding == 1 || r.encoding == 10) {
			s += 50
		} else if r.platform == 0 {
			s += 40
		} else if r.platform == 1 {
			s += 10
		}
		if r.language == 0x0409 || r.language == 0 {
			s += 5
		}
		if r.language == 0x0804 { // zh-CN
			s += 3
		}
		return s
	}
	for i := 0; i < count; i++ {
		off := 6 + i*12
		r := rec{
			platform: binary.BigEndian.Uint16(data[off : off+2]),
			encoding: binary.BigEndian.Uint16(data[off+2 : off+4]),
			language: binary.BigEndian.Uint16(data[off+4 : off+6]),
			nameID:   binary.BigEndian.Uint16(data[off+6 : off+8]),
			length:   binary.BigEndian.Uint16(data[off+8 : off+10]),
			offset:   binary.BigEndian.Uint16(data[off+10 : off+12]),
		}
		prev, ok := best[r.nameID]
		if !ok || score(r) > score(prev) {
			best[r.nameID] = r
		}
	}
	decode := func(r rec) string {
		start := stringOffset + int(r.offset)
		end := start + int(r.length)
		if start < 0 || end > len(data) || start > end {
			return ""
		}
		raw := data[start:end]
		if r.platform == 3 || r.platform == 0 {
			return decodeUTF16BE(raw)
		}
		return string(raw)
	}
	get := func(id uint16) string {
		if r, ok := best[id]; ok {
			return strings.TrimSpace(decode(r))
		}
		return ""
	}
	info.Copyright = get(0)
	info.Family = get(1)
	info.Subfamily = get(2)
	info.FullName = get(4)
	info.Version = get(5)
	info.PostScript = get(6)
	info.Trademark = get(7)
	info.Manufacturer = get(8)
	info.Designer = get(9)
	info.Description = get(10)
	info.VendorURL = get(11)
	info.License = get(13)
	info.LicenseURL = get(14)
}

func decodeUTF16BE(b []byte) string {
	if len(b)%2 == 1 {
		b = b[:len(b)-1]
	}
	u := make([]uint16, len(b)/2)
	for i := 0; i < len(u); i++ {
		u[i] = binary.BigEndian.Uint16(b[i*2 : i*2+2])
	}
	return string(utf16.Decode(u))
}

func parseOS2(data []byte, info *Info) {
	if len(data) < 10 {
		return
	}
	fsType := binary.BigEndian.Uint16(data[8:10])
	info.Embedding = DecodeFSType(fsType)
}

// DecodeFSType interprets OpenType OS/2 fsType embedding bits.
func DecodeFSType(fsType uint16) Embedding {
	e := Embedding{Raw: fsType}
	e.Restricted = fsType&0x0002 != 0
	e.PreviewPrint = fsType&0x0004 != 0
	e.Editable = fsType&0x0008 != 0
	e.NoSubsetting = fsType&0x0100 != 0
	e.BitmapOnly = fsType&0x0200 != 0
	e.Installable = !e.Restricted && !e.PreviewPrint && !e.Editable
	switch {
	case e.Restricted:
		e.Label = "restricted_license"
	case e.PreviewPrint:
		e.Label = "preview_print"
	case e.Editable:
		e.Label = "editable"
	default:
		e.Label = "installable"
	}
	return e
}
