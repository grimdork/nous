package media

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createTestPNG(t *testing.T, path string, w, h int) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestIsImage(t *testing.T) {
	tests := []struct {
		mime string
		want bool
	}{
		{"image/jpeg", true},
		{"image/png", true},
		{"image/gif", true},
		{"image/webp", true},
		{"text/plain", false},
		{"application/pdf", false},
		{"", false},
	}
	for _, tc := range tests {
		got := IsImage(tc.mime)
		if got != tc.want {
			t.Fatalf("IsImage(%q) = %v, want %v", tc.mime, got, tc.want)
		}
	}
}

func TestThumbnailPath(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"/tmp/photo.jpg", "/tmp/photo_thumb.jpg"},
		{"/tmp/photo.png", "/tmp/photo_thumb.jpg"},
		{"/tmp/photo", "/tmp/photo_thumb.jpg"},
		{"relative/image.jpeg", "relative/image_thumb.jpg"},
	}
	for _, tc := range tests {
		got := thumbnailPath(tc.src)
		if got != tc.want {
			t.Fatalf("thumbnailPath(%q) = %q, want %q", tc.src, got, tc.want)
		}
	}
}

func TestProcessImage(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "test.png")
	createTestPNG(t, srcPath, 800, 600)

	info, thumbPath, err := ProcessImage(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != 800 {
		t.Fatalf("expected width 800, got %d", info.Width)
	}
	if info.Height != 600 {
		t.Fatalf("expected height 600, got %d", info.Height)
	}

	if !strings.HasSuffix(thumbPath, "_thumb.jpg") {
		t.Fatalf("expected _thumb.jpg suffix, got %s", thumbPath)
	}

	thumbInfo, err := os.Stat(thumbPath)
	if err != nil {
		t.Fatal(err)
	}
	if thumbInfo.Size() == 0 {
		t.Fatal("expected non-empty thumbnail")
	}

	os.Remove(thumbPath)
}

func TestProcessImageSmallImage(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "small.png")
	createTestPNG(t, srcPath, 100, 80)

	info, thumbPath, err := ProcessImage(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != 100 {
		t.Fatalf("expected width 100, got %d", info.Width)
	}
	if info.Height != 80 {
		t.Fatalf("expected height 80, got %d", info.Height)
	}

	thumbInfo, err := os.Stat(thumbPath)
	if err != nil {
		t.Fatal(err)
	}
	if thumbInfo.Size() == 0 {
		t.Fatal("expected non-empty thumbnail")
	}

	os.Remove(thumbPath)
}

func TestProcessImageSquare(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "square.png")
	createTestPNG(t, srcPath, 500, 500)

	info, _, err := ProcessImage(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != info.Height {
		t.Fatalf("expected square image, got %dx%d", info.Width, info.Height)
	}
}

func TestProcessImageNonexistent(t *testing.T) {
	_, _, err := ProcessImage("/nonexistent/path.jpg")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestProcessImageInvalidFile(t *testing.T) {
	dir := t.TempDir()
	badPath := filepath.Join(dir, "notanimage.txt")
	os.WriteFile(badPath, []byte("not an image"), 0644)

	_, _, err := ProcessImage(badPath)
	if err == nil {
		t.Fatal("expected error for invalid image file")
	}
}

func TestProcessImageNoExt(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "noext")
	createTestPNG(t, srcPath, 200, 200)

	info, thumbPath, err := ProcessImage(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != 200 {
		t.Fatalf("expected width 200, got %d", info.Width)
	}
	if !strings.HasSuffix(thumbPath, "_thumb.jpg") {
		t.Fatalf("expected _thumb.jpg suffix, got %s", thumbPath)
	}
}

func TestProcessImageVeryWide(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "wide.png")
	createTestPNG(t, srcPath, 2400, 600)

	info, thumbPath, err := ProcessImage(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != 2400 {
		t.Fatalf("expected width 2400, got %d", info.Width)
	}
	if info.Height != 600 {
		t.Fatalf("expected height 600, got %d", info.Height)
	}

	// Verify the thumbnail was actually scaled (re-read it)
	thumbF, err := os.Open(thumbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer thumbF.Close()
	thumbImg, _, err := image.Decode(thumbF)
	if err != nil {
		t.Fatal(err)
	}
	bounds := thumbImg.Bounds()
	if bounds.Dx() > 300 {
		t.Fatalf("expected thumbnail width <= 300, got %d", bounds.Dx())
	}
	expectedH := int(float64(600) * float64(300) / float64(2400))
	if bounds.Dy() != expectedH {
		t.Fatalf("expected thumbnail height %d, got %d", expectedH, bounds.Dy())
	}
}
