package scanFT_test

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/srwiley/scanFT"
)

func TestRGBAPainterSolidSpans(t *testing.T) {
	// Cover a single pixel, an odd length and a clipped long span on a subimage.
	// Compare every premultiplied byte, including pixels outside the clip.
	parent := image.Rect(-9, 2, 416, 9)
	bounds := image.Rect(-6, 3, 410, 8)
	clip := image.Rect(-3, 4, 380, 7)
	spans := []scanFT.Span{
		{Y: 3, X0: 0, X1: 8, Alpha: 0xffff},
		{Y: 4, X0: -20, X1: -2, Alpha: 0xffff},
		{Y: 4, X0: 1, X1: 18, Alpha: 0xffff},
		{Y: 5, X0: -20, X1: 450, Alpha: 0xffff},
		{Y: 6, X0: 1, X1: 12, Alpha: 0xfffe},
		{Y: 6, X0: 12, X1: 31, Alpha: 0x8000},
		{Y: 6, X0: 381, X1: 400, Alpha: 0xffff},
	}
	for _, op := range []draw.Op{draw.Over, draw.Src} {
		got, want := image.NewRGBA(parent), image.NewRGBA(parent)
		bg := image.NewUniform(color.RGBA{R: 11, G: 37, B: 53, A: 115})
		draw.Draw(got, parent, bg, image.Point{}, draw.Src)
		draw.Draw(want, parent, bg, image.Point{}, draw.Src)
		p := scanFT.NewRGBAPainter(got.SubImage(bounds).(*image.RGBA))
		p.Op = op
		for _, a := range []uint16{0xfffe, 0xffff, 0x9000, 0xffff} {
			src := color.RGBA64{R: 0x8000, G: 0x29a1, B: 0x7fa3, A: a}
			p.SetColor(src)
			p.Paint(spans, true, clip)
			for _, s := range spans {
				r := image.Rect(s.X0, s.Y, s.X1, s.Y+1).Intersect(clip)
				mask := image.NewUniform(color.Alpha16{A: uint16(s.Alpha)})
				draw.DrawMask(want, r, image.NewUniform(src), image.Point{}, mask, image.Point{}, op)
			}
			for i, v := range want.Pix {
				if got.Pix[i] != v {
					t.Fatalf("op=%v alpha=%#x byte %d: got %d, want %d", op, a, i, got.Pix[i], v)
				}
			}
		}
	}
}

func BenchmarkRGBAPainterSolidSpans(b *testing.B) {
	for _, tc := range []struct {
		name     string
		width    int
		alpha    uint8
		coverage uint32
	}{
		{"Opaque1", 1, 255, 0xffff},
		{"Opaque16", 16, 255, 0xffff},
		{"Opaque380", 380, 255, 0xffff},
		{"PartialCoverage", 380, 255, 0x8000},
		{"Translucent", 380, 128, 0xffff},
	} {
		b.Run(tc.name, func(b *testing.B) {
			p := scanFT.NewRGBAPainter(image.NewRGBA(image.Rect(0, 0, tc.width, 1)))
			p.SetColor(color.NRGBA{R: 226, G: 235, B: 240, A: tc.alpha})
			spans := []scanFT.Span{{X1: tc.width, Alpha: tc.coverage}}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				p.Paint(spans, true, image.Rectangle{})
			}
		})
	}
}
