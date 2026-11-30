package blob

import (
	"image"
	"math"
)

// Color is straight (non-premultiplied) RGBA in the 0..1 range.
type Color struct{ R, G, B, A float64 }

// RGB builds an opaque color from 0xRRGGBB.
func RGB(hex uint32) Color {
	return Color{
		R: float64((hex>>16)&0xff) / 255,
		G: float64((hex>>8)&0xff) / 255,
		B: float64(hex&0xff) / 255,
		A: 1,
	}
}

// WithA returns the same color with a different alpha.
func (c Color) WithA(a float64) Color {
	c.A = a
	return c
}

// Mix blends two colors; t=0 gives a, t=1 gives b.
func Mix(a, b Color, t float64) Color {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return Color{
		R: a.R + (b.R-a.R)*t,
		G: a.G + (b.G-a.G)*t,
		B: a.B + (b.B-a.B)*t,
		A: a.A + (b.A-a.A)*t,
	}
}

// Canvas is a tiny software rasterizer. Shapes are drawn in logical
// coordinates (0..W, 0..H) and anti-aliased by supersampling: the buffer is
// SS times wider and taller, then box-filtered down by Downsample.
type Canvas struct {
	W, H int
	SS   int
	buf  []float64 // straight RGBA at SS resolution
}

// NewCanvas makes an empty (fully transparent) canvas.
func NewCanvas(w, h, ss int) *Canvas {
	if ss < 1 {
		ss = 1
	}
	return &Canvas{W: w, H: h, SS: ss, buf: make([]float64, w*h*ss*ss*4)}
}

func (c *Canvas) Clear() {
	for i := range c.buf {
		c.buf[i] = 0
	}
}

// blendAt composites a straight-alpha color over one supersampled pixel.
func (c *Canvas) blendAt(x, y int, col Color, a float64) {
	if a <= 0 {
		return
	}
	if a > 1 {
		a = 1
	}
	a *= col.A
	i := (y*c.W*c.SS + x) * 4
	d := c.buf
	ia := 1 - a
	d[i] = col.R*a + d[i]*ia
	d[i+1] = col.G*a + d[i+1]*ia
	d[i+2] = col.B*a + d[i+2]*ia
	d[i+3] = a + d[i+3]*ia
}

// Fill paints every pixel whose center satisfies inside, within the given
// logical bounding box.
func (c *Canvas) Fill(x0, y0, x1, y1 float64, col Color, inside func(x, y float64) bool) {
	ss := float64(c.SS)
	px0 := int(math.Floor(x0 * ss))
	py0 := int(math.Floor(y0 * ss))
	px1 := int(math.Ceil(x1 * ss))
	py1 := int(math.Ceil(y1 * ss))
	if px0 < 0 {
		px0 = 0
	}
	if py0 < 0 {
		py0 = 0
	}
	if px1 > c.W*c.SS {
		px1 = c.W * c.SS
	}
	if py1 > c.H*c.SS {
		py1 = c.H * c.SS
	}
	for y := py0; y < py1; y++ {
		fy := (float64(y) + 0.5) / ss
		for x := px0; x < px1; x++ {
			fx := (float64(x) + 0.5) / ss
			if inside(fx, fy) {
				c.blendAt(x, y, col, 1)
			}
		}
	}
}

// Ellipse fills a (possibly rotated) ellipse.
func (c *Canvas) Ellipse(cx, cy, rx, ry, rot float64, col Color) {
	if rx <= 0 || ry <= 0 {
		return
	}
	cosr, sinr := math.Cos(-rot), math.Sin(-rot)
	r := math.Max(rx, ry)
	c.Fill(cx-r-1, cy-r-1, cx+r+1, cy+r+1, col, func(x, y float64) bool {
		dx, dy := x-cx, y-cy
		u := dx*cosr - dy*sinr
		v := dx*sinr + dy*cosr
		return (u*u)/(rx*rx)+(v*v)/(ry*ry) <= 1
	})
}

// Circle fills a circle.
func (c *Canvas) Circle(cx, cy, r float64, col Color) {
	c.Ellipse(cx, cy, r, r, 0, col)
}

// Ring draws the outline of an ellipse.
func (c *Canvas) Ring(cx, cy, rx, ry, w float64, col Color) {
	r := math.Max(rx, ry)
	c.Fill(cx-r-w, cy-r-w, cx+r+w, cy+r+w, col, func(x, y float64) bool {
		dx, dy := (x-cx)/rx, (y-cy)/ry
		d := math.Sqrt(dx*dx + dy*dy)
		edge := w / math.Max(rx, ry)
		return d <= 1 && d >= 1-edge
	})
}

// RoundRect fills a rounded rectangle.
func (c *Canvas) RoundRect(x0, y0, x1, y1, rad float64, col Color) {
	c.Fill(x0-1, y0-1, x1+1, y1+1, col, func(x, y float64) bool {
		cx := math.Min(math.Max(x, x0+rad), x1-rad)
		cy := math.Min(math.Max(y, y0+rad), y1-rad)
		dx, dy := x-cx, y-cy
		return dx*dx+dy*dy <= rad*rad
	})
}

// Poly fills a simple polygon (even-odd rule).
func (c *Canvas) Poly(pts []Point, col Color) {
	if len(pts) < 3 {
		return
	}
	minx, miny, maxx, maxy := pts[0].X, pts[0].Y, pts[0].X, pts[0].Y
	for _, p := range pts {
		minx = math.Min(minx, p.X)
		miny = math.Min(miny, p.Y)
		maxx = math.Max(maxx, p.X)
		maxy = math.Max(maxy, p.Y)
	}
	c.Fill(minx-1, miny-1, maxx+1, maxy+1, col, func(x, y float64) bool {
		in := false
		for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
			pi, pj := pts[i], pts[j]
			if (pi.Y > y) != (pj.Y > y) && x < (pj.X-pi.X)*(y-pi.Y)/(pj.Y-pi.Y)+pi.X {
				in = !in
			}
		}
		return in
	})
}

// Stroke draws a thick line with round caps.
func (c *Canvas) Stroke(x0, y0, x1, y1, w float64, col Color) {
	r := w / 2
	c.Fill(math.Min(x0, x1)-r-1, math.Min(y0, y1)-r-1, math.Max(x0, x1)+r+1, math.Max(y0, y1)+r+1, col, func(x, y float64) bool {
		return segDist(x, y, x0, y0, x1, y1) <= r
	})
}

// Curve strokes a smooth polyline through pts.
func (c *Canvas) Curve(pts []Point, w float64, col Color) {
	for i := 1; i < len(pts); i++ {
		c.Stroke(pts[i-1].X, pts[i-1].Y, pts[i].X, pts[i].Y, w, col)
	}
}

func segDist(px, py, x0, y0, x1, y1 float64) float64 {
	dx, dy := x1-x0, y1-y0
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return math.Hypot(px-x0, py-y0)
	}
	t := ((px-x0)*dx + (py-y0)*dy) / l2
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(px-(x0+t*dx), py-(y0+t*dy))
}

// Point is a 2D coordinate.
type Point struct{ X, Y float64 }

// Downsample box-filters the supersampled buffer into an 8-bit NRGBA image.
func (c *Canvas) Downsample() *image.NRGBA {
	ss := c.SS
	img := image.NewNRGBA(image.Rect(0, 0, c.W, c.H))
	n := float64(ss * ss)
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			var r, g, b, a float64
			for sy := 0; sy < ss; sy++ {
				base := ((y*ss+sy)*c.W*ss + x*ss) * 4
				for sx := 0; sx < ss; sx++ {
					i := base + sx*4
					r += c.buf[i]
					g += c.buf[i+1]
					b += c.buf[i+2]
					a += c.buf[i+3]
				}
			}
			r, g, b, a = r/n, g/n, b/n, a/n
			o := img.PixOffset(x, y)
			if a <= 0.002 {
				continue
			}
			// Un-premultiply for storage in NRGBA.
			img.Pix[o] = clamp8(r / a)
			img.Pix[o+1] = clamp8(g / a)
			img.Pix[o+2] = clamp8(b / a)
			img.Pix[o+3] = clamp8(a)
		}
	}
	return img
}

func clamp8(v float64) uint8 {
	v = v * 255
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}
