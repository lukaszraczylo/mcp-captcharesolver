package imageutil

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"image"
	"runtime"
	"testing"
)

// Conformance tests for lean4/CaptchaSolver/{Image,Annotate}.lean.

// headerBombPNG returns a PNG of a few hundred bytes whose header declares w x h RGBA
// pixels. Its IDAT holds a valid zlib stream that is far too short, so a decoder that
// allocates from the header allocates the full canvas and then fails.
func headerBombPNG(t *testing.T, w, h uint32) []byte {
	t.Helper()
	var out bytes.Buffer
	out.WriteString("\x89PNG\r\n\x1a\n")
	chunk := func(typ string, data []byte) {
		var n [4]byte
		binary.BigEndian.PutUint32(n[:], uint32(len(data))) //nolint:gosec // test chunks are under 1 KiB
		out.Write(n[:])
		body := append([]byte(typ), data...)
		out.Write(body)
		binary.BigEndian.PutUint32(n[:], crc32.ChecksumIEEE(body))
		out.Write(n[:])
	}
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], w)
	binary.BigEndian.PutUint32(ihdr[4:], h)
	ihdr[8], ihdr[9] = 8, 6 // 8-bit RGBA
	chunk("IHDR", ihdr)
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	if _, err := zw.Write(make([]byte, 64)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	chunk("IDAT", z.Bytes())
	chunk("IEND", nil)
	return out.Bytes()
}

func TestMaxPixelsPinned(t *testing.T) {
	if maxPixels != 67108864 { // lean4/CaptchaSolver/Image.lean maxPixels
		t.Fatalf("maxPixels = %d, Lean model says 67108864", maxPixels)
	}
}

func TestCheckPixels(t *testing.T) {
	tests := []struct {
		name   string
		w, h   int
		factor int
		ok     bool
	}{
		{"good: typical grid upscaled", 400, 400, 6, true},
		{"edge: exactly at budget", 8192, 8192, 1, true},
		{"edge: one column over budget", 8193, 8192, 1, false},
		{"edge: at budget after 2x", 4096, 4096, 2, true},
		{"edge: over budget after 2x", 4097, 4096, 2, false},
		{"bad: product form wraps int64", 2147437481, 238614424, 6, false},
		{"bad: zero width", 0, 10, 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkPixels(image.Config{Width: tt.w, Height: tt.h}, tt.factor)
			if (err == nil) != tt.ok {
				t.Fatalf("checkPixels(%d,%d,%d) err = %v, want ok=%v", tt.w, tt.h, tt.factor, err, tt.ok)
			}
		})
	}
}

func TestDecodeBombRejectedWithoutAllocation(t *testing.T) {
	bomb := headerBombPNG(t, 20000, 20000) // 1.6 GB as RGBA
	const allocBudget = 16 << 20
	tests := []struct {
		name string
		run  func() error
	}{
		{"upscale", func() error { _, _, err := Upscale(bomb, 2); return err }},
		{"annotate", func() error { _, err := AnnotateGrid(bomb, 3, 3); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			err := tt.run()
			runtime.ReadMemStats(&after)
			if err == nil {
				t.Fatal("want error for 20000x20000 header")
			}
			if d := after.TotalAlloc - before.TotalAlloc; d > allocBudget {
				t.Fatalf("allocated %d bytes before rejecting, budget %d", d, allocBudget)
			}
		})
	}
}

func TestAnnotateGridHorizontalLineLeftEdge(t *testing.T) {
	const size = 40
	out, err := AnnotateGrid(makePNG(t, size, size), 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	img, _, err := image.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	y := size / 2
	line := img.At(size/2, y) // inside the first line row, away from labels
	if line == img.At(size/2, 1) {
		t.Fatal("reference pixel is not a line pixel")
	}
	for _, x := range []int{0, size / 2, size - 1} {
		for _, row := range []int{y, y + 1} {
			if got := img.At(x, row); got != line {
				t.Fatalf("pixel (%d,%d) = %v, want line colour %v", x, row, got, line)
			}
		}
	}
}
