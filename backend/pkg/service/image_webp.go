package service

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"

	"github.com/HugoSmits86/nativewebp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	maxImageDimension       = 6000
	maxImagePixels    int64 = 25_000_000
	maxRawImageBytes  int64 = 5 * 1024 * 1024
)

type EncodedImage struct {
	Data        []byte
	ContentType string
	Width       int
	Height      int
	SizeBytes   int
}

func EncodeWebP(src io.Reader, maxWidth int) (*EncodedImage, error) {
	raw, err := io.ReadAll(io.LimitReader(src, maxRawImageBytes+1))
	if err != nil {
		return nil, fmt.Errorf("gagal membaca gambar: %w", err)
	}
	if int64(len(raw)) > maxRawImageBytes {
		return nil, fmt.Errorf("ukuran file gambar terlalu besar")
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("format gambar tidak didukung (gunakan JPG, PNG, atau WebP): %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > maxImageDimension || cfg.Height > maxImageDimension ||
		int64(cfg.Width)*int64(cfg.Height) > maxImagePixels {
		return nil, fmt.Errorf("dimensi gambar terlalu besar (maks %dx%d px)", maxImageDimension, maxImageDimension)
	}

	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("format gambar tidak didukung (gunakan JPG, PNG, atau WebP): %w", err)
	}

	resized := resizeProportionally(img, maxWidth)
	bounds := resized.Bounds()

	var buf bytes.Buffer
	if err := nativewebp.Encode(&buf, resized, nil); err != nil {
		return nil, fmt.Errorf("encode webp: %w", err)
	}

	data := buf.Bytes()
	return &EncodedImage{
		Data:        data,
		ContentType: "image/webp",
		Width:       bounds.Dx(),
		Height:      bounds.Dy(),
		SizeBytes:   len(data),
	}, nil
}

func resizeProportionally(src image.Image, maxWidth int) image.Image {
	bounds := src.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	if maxWidth <= 0 || w <= maxWidth {
		return src
	}

	newW := maxWidth
	newH := max(1, (h*maxWidth)/w)
	dst := image.NewNRGBA(image.Rect(0, 0, newW, newH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	return dst
}
