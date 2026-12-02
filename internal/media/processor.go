package media

import (
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

type Info struct {
	Width  int
	Height int
}

const (
	maxImageDimension = 16384
	maxImagePixels    = 50_000_000
)

func ProcessImage(srcPath string) (*Info, string, error) {
	f, err := os.Open(srcPath)
	if err != nil {
		return nil, "", fmt.Errorf("opening image: %w", err)
	}
	defer f.Close()

	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, "", fmt.Errorf("decoding image config: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxImageDimension || cfg.Height > maxImageDimension || int64(cfg.Width)*int64(cfg.Height) > maxImagePixels {
		return nil, "", fmt.Errorf("image dimensions %dx%d exceed allowed limits", cfg.Width, cfg.Height)
	}
	if _, err := f.Seek(0, 0); err != nil {
		return nil, "", fmt.Errorf("rewinding image: %w", err)
	}

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, "", fmt.Errorf("decoding image: %w", err)
	}

	bounds := img.Bounds()
	info := &Info{
		Width:  bounds.Dx(),
		Height: bounds.Dy(),
	}

	thumbPath := thumbnailPath(srcPath)
	if err := generateThumbnail(img, thumbPath); err != nil {
		return info, "", fmt.Errorf("generating thumbnail: %w", err)
	}

	return info, thumbPath, nil
}

func generateThumbnail(img image.Image, dstPath string) error {
	const maxWidth = 300

	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	if w <= maxWidth {
		return copyAsJPEG(img, dstPath)
	}

	ratio := float64(maxWidth) / float64(w)
	newH := int(float64(h) * ratio)

	thumb := image.NewRGBA(image.Rect(0, 0, maxWidth, newH))
	draw.BiLinear.Scale(thumb, thumb.Bounds(), img, img.Bounds(), draw.Over, nil)

	return encodeJPEG(thumb, dstPath)
}

func copyAsJPEG(img image.Image, dstPath string) error {
	return encodeJPEG(img, dstPath)
}

func encodeJPEG(img image.Image, dstPath string) error {
	f, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("creating thumbnail file: %w", err)
	}
	defer f.Close()

	return jpeg.Encode(f, img, &jpeg.Options{Quality: 80})
}

func thumbnailPath(srcPath string) string {
	dir := filepath.Dir(srcPath)
	base := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	return filepath.Join(dir, base+"_thumb.jpg")
}

func IsImage(mime string) bool {
	switch mime {
	case "image/jpeg", "image/png", "image/gif", "image/webp":
		return true
	}
	return false
}
