package blob

import "math"

// SkinKind picks the silhouette.
type SkinKind int

const (
	KindSlime SkinKind = iota
	KindCat
	KindGhost
	KindStar
	KindBean
)

// Skin is one selectable squishy.
type Skin struct {
	Key    string
	Name   string
	Blurb  string
	Kind   SkinKind
	Body   Color
	Belly  Color
	Accent Color
	Eye    Color
}

// Skins lists every squishy, in menu order.
var Skins = []Skin{
	{
		Key: "lime", Name: "Lime", Blurb: "a green slime with no bones at all",
		Kind: KindSlime, Body: RGB(0x9BE36B), Belly: RGB(0xD8F7BC), Accent: RGB(0x63B93F), Eye: RGB(0x23331C),
	},
	{
		Key: "mochi", Name: "Mochi", Blurb: "a cat that is somehow also a jelly",
		Kind: KindCat, Body: RGB(0xF7D9AE), Belly: RGB(0xFFF2DE), Accent: RGB(0xE5A47A), Eye: RGB(0x3A2E2A),
	},
	{
		Key: "boo", Name: "Boo", Blurb: "a ghost with a very soft head",
		Kind: KindGhost, Body: RGB(0xE8EAFF), Belly: RGB(0xFFFFFF), Accent: RGB(0xB8BCEF), Eye: RGB(0x2E2F4A),
	},
	{
		Key: "sunny", Name: "Sunny", Blurb: "a star that landed on your desktop",
		Kind: KindStar, Body: RGB(0xFFD86B), Belly: RGB(0xFFF0BF), Accent: RGB(0xE9A93B), Eye: RGB(0x4A3517),
	},
	{
		Key: "bean", Name: "Bean", Blurb: "a pink bean, extremely squishable",
		Kind: KindBean, Body: RGB(0xF7A8C4), Belly: RGB(0xFFD9E6), Accent: RGB(0xDE7C9E), Eye: RGB(0x46222F),
	},
}

// SkinByKey returns the skin with that key, or the first one.
func SkinByKey(key string) Skin {
	for _, s := range Skins {
		if s.Key == key {
			return s
		}
	}
	return Skins[0]
}

// Mood is the face.
type Mood int

const (
	MoodIdle Mood = iota
	MoodHappy
	MoodSurprised
)

// Heart is one floating particle, in canvas coordinates.
type Heart struct {
	X, Y  float64
	Life  float64
	Drift float64
}

// Pose is one frame of squish.
type Pose struct {
	T        float64
	SquashX  float64 // 1 = round; >1 wide and flat
	SquashY  float64
	LookX    float64
	LookY    float64
	Blink    float64
	Mood     Mood
	Jiggle   float64 // small wobble, 0..1
	Hearts   []Heart
	Sparkles bool
}

// Draw paints one squishy centred at (cx, cy) with the given radius.
func Draw(c *Canvas, s Skin, p Pose, cx, cy, r float64) {
	rx := r * p.SquashX
	ry := r * p.SquashY

	// Shadow on the ground, drawn by the caller only when close to it.

	switch s.Kind {
	case KindStar:
		drawStar(c, s, p, cx, cy, rx, ry)
	case KindGhost:
		drawGhostBody(c, s, p, cx, cy, rx, ry)
	case KindBean:
		c.Ellipse(cx, cy, rx*1.12, ry*0.88, 0.18, s.Body)
		c.Ellipse(cx-rx*0.25, cy-ry*0.15, rx*0.5, ry*0.35, 0.18, s.Belly)
	case KindCat:
		// Ears first, so the head sits on top of them.
		for _, side := range []float64{-1, 1} {
			inner := cx + side*rx*0.12
			outer := cx + side*rx*0.88
			apex := cx + side*rx*0.62
			c.Poly([]Point{
				{inner, cy - ry*0.72},
				{outer, cy - ry*0.72},
				{apex, cy - ry*1.38},
			}, s.Body)
			c.Poly([]Point{
				{inner + side*rx*0.1, cy - ry*0.8},
				{outer - side*rx*0.12, cy - ry*0.8},
				{apex, cy - ry*1.16},
			}, s.Accent)
		}
		c.Ellipse(cx, cy, rx, ry, 0, s.Body)
		c.Ellipse(cx, cy+ry*0.3, rx*0.55, ry*0.4, 0, s.Belly)
	default: // slime
		c.Ellipse(cx, cy, rx, ry, 0, s.Body)
		c.Ellipse(cx, cy+ry*0.3, rx*0.6, ry*0.42, 0, s.Belly)
	}

	// Shine.
	c.Ellipse(cx-rx*0.42, cy-ry*0.48, rx*0.14, ry*0.1, -0.5, Color{A: 1}.WithA(0.55).blend(0xFFFFFF))
	c.Circle(cx+rx*0.5, cy-ry*0.24, rx*0.06, Color{A: 1}.WithA(0.4).blend(0xFFFFFF))

	drawFace(c, s, p, cx, cy, math.Min(rx, ry))

	for _, h := range p.Hearts {
		drawHeart(c, h, r*0.26)
	}
}

func drawGhostBody(c *Canvas, s Skin, p Pose, cx, cy, rx, ry float64) {
	bump := rx * 0.24
	c.Ellipse(cx, cy-bump*0.35, rx, ry, 0, s.Body)
	for i := -1; i <= 1; i++ {
		wave := math.Sin(p.T*2.6+float64(i)*1.4) * 1.2
		c.Circle(cx+float64(i)*rx*0.62, cy+ry*0.86+wave, bump, s.Body)
	}
	c.Ellipse(cx, cy+ry*0.12, rx*0.56, ry*0.4, 0, s.Belly)
}

func drawStar(c *Canvas, s Skin, p Pose, cx, cy, rx, ry float64) {
	pts := make([]Point, 0, 10)
	rot := p.T * 0.35
	for i := 0; i < 10; i++ {
		a := rot + float64(i)*math.Pi/5 - math.Pi/2
		rr := 1.0
		if i%2 == 1 {
			rr = 0.52
		}
		pts = append(pts, Point{cx + math.Cos(a)*rx*rr, cy + math.Sin(a)*ry*rr})
	}
	c.Poly(pts, s.Body)
}

func drawFace(c *Canvas, s Skin, p Pose, cx, cy, r float64) {
	eyeR := r * 0.16
	eyeDX := r * 0.34
	eyeY := cy - r*0.1

	for _, side := range []float64{-1, 1} {
		ex := cx + side*eyeDX
		switch p.Mood {
		case MoodHappy:
			c.Curve([]Point{{ex - eyeR, eyeY + eyeR*0.35}, {ex, eyeY - eyeR*0.6}, {ex + eyeR, eyeY + eyeR*0.35}}, eyeR*0.35, s.Eye)
		case MoodSurprised:
			c.Circle(ex, eyeY, eyeR*1.25, s.Eye)
			c.Circle(ex-eyeR*0.35, eyeY-eyeR*0.4, eyeR*0.4, RGB(0xFFFFFF))
		default:
			if p.Blink > 0.55 {
				c.Curve([]Point{{ex - eyeR, eyeY}, {ex, eyeY + eyeR*0.4}, {ex + eyeR, eyeY}}, eyeR*0.32, s.Eye)
				continue
			}
			c.Ellipse(ex, eyeY, eyeR, eyeR*(1-0.65*p.Blink), 0, s.Eye)
			c.Circle(ex+p.LookX*eyeR*0.4, eyeY+p.LookY*eyeR*0.4, eyeR*0.34, Color{A: 1}.WithA(0.85).blend(0xFFFFFF))
		}
	}

	// Cheeks.
	for _, side := range []float64{-1, 1} {
		c.Ellipse(cx+side*r*0.6, cy+r*0.16, r*0.15, r*0.09, 0, s.Accent.WithA(0.45))
	}

	// Mouth.
	mouthY := cy + r*0.28
	switch p.Mood {
	case MoodHappy:
		c.Ellipse(cx, mouthY, r*0.15, r*0.12, 0, Color{A: 1}.WithA(0.85).blend(0x5A3B3B))
	case MoodSurprised:
		c.Ellipse(cx, mouthY, r*0.1, r*0.13, 0, Color{A: 1}.WithA(0.85).blend(0x5A3B3B))
	default:
		c.Curve([]Point{
			{cx - r*0.16, mouthY}, {cx - r*0.08, mouthY + r*0.07}, {cx, mouthY},
			{cx + r*0.08, mouthY + r*0.07}, {cx + r*0.16, mouthY},
		}, r*0.045, s.Eye)
	}
}

func drawHeart(c *Canvas, h Heart, size float64) {
	scale := 0.6 + 0.4*h.Life
	s := size * scale
	x, y := h.X, h.Y
	col := RGB(0xFF6FA5).WithA(math.Min(1, h.Life*1.6))
	c.Circle(x-s*0.28, y-s*0.15, s*0.3, col)
	c.Circle(x+s*0.28, y-s*0.15, s*0.3, col)
	c.Poly([]Point{
		{x - s*0.56, y - s*0.05},
		{x + s*0.56, y - s*0.05},
		{x, y + s*0.72},
	}, col)
}

// blend tints a color toward a hex value, keeping its alpha.
func (c Color) blend(hex uint32) Color {
	o := RGB(hex)
	return Color{R: o.R, G: o.G, B: o.B, A: c.A}
}
