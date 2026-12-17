package scanFT_test

import (
	"image"
	"image/color"
	"image/draw"
	"strconv"
	"testing"

	"github.com/srwiley/rasterx"
	"github.com/srwiley/scanFT"
)

// Compare premultiplied Src and Over output on a subimage with the standard library.
func TestColorFuncComposition(t *testing.T) {
	for _, op := range []draw.Op{draw.Src, draw.Over} {
		for _, coverage := range []uint8{0, 128, 255} {
			t.Run(map[draw.Op]string{draw.Src: "Src", draw.Over: "Over"}[op]+"/"+strconv.Itoa(int(coverage)), func(t *testing.T) {
				bounds := image.Rect(4, 7, 8, 10)
				got := image.NewRGBA(image.Rect(0, 0, 12, 14)).SubImage(bounds).(*image.RGBA)
				want := image.NewRGBA(bounds)
				background := image.NewUniform(color.NRGBA{R: 190, G: 60, B: 30, A: 160})
				draw.Draw(got, bounds, background, image.Point{}, draw.Src)
				draw.Draw(want, bounds, background, image.Point{}, draw.Src)
				paint := rasterx.ColorFunc(func(x, y int) color.Color {
					return color.NRGBA{R: uint8(20 + x), G: uint8(140 + y), B: 50, A: 192}
				})
				p := scanFT.NewRGBAPainter(got)
				p.Op = op
				s := scanFT.NewScannerFT(bounds.Dx(), bounds.Dy(), p)
				s.SetColor(paint)
				for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
					s.Pntr.Paint([]scanFT.Span{{Y: y, X0: bounds.Min.X, X1: bounds.Max.X, Alpha: uint32(coverage) * 0x101}}, false, image.Rectangle{})
					for x := bounds.Min.X; x < bounds.Max.X; x++ {
						r := image.Rect(x, y, x+1, y+1)
						draw.DrawMask(want, r, image.NewUniform(paint(x, y)), image.Point{}, image.NewUniform(color.Alpha{A: coverage}), image.Point{}, op)
						if actual, expected := got.RGBAAt(x, y), want.RGBAAt(x, y); actual != expected {
							t.Fatalf("pixel (%d,%d) = %v, want %v", x, y, actual, expected)
						}
					}
				}
			})
		}
	}
}
