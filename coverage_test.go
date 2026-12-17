package scanFT_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/srwiley/scanFT"
	"golang.org/x/image/math/fixed"
)

// Compare pixel intersection areas, allowing one unit for 12-bit coverage to 8-bit alpha quantization.
func TestSubpixelCoverageAtBounds(t *testing.T) {
	for _, rect := range []struct {
		name           string
		x0, y0, x1, y1 float64
	}{
		{"negative x", -.25, 1, .25, 2},
		{"negative y", 1, -.25, 2, .25},
		{"negative xy", -.25, -.25, .25, .25},
		{"positive xy", .25, .25, 2.75, 2.75},
		{"outside", -1.75, -1.75, -.25, -.25},
		{"enclosing", -.25, -.25, 4.25, 4.25},
	} {
		for _, reverse := range []bool{false, true} {
			t.Run(rect.name+map[bool]string{false: "/clockwise", true: "/reverse"}[reverse], func(t *testing.T) {
				img := image.NewRGBA(image.Rect(0, 0, 4, 4))
				s := scanFT.NewScannerFT(4, 4, scanFT.NewRGBAPainter(img))
				s.SetColor(color.RGBA{A: 255})
				points := [][2]float64{{rect.x0, rect.y0}, {rect.x1, rect.y0}, {rect.x1, rect.y1}, {rect.x0, rect.y1}}
				if reverse {
					points[1], points[3] = points[3], points[1]
				}
				point := func(p [2]float64) fixed.Point26_6 {
					return fixed.Point26_6{X: fixed.Int26_6(p[0] * 64), Y: fixed.Int26_6(p[1] * 64)}
				}
				s.Start(point(points[0]))
				for _, p := range points[1:] {
					s.Line(point(p))
				}
				s.Line(point(points[0]))
				s.Draw()
				for y := 0; y < 4; y++ {
					for x := 0; x < 4; x++ {
						w := math.Max(0, math.Min(float64(x+1), rect.x1)-math.Max(float64(x), rect.x0))
						h := math.Max(0, math.Min(float64(y+1), rect.y1)-math.Max(float64(y), rect.y0))
						want := int(math.Round(255 * w * h))
						got := int(img.RGBAAt(x, y).A)
						if math.Abs(float64(got-want)) > 1 {
							t.Fatalf("(%d,%d) alpha=%d, intersection %.4f, want %d ± 1", x, y, got, w*h, want)
						}
					}
				}
			})
		}
	}
}
