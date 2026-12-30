package fonts

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"unicode/utf16"
)

// SynthOptions describes a synthetic SFNT used by tests and fixtures.
type SynthOptions struct {
	Family       string
	Subfamily    string
	FullName     string
	PostScript   string
	Copyright    string
	Trademark    string
	Manufacturer string
	License      string
	LicenseURL   string
	FSType       uint16
	CFF          bool
}

// BuildTTF writes a minimal but parseable TrueType/OpenType font.
func BuildTTF(opt SynthOptions) []byte {
	if opt.Subfamily == "" {
		opt.Subfamily = "Regular"
	}
	if opt.FullName == "" {
		opt.FullName = opt.Family + " " + opt.Subfamily
	}
	if opt.PostScript == "" {
		opt.PostScript = opt.Family + "-" + opt.Subfamily
	}
	name := buildNameTable(opt)
	os2 := buildOS2(opt.FSType)

	type table struct {
		tag  string
		data []byte
	}
	tables := []table{
		{"OS/2", os2},
		{"name", name},
	}

	flavor := uint32(0x00010000)
	if opt.CFF {
		flavor = 0x4F54544F // OTTO
	}

	numTables := len(tables)
	headerSize := 12 + numTables*16
	offset := headerSize
	// Align tables to 4 bytes.
	offsets := make([]int, numTables)
	padded := make([][]byte, numTables)
	for i, t := range tables {
		offsets[i] = offset
		p := pad4(t.data)
		padded[i] = p
		offset += len(p)
	}

	buf := make([]byte, offset)
	binary.BigEndian.PutUint32(buf[0:4], flavor)
	binary.BigEndian.PutUint16(buf[4:6], uint16(numTables))
	binary.BigEndian.PutUint16(buf[6:8], 32)
	binary.BigEndian.PutUint16(buf[8:10], 1)
	binary.BigEndian.PutUint16(buf[10:12], uint16(numTables*16-32))
	for i, t := range tables {
		rec := 12 + i*16
		copy(buf[rec:rec+4], t.tag)
		binary.BigEndian.PutUint32(buf[rec+8:rec+12], uint32(offsets[i]))
		binary.BigEndian.PutUint32(buf[rec+12:rec+16], uint32(len(t.data)))
		copy(buf[offsets[i]:], padded[i])
	}
	return buf
}

// BuildWOFF wraps a synthetic SFNT as a zlib-compressed WOFF.
func BuildWOFF(opt SynthOptions) []byte {
	sfnt := BuildTTF(opt)
	infoTables := extractRawTables(sfnt)
	type packed struct {
		tag        string
		orig       []byte
		comp       []byte
		compressed bool
	}
	var tables []packed
	for _, tag := range []string{"OS/2", "name"} {
		orig := infoTables[tag]
		var buf bytes.Buffer
		zw := zlib.NewWriter(&buf)
		_, _ = zw.Write(orig)
		_ = zw.Close()
		comp := buf.Bytes()
		p := packed{tag: tag, orig: orig, compressed: len(comp) < len(orig)}
		if p.compressed {
			p.comp = comp
		} else {
			p.comp = orig
		}
		tables = append(tables, p)
	}

	numTables := len(tables)
	headerSize := 44 + numTables*20
	offset := headerSize
	offsets := make([]int, numTables)
	padded := make([][]byte, numTables)
	totalSfnt := 12 + numTables*16
	for i, t := range tables {
		offsets[i] = offset
		p := pad4(t.comp)
		padded[i] = p
		offset += len(p)
		totalSfnt += len(pad4(t.orig))
	}

	out := make([]byte, offset)
	copy(out[0:4], "wOFF")
	flavor := uint32(0x00010000)
	if opt.CFF {
		flavor = 0x4F54544F
	}
	binary.BigEndian.PutUint32(out[4:8], flavor)
	binary.BigEndian.PutUint32(out[8:12], uint32(len(out)))
	binary.BigEndian.PutUint16(out[12:14], uint16(numTables))
	binary.BigEndian.PutUint32(out[16:20], uint32(totalSfnt))
	for i, t := range tables {
		rec := 44 + i*20
		copy(out[rec:rec+4], t.tag)
		binary.BigEndian.PutUint32(out[rec+4:rec+8], uint32(offsets[i]))
		binary.BigEndian.PutUint32(out[rec+8:rec+12], uint32(len(t.comp)))
		binary.BigEndian.PutUint32(out[rec+12:rec+16], uint32(len(t.orig)))
		copy(out[offsets[i]:], padded[i])
	}
	return out
}

// BuildWOFF2Header writes a recognizable WOFF2 header without a real Brotli payload.
func BuildWOFF2Header() []byte {
	out := make([]byte, 48)
	copy(out[0:4], "wOF2")
	binary.BigEndian.PutUint32(out[4:8], 0x00010000)
	binary.BigEndian.PutUint32(out[8:12], 48)
	binary.BigEndian.PutUint16(out[12:14], 2)
	binary.BigEndian.PutUint32(out[16:20], 64)
	binary.BigEndian.PutUint32(out[20:24], 8)
	return out
}

func extractRawTables(sfnt []byte) map[string][]byte {
	numTables := int(binary.BigEndian.Uint16(sfnt[4:6]))
	tables := map[string][]byte{}
	for i := 0; i < numTables; i++ {
		off := 12 + i*16
		tag := string(sfnt[off : off+4])
		toffset := int(binary.BigEndian.Uint32(sfnt[off+8 : off+12]))
		tlen := int(binary.BigEndian.Uint32(sfnt[off+12 : off+16]))
		tables[tag] = append([]byte(nil), sfnt[toffset:toffset+tlen]...)
	}
	return tables
}

func buildNameTable(opt SynthOptions) []byte {
	type item struct {
		id  uint16
		val string
	}
	items := []item{
		{0, opt.Copyright},
		{1, opt.Family},
		{2, opt.Subfamily},
		{4, opt.FullName},
		{6, opt.PostScript},
		{7, opt.Trademark},
		{8, opt.Manufacturer},
		{13, opt.License},
		{14, opt.LicenseURL},
	}
	var filtered []item
	for _, it := range items {
		if it.val != "" {
			filtered = append(filtered, it)
		}
	}
	count := len(filtered)
	header := 6 + count*12
	var strings []byte
	records := make([]byte, count*12)
	for i, it := range filtered {
		encoded := encodeUTF16BE(it.val)
		off := i * 12
		binary.BigEndian.PutUint16(records[off:off+2], 3)        // Windows
		binary.BigEndian.PutUint16(records[off+2:off+4], 1)      // Unicode BMP
		binary.BigEndian.PutUint16(records[off+4:off+6], 0x0409) // en-US
		binary.BigEndian.PutUint16(records[off+6:off+8], it.id)
		binary.BigEndian.PutUint16(records[off+8:off+10], uint16(len(encoded)))
		binary.BigEndian.PutUint16(records[off+10:off+12], uint16(len(strings)))
		strings = append(strings, encoded...)
	}
	out := make([]byte, header+len(strings))
	binary.BigEndian.PutUint16(out[0:2], 0)
	binary.BigEndian.PutUint16(out[2:4], uint16(count))
	binary.BigEndian.PutUint16(out[4:6], uint16(header))
	copy(out[6:], records)
	copy(out[header:], strings)
	return out
}

func buildOS2(fsType uint16) []byte {
	// OS/2 version 0 is 78 bytes; fsType sits at offset 8.
	out := make([]byte, 78)
	binary.BigEndian.PutUint16(out[0:2], 0)
	binary.BigEndian.PutUint16(out[8:10], fsType)
	return out
}

func encodeUTF16BE(s string) []byte {
	u := utf16.Encode([]rune(s))
	out := make([]byte, len(u)*2)
	for i, v := range u {
		binary.BigEndian.PutUint16(out[i*2:i*2+2], v)
	}
	return out
}

func pad4(b []byte) []byte {
	if len(b)%4 == 0 {
		return b
	}
	out := make([]byte, len(b)+(4-len(b)%4))
	copy(out, b)
	return out
}
