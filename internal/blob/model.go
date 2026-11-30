package blob

import (
	"math"
	"math/rand"
)

// Rect is a screen rectangle in pixels.
type Rect struct{ X, Y, W, H float64 }

// Input is one tick of the outside world.
type Input struct {
	Cursor   Point
	Work     Rect
	Dragging bool
	Click    bool
	CanvasW  int
	CanvasH  int
}

// Model is the physics and mood of one squishy. It has no Windows code.
type Model struct {
	Skin     int
	Pos      Point
	Vel      Point
	R        float64
	t        float64
	sqX      float64
	sqY      float64
	blink    float64
	blinkT   float64
	hearts   []Heart
	dragging bool
	grabOff  Point
	lastPos  Point
	work     Rect
	mood     Mood
	moodT    float64
	resting  bool
	rnd      *rand.Rand
}

// NewModel puts a blob in the middle of a 1920x1080 screen.
func NewModel(seed int64) *Model {
	m := &Model{
		rnd:    rand.New(rand.NewSource(seed)),
		work:   Rect{X: 0, Y: 0, W: 1920, H: 1080},
		Pos:    Point{X: 960, Y: 700},
		R:      46,
		sqX:    1,
		sqY:    1,
		blinkT: 1.5 + rand.Float64()*3,
	}
	return m
}

// SetWork tells the model where the screen edges are.
func (m *Model) SetWork(r Rect) {
	if r.W < 120 || r.H < 120 {
		return
	}
	m.work = r
}

// Grab starts a drag at the given cursor position.
func (m *Model) Grab(cursor Point) {
	m.dragging = true
	m.grabOff = Point{X: m.Pos.X - cursor.X, Y: m.Pos.Y - cursor.Y}
	m.lastPos = m.Pos
	m.Vel = Point{}
}

// Release ends a drag, keeping the throw velocity.
func (m *Model) Release() {
	m.dragging = false
}

// Boop bounces the blob up and makes it happy.
func (m *Model) Boop(w, h int) {
	m.Vel.Y = -640
	m.Vel.X += (m.rnd.Float64() - 0.5) * 120
	m.sqY = 1.3
	m.sqX = 0.8
	m.mood = MoodSurprised
	m.moodT = 0.25
	m.spawnHearts(w, h, 3)
}

func (m *Model) spawnHearts(w, h int, n int) {
	for i := 0; i < n; i++ {
		m.hearts = append(m.hearts, Heart{
			X:     float64(w)*0.5 + (m.rnd.Float64()-0.5)*float64(w)*0.4,
			Y:     float64(h)*0.42 + (m.rnd.Float64()-0.5)*float64(h)*0.1,
			Life:  1,
			Drift: (m.rnd.Float64() - 0.5) * 40,
		})
	}
	if len(m.hearts) > 12 {
		m.hearts = m.hearts[len(m.hearts)-12:]
	}
}

// Update advances the physics by dt seconds.
func (m *Model) Update(dt float64, in Input) {
	if dt <= 0 {
		return
	}
	if dt > 0.1 {
		dt = 0.1
	}
	m.t += dt
	m.SetWork(in.Work)

	// Blinking.
	m.blinkT -= dt
	if m.blinkT <= 0 {
		m.blinkT = 2 + m.rnd.Float64()*4
		m.blink = 1
	}
	if m.blink > 0 {
		m.blink -= dt * 7
		if m.blink < 0 {
			m.blink = 0
		}
	}

	// Hearts.
	keep := m.hearts[:0]
	for _, h := range m.hearts {
		h.Life -= dt * 0.75
		h.Y -= dt * 55
		h.X += h.Drift * dt
		if h.Life > 0 {
			keep = append(keep, h)
		}
	}
	m.hearts = keep

	if in.Click && !m.dragging {
		m.Boop(in.CanvasW, in.CanvasH)
	}

	if m.moodT > 0 {
		m.moodT -= dt
		if m.moodT <= 0 {
			m.mood = MoodHappy
			m.moodT = 0.5
		}
	} else if m.mood == MoodHappy {
		m.mood = MoodIdle
	}

	if in.Dragging {
		if !m.dragging {
			m.Grab(in.Cursor)
		}
		prev := m.Pos
		m.Pos = Point{X: in.Cursor.X + m.grabOff.X, Y: in.Cursor.Y + m.grabOff.Y}
		m.Vel = Point{X: (m.Pos.X - prev.X) / dt, Y: (m.Pos.Y - prev.Y) / dt}
		m.sqX, m.sqY = 0.92, 1.1
		m.resting = false
		return
	}
	if m.dragging {
		m.Release()
	}

	// Gravity and integration.
	m.Vel.Y += 2400 * dt
	m.Pos.X += m.Vel.X * dt
	m.Pos.Y += m.Vel.Y * dt

	// Floor.
	floor := m.work.Y + m.work.H - m.R*0.92
	if m.Pos.Y > floor {
		m.Pos.Y = floor
		if m.Vel.Y > 140 {
			m.Vel.Y = -m.Vel.Y * 0.58
			m.sqY = 0.62
			m.sqX = 1.22
			m.mood = MoodSurprised
			m.moodT = 0.18
		} else {
			m.Vel.Y = 0
			m.resting = true
			m.sqY = 0.82
			m.sqX = 1.1
		}
		m.Vel.X *= 0.9
	}
	// Ceiling.
	if m.Pos.Y < m.work.Y+m.R*0.92 {
		m.Pos.Y = m.work.Y + m.R*0.92
		m.Vel.Y = math.Abs(m.Vel.Y) * 0.4
		m.sqY = 0.8
		m.sqX = 1.15
	}
	// Walls.
	if m.Pos.X < m.work.X+m.R*0.92 {
		m.Pos.X = m.work.X + m.R*0.92
		m.Vel.X = math.Abs(m.Vel.X) * 0.62
		m.sqX = 0.66
		m.sqY = 1.2
	}
	if m.Pos.X > m.work.X+m.work.W-m.R*0.92 {
		m.Pos.X = m.work.X + m.work.W - m.R*0.92
		m.Vel.X = -math.Abs(m.Vel.X) * 0.62
		m.sqX = 0.66
		m.sqY = 1.2
	}

	// Settle.
	if m.resting && math.Abs(m.Vel.X) < 8 {
		m.Vel.X = 0
	}

	// Ease the squash back to round.
	m.sqX += (1 - m.sqX) * math.Min(1, dt*9)
	m.sqY += (1 - m.sqY) * math.Min(1, dt*9)
}

// Pose builds the frame to draw.
func (m *Model) Pose() Pose {
	p := Pose{
		T:       m.t,
		SquashX: m.sqX,
		SquashY: m.sqY,
		Blink:   m.blink,
		Mood:    m.mood,
		Hearts:  m.hearts,
	}
	// A slow breathing wobble while resting.
	if m.resting {
		p.SquashY += math.Sin(m.t*1.8) * 0.03
		p.SquashX -= math.Sin(m.t*1.8) * 0.03
	}
	return p
}
