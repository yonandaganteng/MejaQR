package service

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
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
