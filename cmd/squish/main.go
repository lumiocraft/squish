// Command squish puts a squishy little blob on your Windows desktop:
// drag it, throw it, bounce it off the screen edges and boop it.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lumiocraft/squish/internal/blob"
)

var version = "dev"

type options struct {
	Scale float64
	Skin  string
}

func main() {
	var (
		showVersion = flag.Bool("version", false, "print the version and exit")
		scale       = flag.Float64("scale", 0, "size override (0.6 tiny, 0.8 small, 1 medium, 1.4 large)")
		skinKey     = flag.String("skin", "", "squishy to start with (lime, mochi, boo, sunny, bean)")
		selftest    = flag.Bool("selftest", false, "run a short self-test of the renderer and physics, then exit")
		makeGIF     = flag.Bool("gif", false, "render the demo GIF and skin sheet into assets/ and exit")
	)
	flag.Parse()

	if *showVersion {
		fmt.Println("squish", version)
		return
	}
	if *makeGIF {
		if err := writeAssets("assets"); err != nil {
			fmt.Fprintln(os.Stderr, "gif:", err)
			os.Exit(1)
		}
		fmt.Println("wrote assets/demo.gif and assets/skins.png")
		return
	}
	if *selftest {
		if err := selftestAll(); err != nil {
			fmt.Fprintln(os.Stderr, "selftest failed:", err)
			os.Exit(1)
		}
		fmt.Println("selftest ok: renderer, physics and overlay frames")
		return
	}
	if *scale != 0 && (*scale < 0.6 || *scale > 1.4) {
		fmt.Fprintln(os.Stderr, "squish: -scale must be between 0.6 and 1.4 (0 uses your saved size)")
		os.Exit(2)
	}

	if err := runOverlay(version, options{Scale: *scale, Skin: *skinKey}); err != nil {
		fmt.Fprintln(os.Stderr, "squish:", err)
		os.Exit(1)
	}
}

func writeAssets(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := blob.WriteDemoGIF(filepath.Join(dir, "demo.gif"), 0); err != nil {
		return err
	}
	return blob.WriteSheet(filepath.Join(dir, "skins.png"))
}

func selftestAll() error {
	for i := range blob.Skins {
		c := blob.NewCanvas(120, 120, 2)
		blob.Draw(c, blob.Skins[i], blob.Pose{SquashX: 1, SquashY: 1, Mood: blob.MoodHappy}, 60, 60, 44)
		img := c.Downsample()
		opaque := 0
		for p := 3; p < len(img.Pix); p += 4 {
			if img.Pix[p] > 0 {
				opaque++
			}
		}
		if opaque < 200 {
			return fmt.Errorf("skin %s drew almost nothing", blob.Skins[i].Key)
		}
	}
	m := blob.NewModel(1)
	m.SetWork(blob.Rect{X: 0, Y: 0, W: 800, H: 600})
	m.Pos = blob.Point{X: 400, Y: 100}
	for i := 0; i < 180; i++ {
		m.Update(1.0/30, blob.Input{Cursor: blob.Point{X: 0, Y: 0}, Work: blob.Rect{X: 0, Y: 0, W: 800, H: 600}, CanvasW: 240, CanvasH: 240})
	}
	if m.Pos.Y > 600 {
		return fmt.Errorf("blob fell through the floor: %v", m.Pos)
	}
	m.Boop(240, 240)
	if len(m.Pose().Hearts) == 0 {
		return fmt.Errorf("boop made no hearts")
	}
	return selftestOverlay()
}
