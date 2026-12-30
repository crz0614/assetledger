package fonts

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"path"
	"strings"
)

func parseWOFF(data []byte) (*Info, error) {
	if len(data) < 44 {
		return nil, fmt.Errorf("woff too short")
	}
	if string(data[:4]) != "wOFF" {
		return nil, fmt.Errorf("not woff")
	}
	flavor := binary.BigEndian.Uint32(data[4:8])
	numTables := int(binary.BigEndian.Uint16(data[12:14]))
	if numTables <= 0 || 44+numTables*20 > len(data) {
		return nil, fmt.Errorf("invalid woff directory")
	}
	tables := map[string][]byte{}
	for i := 0; i < numTables; i++ {
		off := 44 + i*20
		tag := string(data[off : off+4])
		toffset := int(binary.BigEndian.Uint32(data[off+4 : off+8]))
		compLen := int(binary.BigEndian.Uint32(data[off+8 : off+12]))
		origLen := int(binary.BigEndian.Uint32(data[off+12 : off+16]))
		if toffset < 0 || compLen < 0 || toffset+compLen > len(data) {
			continue
		}
		raw := data[toffset : toffset+compLen]
		var table []byte
		if compLen < origLen {
			zr, err := zlib.NewReader(bytes.NewReader(raw))
			if err != nil {
				continue
			}
			decoded, err := io.ReadAll(io.LimitReader(zr, int64(origLen)+1))
			zr.Close()
			if err != nil {
				continue
			}
			table = decoded
		} else {
			table = raw
		}
		tables[tag] = table
	}
	info := &Info{Format: FormatWOFF, Flavor: flavorName(flavor)}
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

func parseWOFF2(data []byte, filename string) (*Info, error) {
	info := &Info{
		Format:  FormatWOFF2,
		Partial: true,
		Notes:   []string{"WOFF2 Brotli payload is recognized but not fully decompressed; classification uses header, filename, CSS, and ruleset"},
	}
	if len(data) >= 8 && string(data[:4]) == "wOF2" {
		info.Flavor = flavorName(binary.BigEndian.Uint32(data[4:8]))
		if len(data) >= 16 {
			n := binary.BigEndian.Uint16(data[12:14])
			info.Notes = append(info.Notes, fmt.Sprintf("woff2 tables=%d", n))
		}
	}
	base := path.Base(filename)
	base = strings.TrimSuffix(base, path.Ext(base))
	if base != "" && base != "." {
		info.Family = guessFamilyFromFilename(base)
	}
	return info, nil
}

func flavorName(flavor uint32) string {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, flavor)
	if flavor == 0x00010000 {
		return "ttf"
	}
	return string(b)
}

func guessFamilyFromFilename(base string) string {
	s := strings.ReplaceAll(base, "_", " ")
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.TrimSpace(s)
	return s
}
