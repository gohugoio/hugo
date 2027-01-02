package images

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

func TestDecodeConfigMismatchedPngExtension(t *testing.T) {
	codec := &Codec{}

	// Encode a 40x30 JPEG
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var jpgBuf bytes.Buffer
	if err := jpeg.Encode(&jpgBuf, img, nil); err != nil {
		t.Fatal(err)
	}

	// Decode a JPEG whose extension says PNG
	cfg, _, name, err := codec.decodeConfig(PNG, bytes.NewReader(jpgBuf.Bytes()), true)
	if err != nil {
		t.Fatalf("unexpected error decoding JPEG with PNG hint: %v", err)
	}
	if cfg.Width != 40 || cfg.Height != 30 {
		t.Fatalf("JPEG with PNG hint: got %dx%d, want 40x30", cfg.Width, cfg.Height)
	}
	if name != "jpeg" {
		t.Fatalf("JPEG with PNG hint: got format %q, want %q", name, "jpeg")
	}

	// A plain text file named .png must return an error, not 0x0
	if _, _, _, err := codec.decodeConfig(PNG, strings.NewReader("not an image at all"), true); err == nil {
		t.Fatalf("expected error for text payload with PNG hint, got nil")
	}

	// A real PNG still decodes properly with withFrameCount=true
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	cfg, fc, _, err := codec.decodeConfig(PNG, bytes.NewReader(pngBuf.Bytes()), true)
	if err != nil {
		t.Fatalf("unexpected error decoding real PNG: %v", err)
	}
	if cfg.Width != 40 || cfg.Height != 30 || fc < 1 {
		t.Fatalf("real PNG: got %dx%d frames=%d, want 40x30 frames>=1", cfg.Width, cfg.Height, fc)
	}
}
