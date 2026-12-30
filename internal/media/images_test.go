package media

import (
	"encoding/binary"
	"hash/crc32"
	"testing"
)

func TestParsePNGTextChunks(t *testing.T) {
	png := synthPNG(map[string]string{
		"Copyright": "CC-BY-4.0 Creative Commons Attribution",
		"Author":    "Ada Lovelace",
		"License":   "https://creativecommons.org/licenses/by/4.0/",
	})
	info := Parse(png, "hero.png")
	if info.Format != "png" {
		t.Fatalf("format=%s", info.Format)
	}
	if info.Creator != "Ada Lovelace" {
		t.Fatalf("creator=%q fields=%v", info.Creator, info.Fields)
	}
	if info.License == "" && info.Copyright == "" {
		t.Fatalf("missing rights metadata: %+v", info)
	}
}

func TestParseSVGMetadata(t *testing.T) {
	svg := []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"><metadata><rdf:RDF><dc:rights>Copyright Example Studio. All rights reserved.</dc:rights><dc:creator>Example Studio</dc:creator></rdf:RDF></metadata></svg>`)
	info := Parse(svg, "logo.svg")
	if info.Format != "svg" {
		t.Fatalf("format=%s", info.Format)
	}
	if info.Copyright == "" && info.Fields["Copyright"] == "" {
		t.Fatalf("expected copyright, got %+v", info)
	}
}

func TestJPEGComment(t *testing.T) {
	// Minimal JPEG: SOI, COM, SOS, EOI
	comment := []byte("Copyright 2024 Stock House. All rights reserved.")
	var b []byte
	b = append(b, 0xff, 0xd8)
	b = append(b, 0xff, 0xfe)
	n := len(comment) + 2
	b = append(b, byte(n>>8), byte(n))
	b = append(b, comment...)
	b = append(b, 0xff, 0xda, 0x00, 0x02)
	b = append(b, 0xff, 0xd9)
	info := Parse(b, "photo.jpg")
	if info.Format != "jpeg" {
		t.Fatalf("format=%s", info.Format)
	}
	if info.Fields["Comment"] == "" {
		t.Fatalf("missing comment: %+v", info)
	}
}

func synthPNG(texts map[string]string) []byte {
	var out []byte
	out = append(out, 0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a)
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], 1)
	binary.BigEndian.PutUint32(ihdr[4:8], 1)
	ihdr[8] = 8
	ihdr[9] = 2
	out = appendChunk(out, "IHDR", ihdr)
	for k, v := range texts {
		payload := append([]byte(k), 0)
		payload = append(payload, []byte(v)...)
		out = appendChunk(out, "tEXt", payload)
	}
	// empty IDAT is enough for metadata parsing
	out = appendChunk(out, "IDAT", []byte{0x78, 0x9c, 0x63, 0x00, 0x00, 0x00, 0x02, 0x00, 0x01})
	out = appendChunk(out, "IEND", nil)
	return out
}

func appendChunk(dst []byte, typ string, data []byte) []byte {
	var hdr [8]byte
	binary.BigEndian.PutUint32(hdr[0:4], uint32(len(data)))
	copy(hdr[4:], typ)
	dst = append(dst, hdr[:]...)
	dst = append(dst, data...)
	crc := crc32.NewIEEE()
	_, _ = crc.Write([]byte(typ))
	_, _ = crc.Write(data)
	var c [4]byte
	binary.BigEndian.PutUint32(c[:], crc.Sum32())
	return append(dst, c[:]...)
}
