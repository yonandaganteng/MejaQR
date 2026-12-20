package service

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func makeTestPNG(t *testing.T, w, h int) *bytes.Buffer {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 124, G: 77, B: 43, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return &buf
}

func TestEncodeWebPResizesMenuAndLogo(t *testing.T) {
	menuBuf := makeTestPNG(t, 1600, 1000)
	menuOut, err := EncodeWebP(menuBuf, 1000)
	if err != nil {
		t.Fatalf("EncodeWebP menu error: %v", err)
	}
	if menuOut.ContentType != "image/webp" {
		t.Fatalf("expected image/webp, got %s", menuOut.ContentType)
	}
	if menuOut.Width != 1000 || menuOut.Height != 625 {
		t.Fatalf("expected 1000x625, got %dx%d", menuOut.Width, menuOut.Height)
	}
	if menuOut.SizeBytes == 0 || len(menuOut.Data) != menuOut.SizeBytes {
		t.Fatalf("unexpected size_bytes=%d len=%d", menuOut.SizeBytes, len(menuOut.Data))
	}

	logoBuf := makeTestPNG(t, 900, 900)
	logoOut, err := EncodeWebP(logoBuf, 512)
	if err != nil {
		t.Fatalf("EncodeWebP logo error: %v", err)
	}
	if logoOut.Width != 512 || logoOut.Height != 512 {
		t.Fatalf("expected 512x512, got %dx%d", logoOut.Width, logoOut.Height)
	}
}

func makePNGHeaderOnly(w, h uint32) []byte {
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	var lenBytes [4]byte
	binary.BigEndian.PutUint32(lenBytes[:], 13)
	buf.Write(lenBytes[:])
	ihdr := make([]byte, 17)
	copy(ihdr[0:4], "IHDR")
	binary.BigEndian.PutUint32(ihdr[4:8], w)
	binary.BigEndian.PutUint32(ihdr[8:12], h)
	ihdr[12] = 8 // bit depth
	ihdr[13] = 2 // color type RGB
	buf.Write(ihdr)
	var crcBytes [4]byte
	binary.BigEndian.PutUint32(crcBytes[:], crc32.ChecksumIEEE(ihdr))
	buf.Write(crcBytes[:])
	return buf.Bytes()
}

func TestEncodeWebPRejectsOversizedDimensions(t *testing.T) {
	bomb := bytes.NewReader(makePNGHeaderOnly(7000, 7000))
	_, err := EncodeWebP(bomb, 1000)
	if err == nil {
		t.Fatal("expected oversized dimensions error")
	}
	if !strings.Contains(err.Error(), "dimensi gambar terlalu besar") {
		t.Fatalf("unexpected error: %v", err)
	}
}
