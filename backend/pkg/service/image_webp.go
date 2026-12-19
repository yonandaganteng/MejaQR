package service

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/HugoSmits86/nativewebp"
	"github.com/google/uuid"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

type ProcessedImage struct {
	RelativeURL string `json:"image_url"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	SizeBytes   int64  `json:"size_bytes"`
}

func ProcessAndSaveWebP(src io.Reader, uploadRoot, subDir string, maxWidth int) (*ProcessedImage, error) {
	img, _, err := image.Decode(src)
	if err != nil {
		return nil, fmt.Errorf("format gambar tidak didukung (gunakan JPG, PNG, atau WebP): %w", err)
	}

	resized := resizeProportionally(img, maxWidth)
	bounds := resized.Bounds()

	targetDir := filepath.Join(uploadRoot, subDir)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, fmt.Errorf("buat direktori upload: %w", err)
	}

	filename := fmt.Sprintf("%d-%s.webp", time.Now().Unix(), uuid.NewString()[:8])
	fullPath := filepath.Join(targetDir, filename)

	outFile, err := os.Create(fullPath)
	if err != nil {
		return nil, fmt.Errorf("simpan file webp: %w", err)
	}

	encodeErr := nativewebp.Encode(outFile, resized, nil)
	closeErr := outFile.Close()
	if encodeErr != nil {
		_ = os.Remove(fullPath)
		return nil, fmt.Errorf("encode webp: %w", encodeErr)
	}
	if closeErr != nil {
		_ = os.Remove(fullPath)
		return nil, fmt.Errorf("tutup file webp: %w", closeErr)
	}

	stat, err := os.Stat(fullPath)
	if err != nil {
		return nil, fmt.Errorf("cek ukuran webp: %w", err)
	}

	return &ProcessedImage{
		RelativeURL: fmt.Sprintf("/uploads/%s/%s", subDir, filename),
		Width:       bounds.Dx(),
		Height:      bounds.Dy(),
		SizeBytes:   stat.Size(),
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
