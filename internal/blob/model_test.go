package blob

import (
	"math"
	"testing"
)

func newTestModel() *Model {
	m := NewModel(7)
	m.SetWork(Rect{X: 0, Y: 0, W: 800, H: 600})
	m.Pos = Point{X: 400, Y: 100}
	return m
}

func tick(m *Model, n int) {
	in := Input{Cursor: Point{X: 0, Y: 0}, Work: Rect{X: 0, Y: 0, W: 800, H: 600}, CanvasW: 240, CanvasH: 240}
	for i := 0; i < n; i++ {
		m.Update(1.0/60, in)
	}
}

func TestFallsAndRestsOnFloor(t *testing.T) {
	m := newTestModel()
	tick(m, 600)
	floor := 600 - m.R*0.92
	if math.Abs(m.Pos.Y-floor) > 1 {
		t.Fatalf("blob y = %v, want %v", m.Pos.Y, floor)
	}
	if !m.resting {
		t.Fatal("blob never settled")
	}
}

func TestBouncesOffWall(t *testing.T) {
	m := newTestModel()
	m.Pos = Point{X: 780, Y: 300}
	m.Vel = Point{X: 900, Y: 0}
	tick(m, 30)
	if m.Pos.X > 800-m.R*0.92+1 {
		t.Fatalf("blob left the screen: %v", m.Pos.X)
	}
	if m.Vel.X >= 0 {
		t.Fatalf("blob did not bounce: vx = %v", m.Vel.X)
	}
}

func TestBoopLiftsAndMakesHearts(t *testing.T) {
	m := newTestModel()
	m.Boop(240, 240)
	if m.Vel.Y >= 0 {
		t.Fatalf("boop did not lift the blob: vy = %v", m.Vel.Y)
	}
	if len(m.Pose().Hearts) == 0 {
		t.Fatal("boop made no hearts")
	}
}

func TestGrabFollowsCursor(t *testing.T) {
	m := newTestModel()
	m.Grab(Point{X: 400, Y: 100})
	in := Input{Cursor: Point{X: 500, Y: 200}, Work: Rect{X: 0, Y: 0, W: 800, H: 600}, Dragging: true}
	m.Update(1.0/60, in)
	if math.Abs(m.Pos.X-500) > 1 || math.Abs(m.Pos.Y-200) > 1 {
		t.Fatalf("blob did not follow the cursor: %v", m.Pos)
	}
	m.Release()
	if m.dragging {
		t.Fatal("release did not end the drag")
	}
}

func TestSquashRecovers(t *testing.T) {
	m := newTestModel()
	m.sqY = 0.5
	m.sqX = 1.4
	work := Rect{X: 0, Y: 0, W: 800, H: 100000} // stay in the air
	for i := 0; i < 120; i++ {
		m.Update(1.0/60, Input{Work: work, CanvasW: 240, CanvasH: 240})
	}
	if math.Abs(m.sqY-1) > 0.05 || math.Abs(m.sqX-1) > 0.05 {
		t.Fatalf("squash did not recover: %v %v", m.sqX, m.sqY)
	}
}

func TestStaysInsideWorkArea(t *testing.T) {
	m := newTestModel()
	m.Pos = Point{X: 5, Y: 300}
	m.Vel = Point{X: -800, Y: 0}
	tick(m, 30)
	if m.Pos.X < 0 {
		t.Fatalf("blob left the screen: %v", m.Pos.X)
	}
}

func TestEverySkinRenders(t *testing.T) {
	for _, s := range Skins {
		c := NewCanvas(120, 120, 2)
		Draw(c, s, Pose{SquashX: 1, SquashY: 1}, 60, 60, 44)
		img := c.Downsample()
		opaque := 0
		for p := 3; p < len(img.Pix); p += 4 {
			if img.Pix[p] > 0 {
				opaque++
			}
		}
		if opaque < 300 {
			t.Fatalf("%s drew almost nothing (%d px)", s.Key, opaque)
		}
	}
}
