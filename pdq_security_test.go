package pdq

import (
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// stubImage reports arbitrary bounds without allocating a backing buffer, so we
// can assert the size guard rejects oversized input *before* HashFromImage
// tries to allocate width*height float32 buffers (which would OOM).
type stubImage struct{ w, h int }

func (s stubImage) ColorModel() color.Model { return color.GrayModel }
func (s stubImage) Bounds() image.Rectangle { return image.Rect(0, 0, s.w, s.h) }
func (s stubImage) At(x, y int) color.Color { return color.Gray{Y: 0} }

func TestHashFromImage_RejectsOversized(t *testing.T) {
	// 100000x100000 = 1e10 px; with the default 100M limit this must be
	// rejected up front. If the guard regresses, this test OOMs instead of
	// failing cleanly -- that itself signals the regression.
	_, err := HashFromImage(stubImage{w: 100000, h: 100000})
	if !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("expected ErrImageTooLarge, got %v", err)
	}
}

func TestHashFromImage_RejectsNonPositiveDims(t *testing.T) {
	if _, err := HashFromImage(stubImage{w: 0, h: 10}); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("expected ErrImageTooLarge for zero width, got %v", err)
	}
}

func TestHashFromImage_AcceptsNormal(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 4), G: uint8(y * 4), B: uint8((x + y) * 2), A: 255})
		}
	}
	res, err := HashFromImage(img)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Hash) != 64 {
		t.Fatalf("expected 64-hex-char hash, got %q (len %d)", res.Hash, len(res.Hash))
	}
}

func TestMaxImagePixels_Disabled(t *testing.T) {
	old := MaxImagePixels
	MaxImagePixels = 0 // disable
	defer func() { MaxImagePixels = old }()
	// a modest image still hashes fine when the check is off
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	if _, err := HashFromImage(img); err != nil {
		t.Fatalf("unexpected error with check disabled: %v", err)
	}
}

func TestHashFromFile_RejectsOversizedViaHeader(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "small.png")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()

	old := MaxImagePixels
	MaxImagePixels = 100 // 16*16=256 > 100 -> reject at the header-check stage
	defer func() { MaxImagePixels = old }()

	if _, err := HashFromFile(p); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("expected ErrImageTooLarge from header check, got %v", err)
	}
}

func TestHashFromFile_AcceptsWithinLimit(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "ok.png")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 16), G: uint8(y * 16), B: 128, A: 255})
		}
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()

	res, err := HashFromFile(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Hash) != 64 {
		t.Fatalf("expected 64-hex-char hash, got len %d", len(res.Hash))
	}
}
