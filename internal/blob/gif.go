package blob

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/png"
	"math"
	"os"
	"sort"
)

// Frame renders one demo frame with a soft card background.
func Frame(m *Model, w, h int, cursor, origin *Point) *image.NRGBA {
	c := NewCanvas(w, h, 3)
	c.Fill(0, 0, float64(w), float64(h), RGB(0xFAF6EE), func(x, y float64) bool { return true })

	ox, oy := 0.0, 0.0
	if origin != nil {
		ox, oy = m.Pos.X-origin.X, m.Pos.Y-origin.Y
	}
	cx := float64(w)/2 + ox
	cy := float64(h)/2 + oy

	// Ground shadow, tighter when the blob is close to the floor.
	ground := float64(h) - 34
	dist := math.Abs(ground - (cy + m.R))
	// Solid, opaque shadow: it shrinks as the blob lifts instead of fading.
	shrink := 1 - math.Min(0.35, dist/float64(h)*0.9)
	c.Ellipse(cx, ground+16, m.R*1.05*shrink, 7, 0, RGB(0xE2D6C0))
	c.Fill(0, ground+18, float64(w), float64(h), RGB(0xF3ECDF), func(x, y float64) bool { return true })

	Draw(c, Skins[m.Skin], m.Pose(), cx, cy, m.R)

	if cursor != nil {
		px := float64(w)/2 + (cursor.X - origin.X)
		py := float64(h)/2 + (cursor.Y - origin.Y)
		if px > 4 && px < float64(w)-12 && py > 4 && py < float64(h)-12 {
			drawCursor(c, px, py, 20)
		}
	}
	return c.Downsample()
}

// WriteDemoGIF renders the README clip: the blob drops in, bounces, gets
// grabbed and thrown, bounces off a wall and then gets booped.
func WriteDemoGIF(path string, skinIndex int) error {
	const (
		w   = 320
		h   = 260
		fps = 20
	)
	m := NewModel(3)
	m.Skin = skinIndex
	m.SetWork(Rect{X: 0, Y: 0, W: w, H: h})
	m.Pos = Point{X: w * 0.5, Y: 40}
	origin := Point{X: w * 0.5, Y: h * 0.5}

	var frames []*image.Paletted
	total := 7.2
	dt := 1.0 / fps
	var grabAt Point
	grabbed := false
	booped := false

	for f := 0; f < int(total*fps); f++ {
		t := float64(f) * dt
		var cursor *Point
		in := Input{Work: Rect{X: 0, Y: 0, W: w, H: h}, CanvasW: w, CanvasH: h}
		in.Cursor = Point{X: -500, Y: -500}

		switch {
		case t < 2.2:
			// Free fall and two bounces.
		case t < 2.9:
			// The cursor flies in to grab it.
			k := (t - 2.2) / 0.7
			c := Point{X: m.Pos.X + (1-k)*70, Y: m.Pos.Y - 40}
			cursor = &c
			in.Cursor = c
		case t < 4.0:
			// Dragged up and to the left, then let go.
			if !grabbed {
				grabAt = m.Pos
				grabbed = true
			}
			k := (t - 2.9) / 1.1
			ease := 1 - math.Pow(1-k, 2)
			c := Point{X: grabAt.X - 95*ease, Y: grabAt.Y - 120*math.Sin(ease*math.Pi*0.55)}
			cursor = &c
			in.Cursor = c
			in.Dragging = true
		case t < 5.9:
			// Flies, hits the wall and bounces.
			in.Cursor = Point{X: m.Pos.X + 40, Y: m.Pos.Y}
		default:
			// Boop.
			c := Point{X: m.Pos.X + 26, Y: m.Pos.Y + 8}
			cursor = &c
			in.Cursor = c
			if !booped && t > 6.2 {
				in.Click = true
				booped = true
			}
		}

		m.Update(dt, in)
		img := Frame(m, w, h, cursor, &origin)
		pal := image.NewPaletted(img.Bounds(), framePalette(img))
		draw.Draw(pal, pal.Bounds(), img, image.Point{}, draw.Src)
		frames = append(frames, pal)
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	delays := make([]int, len(frames))
	for i := range delays {
		delays[i] = 100 / fps
	}
	return gif.EncodeAll(f, &gif.GIF{
		Image:     frames,
		Delay:     delays,
		LoopCount: 0,
		Config:    image.Config{ColorModel: frames[0].Palette, Width: w, Height: h},
	})
}

// WriteSheet renders every skin in one row.
func WriteSheet(path string) error {
	cell := 150
	w := cell * len(Skins)
	h := 170
	c := NewCanvas(w, h, 3)
	c.Fill(0, 0, float64(w), float64(h), RGB(0xFBF7F0), func(x, y float64) bool { return true })
	c.Ellipse(float64(w)/2, float64(h)*0.86, float64(w)*0.42, 8, 0, RGB(0xEADFCB))
	for i, s := range Skins {
		sub := NewCanvas(cell, h, 3)
		p := Pose{T: float64(i) * 1.3, SquashX: 1, SquashY: 1, Mood: MoodIdle}
		if i%2 == 1 {
			p.Mood = MoodHappy
		}
		Draw(sub, s, p, float64(cell)/2, float64(h)*0.56, 44)
		blit(c, sub.Downsample(), i*cell, 0)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, c.Downsample())
}

func blit(c *Canvas, img *image.NRGBA, ox, oy int) {
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			o := img.PixOffset(x, y)
			a := float64(img.Pix[o+3]) / 255
			if a == 0 {
				continue
			}
			col := Color{
				R: float64(img.Pix[o]) / 255,
				G: float64(img.Pix[o+1]) / 255,
				B: float64(img.Pix[o+2]) / 255,
				A: a,
			}
			ss := c.SS
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					px := (ox+x)*ss + sx
					py := (oy+y)*ss + sy
					if px < 0 || py < 0 || px >= c.W*ss || py >= c.H*ss {
						continue
					}
					c.blendAt(px, py, col, 1)
				}
			}
		}
	}
}

func drawCursor(c *Canvas, x, y, s float64) {
	outline := RGB(0x2A211C)
	white := RGB(0xFFFFFF)
	pts := []Point{
		{x, y}, {x, y + s*1.05}, {x + s*0.28, y + s*0.80}, {x + s*0.46, y + s*1.18},
		{x + s*0.62, y + s*1.10}, {x + s*0.44, y + s*0.72}, {x + s*0.78, y + s*0.69},
	}
	c.Poly(pts, outline)
	inner := make([]Point, len(pts))
	for i, p := range pts {
		inner[i] = Point{x + (p.X-x)*0.74 + s*0.13, y + (p.Y-y)*0.74 + s*0.10}
	}
	c.Poly(inner, white)
}

// framePalette picks the 255 most used colors of a frame (5 bits per
// channel). It keeps the real hues; a fixed web palette turned the warm
// background gray and added teal and magenta dither specks.
func framePalette(img image.Image) color.Palette {
	count := map[uint32]int{}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			count[(r>>11)<<10|(g>>11)<<5|bl>>11]++
		}
	}
	keys := make([]uint32, 0, len(count))
	for k := range count {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if count[keys[i]] != count[keys[j]] {
			return count[keys[i]] > count[keys[j]]
		}
		return keys[i] < keys[j]
	})
	if len(keys) > 255 {
		keys = keys[:255]
	}
	pal := color.Palette{color.RGBA{0, 0, 0, 255}}
	for _, k := range keys {
		r, g, bl := uint8(k>>10&31)<<3|4, uint8(k>>5&31)<<3|4, uint8(k&31)<<3|4
		pal = append(pal, color.RGBA{r, g, bl, 255})
	}
	return pal
}
