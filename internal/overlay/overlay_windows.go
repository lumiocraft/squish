//go:build windows

// Package overlay puts the squishy on the Windows desktop: a transparent,
// always-on-top, per-pixel-alpha window driven by plain Win32 calls.
package overlay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/lumiocraft/squish/internal/blob"
	"github.com/lumiocraft/squish/internal/migrate"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pGetMessage          = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pPostMessage         = user32.NewProc("PostMessageW")
	pSetTimer            = user32.NewProc("SetTimer")
	pUpdateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pLoadCursor          = user32.NewProc("LoadCursorW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pGetAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenu          = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pSystemParametersInf = user32.NewProc("SystemParametersInfoW")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pRegisterWindowMsg   = user32.NewProc("RegisterWindowMessageW")
	pCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	pDestroyIcon         = user32.NewProc("DestroyIcon")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreateBitmap       = gdi32.NewProc("CreateBitmap")

	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pCreateMutex     = kernel32.NewProc("CreateMutexW")

	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	pShellExecute    = shell32.NewProc("ShellExecuteW")
)

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmEndSession  = 0x0016
	wmLButtonDown = 0x0201
	wmLButtonUp   = 0x0202
	wmRButtonUp   = 0x0205
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmApp         = 0x8000

	wsPopup          = 0x80000000
	wsExLayered      = 0x00080000
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExNoActivate   = 0x08000000
	ulwAlpha         = 2
	acSrcOver        = 0
	acSrcAlpha       = 1
	swShowNoActivate = 4
	swpNoSize        = 0x1
	swpNoMove        = 0x2
	swpNoZOrder      = 0x4
	swpNoActivate    = 0x10
	spiGetWorkArea   = 0x30
	mfString         = 0
	mfChecked        = 8
	mfGrayed         = 1
	mfSeparator      = 0x800
	mfPopup          = 0x10
	tpmRightButton   = 0x2
	tpmReturnCmd     = 0x100
	nimAdd           = 0
	nimDelete        = 2
	nifMessage       = 1
	nifIcon          = 2
	nifTip           = 4

	idPause    = 1
	idAutorun  = 2
	idGitHub   = 3
	idQuit     = 4
	idReset    = 5
	idSkinBase = 20
	idSizeBase = 40

	trayMsg     = wmApp + 1
	timerID     = 1
	runKeyPath  = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue    = "Squish"
	oldRunValue = "LumioSquish"
	repoURL     = "https://github.com/lumiocraft/squish"

	baseCanvas = 240.0
	baseRadius = 46.0
)

var hwndTopmost = ^uintptr(0)

type point struct{ X, Y int32 }
type size struct{ Cx, Cy int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}
type blendFunction struct{ BlendOp, BlendFlags, SourceConstantAlpha, AlphaFormat byte }
type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}
type iconInfo struct {
	FIcon          int32
	XHot, YHot     uint32
	MaskBmp, Color uintptr
}
type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        windows.GUID
	BalloonIcon     uintptr
}

// Options are the command-line overrides.
type Options struct {
	Scale float64
	Skin  string
}

// Config lives in %AppData%\Squish\config.json.
type Config struct {
	X     int32   `json:"x,omitempty"`
	Y     int32   `json:"y,omitempty"`
	Set   bool    `json:"placed,omitempty"`
	Skin  string  `json:"skin,omitempty"`
	Scale float64 `json:"scale,omitempty"`
}

var sizes = []struct {
	Name  string
	Scale float64
}{{"Tiny", 0.6}, {"Small", 0.8}, {"Medium", 1.0}, {"Large", 1.4}}

type app struct {
	version string
	hwnd    uintptr
	cfg     Config
	model   *blob.Model
	canvas  *blob.Canvas
	w, h    int
	memDC   uintptr
	dib     uintptr
	oldBmp  uintptr
	bits    []byte
	prev    []byte
	last    time.Time
	paused  bool
	icon    uintptr
	taskbar uint32
	pressed bool
	dragged bool
	pressAt point
	lastTop time.Time
	frames  int
}

var theApp *app

func cfgPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Squish", "config.json")
}

// oldCfgPath is where versions before the rename kept the settings.
func oldCfgPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Lumio", "Squish", "config.json")
}

func (a *app) loadConfig() {
	migrateAutorun()
	_, _ = migrate.CopyOnce(oldCfgPath(), cfgPath())
	a.cfg = Config{Scale: 1.0, Skin: blob.Skins[0].Key}
	if b, err := os.ReadFile(cfgPath()); err == nil {
		_ = json.Unmarshal(b, &a.cfg)
	}
	if a.cfg.Scale < 0.4 || a.cfg.Scale > 3 {
		a.cfg.Scale = 1.0
	}
	if a.cfg.Skin == "" {
		a.cfg.Skin = blob.Skins[0].Key
	}
}

func (a *app) saveConfig() {
	p := cfgPath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.MarshalIndent(a.cfg, "", "  ")
	_ = os.WriteFile(p, b, 0o644)
}

func u16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func skinIndex(key string) int {
	for i, s := range blob.Skins {
		if s.Key == key {
			return i
		}
	}
	return 0
}

// Run starts the squishy and blocks until the user quits.
func Run(version string, opts Options) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	pSetProcessDPIAware.Call()
	name := u16(`Local\SquishSingleton`)
	h, _, err := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return fmt.Errorf("mutex: %w", err)
	}
	if err == windows.ERROR_ALREADY_EXISTS {
		return nil
	}

	a := &app{version: version, last: time.Now()}
	theApp = a
	a.loadConfig()
	if opts.Scale > 0 {
		a.cfg.Scale = opts.Scale
	}
	if opts.Skin != "" {
		a.cfg.Skin = opts.Skin
	}
	if err := a.init(); err != nil {
		return err
	}
	defer a.shutdown()

	a.addTray()
	pSetTimer.Call(a.hwnd, timerID, 33, 0)

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

// SelfTest builds the window and runs a few hundred physics frames.
func SelfTest() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pSetProcessDPIAware.Call()

	a := &app{version: "selftest", last: time.Now()}
	theApp = a
	a.loadConfig()
	if err := a.init(); err != nil {
		return err
	}
	defer a.shutdown()

	work := a.workArea()
	a.model.Pos = blob.Point{X: work.X + work.W*0.5, Y: work.Y + 80}
	for i := 0; i < 240; i++ {
		a.step(1.0/30, blob.Point{X: work.X + work.W*0.5, Y: work.Y + work.H*0.5}, work)
	}
	if a.frames < 120 {
		return fmt.Errorf("only %d frames drawn", a.frames)
	}
	if a.model.Pos.Y > work.Y+work.H {
		return fmt.Errorf("blob fell through the floor: %v", a.model.Pos)
	}
	if err := writeSnapshot(a); err != nil {
		return err
	}
	return nil
}

func (a *app) init() error {
	a.model = blob.NewModel(time.Now().UnixNano())
	a.model.Skin = skinIndex(a.cfg.Skin)
	a.resizeCanvas()

	inst, _, _ := pGetModuleHandle.Call(0)
	cur, _, _ := pLoadCursor.Call(0, 32649)
	cls := u16("SquishWindow")
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  inst,
		Cursor:    cur,
		ClassName: cls,
	}
	if r, _, e := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %w", e)
	}
	hwnd, _, e := pCreateWindowEx.Call(
		wsExLayered|wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Squish"))), wsPopup,
		0, 0, uintptr(a.w), uintptr(a.h), 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %w", e)
	}
	a.hwnd = hwnd
	a.taskbar = uint32(a.regMsg("TaskbarCreated"))
	a.makeSurface()

	work := a.workArea()
	a.model.SetWork(work)
	if a.cfg.Set {
		a.model.Pos = blob.Point{X: float64(a.cfg.X), Y: float64(a.cfg.Y)}
	} else {
		a.model.Pos = blob.Point{X: work.X + work.W - 200*a.cfg.Scale, Y: work.Y + work.H - 200*a.cfg.Scale}
	}
	a.moveWindow()
	a.step(0.016, a.cursorNow(), work)
	pShowWindow.Call(hwnd, swShowNoActivate)
	return nil
}

func (a *app) shutdown() {
	a.saveConfig()
	a.delTray()
	if a.memDC != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
		pDeleteObject.Call(a.dib)
		pDeleteDC.Call(a.memDC)
		a.memDC = 0
	}
	if a.hwnd != 0 {
		pDestroyWindow.Call(a.hwnd)
		a.hwnd = 0
	}
}

func (a *app) regMsg(s string) uintptr {
	r, _, _ := pRegisterWindowMsg.Call(uintptr(unsafe.Pointer(u16(s))))
	return r
}

func (a *app) resizeCanvas() {
	a.w = int(baseCanvas * a.cfg.Scale)
	a.h = a.w
	if a.w < 96 {
		a.w = 96
		a.h = 96
	}
	a.canvas = blob.NewCanvas(a.w, a.h, 2)
	a.model.R = baseRadius * a.cfg.Scale
}

func (a *app) makeSurface() {
	if a.memDC != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
		pDeleteObject.Call(a.dib)
		pDeleteDC.Call(a.memDC)
	}
	screen, _, _ := pGetDC.Call(0)
	a.memDC, _, _ = pCreateCompatibleDC.Call(screen)
	bi := bitmapInfoHeader{Size: 40, Width: int32(a.w), Height: -int32(a.h), Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	a.dib, _, _ = pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	pReleaseDC.Call(0, screen)
	a.oldBmp, _, _ = pSelectObject.Call(a.memDC, a.dib)
	n := a.w * a.h * 4
	a.bits = unsafe.Slice((*byte)(ptr), n)
	a.prev = make([]byte, n)
}

func (a *app) workArea() blob.Rect {
	var wa rect
	pSystemParametersInf.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	if wa.Right-wa.Left < 200 || wa.Bottom-wa.Top < 200 {
		return blob.Rect{X: 0, Y: 0, W: 1280, H: 720}
	}
	return blob.Rect{X: float64(wa.Left), Y: float64(wa.Top), W: float64(wa.Right - wa.Left), H: float64(wa.Bottom - wa.Top)}
}

func (a *app) cursorNow() blob.Point {
	var p point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return blob.Point{X: float64(p.X), Y: float64(p.Y)}
}

func (a *app) moveWindow() {
	x := int32(a.model.Pos.X) - int32(a.w)/2
	y := int32(a.model.Pos.Y) - int32(a.h)/2
	pSetWindowPos.Call(a.hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(a.w), uintptr(a.h), swpNoActivate)
}

func (a *app) step(dt float64, cur blob.Point, work blob.Rect) {
	in := blob.Input{Cursor: cur, Work: work, CanvasW: a.w, CanvasH: a.h, Dragging: a.pressed && a.dragged}
	a.model.Update(dt, in)
	a.moveWindow()
	a.draw()
	a.frames++
}

func (a *app) tick() {
	now := time.Now()
	dt := now.Sub(a.last).Seconds()
	a.last = now
	if a.paused {
		return
	}
	cur := a.cursorNow()
	if a.pressed {
		var p point
		pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
		if p.X-a.pressAt.X > 4 || p.X-a.pressAt.X < -4 || p.Y-a.pressAt.Y > 4 || p.Y-a.pressAt.Y < -4 {
			a.dragged = true
		}
		if st, _, _ := pGetAsyncKeyState.Call(0x01); st&0x8000 == 0 {
			a.pressed = false
			if a.dragged {
				a.dragged = false
				a.cfg.X, a.cfg.Y, a.cfg.Set = int32(a.model.Pos.X), int32(a.model.Pos.Y), true
				a.saveConfig()
			} else {
				a.model.Boop(a.w, a.h)
			}
		}
	}
	a.step(dt, cur, a.workArea())
	if now.Sub(a.lastTop) > 3*time.Second {
		a.lastTop = now
		pSetWindowPos.Call(a.hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate)
	}
}

func (a *app) draw() {
	a.canvas.Clear()
	blob.Draw(a.canvas, blob.Skins[a.model.Skin], a.model.Pose(), float64(a.w)/2, float64(a.h)/2, a.model.R)
	img := a.canvas.Downsample()
	px := img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		al := uint32(px[i+3])
		if al == 0 {
			a.bits[i], a.bits[i+1], a.bits[i+2], a.bits[i+3] = 0, 0, 0, 0
			continue
		}
		a.bits[i] = byte(uint32(px[i+2]) * al / 255)
		a.bits[i+1] = byte(uint32(px[i+1]) * al / 255)
		a.bits[i+2] = byte(uint32(px[i]) * al / 255)
		a.bits[i+3] = px[i+3]
	}
	if bytes.Equal(a.bits, a.prev) {
		return
	}
	copy(a.prev, a.bits)
	screen, _, _ := pGetDC.Call(0)
	sz := size{int32(a.w), int32(a.h)}
	src := point{}
	bf := blendFunction{BlendOp: acSrcOver, SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}
	pUpdateLayeredWindow.Call(a.hwnd, screen, 0, uintptr(unsafe.Pointer(&sz)), a.memDC,
		uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&bf)), ulwAlpha)
	pReleaseDC.Call(0, screen)
}

func wndProc(hwnd, m, wParam, lParam uintptr) uintptr {
	a := theApp
	if a != nil {
		switch uint32(m) {
		case wmTimer:
			a.tick()
			return 0
		case wmLButtonDown:
			pGetCursorPos.Call(uintptr(unsafe.Pointer(&a.pressAt)))
			a.pressed, a.dragged = true, false
			a.model.Grab(blob.Point{X: float64(a.pressAt.X), Y: float64(a.pressAt.Y)})
			return 0
		case wmLButtonUp:
			a.pressed = false
			a.dragged = false
			a.model.Release()
			return 0
		case wmRButtonUp:
			a.showMenu()
			return 0
		case wmCommand:
			a.command(int(wParam & 0xffff))
			return 0
		case trayMsg:
			switch uint32(lParam & 0xffff) {
			case wmLButtonUp:
				a.model.Boop(a.w, a.h)
			case wmRButtonUp:
				a.showMenu()
			}
			return 0
		case wmClose, wmEndSession:
			a.saveConfig()
			pDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			pPostQuitMessage.Call(0)
			return 0
		}
		if a.taskbar != 0 && uint32(m) == a.taskbar {
			a.addTray()
			return 0
		}
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wParam, lParam)
	return r
}

func (a *app) autorunOn() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

func (a *app) setAutorun(on bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if on {
		if exe, err := os.Executable(); err == nil {
			_ = k.SetStringValue(runValue, `"`+exe+`"`)
			_ = k.DeleteValue(oldRunValue)
		}
	} else {
		_ = k.DeleteValue(runValue)
		_ = k.DeleteValue(oldRunValue)
	}
}

func (a *app) showMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	skins, _, _ := pCreatePopupMenu.Call()
	sizeMenu, _, _ := pCreatePopupMenu.Call()
	add := func(m uintptr, flags uintptr, id uintptr, text string) {
		pAppendMenu.Call(m, flags, id, uintptr(unsafe.Pointer(u16(text))))
	}
	add(menu, mfString|mfGrayed, 0, "Squish "+a.version)
	add(menu, mfSeparator, 0, "")
	for i, s := range blob.Skins {
		f := uintptr(mfString)
		if i == a.model.Skin {
			f |= mfChecked
		}
		add(skins, f, uintptr(idSkinBase+i), s.Name)
	}
	add(menu, mfPopup, skins, "Squishy")
	for i, s := range sizes {
		f := uintptr(mfString)
		if s.Scale == a.cfg.Scale {
			f |= mfChecked
		}
		add(sizeMenu, f, uintptr(idSizeBase+i), s.Name)
	}
	add(menu, mfPopup, sizeMenu, "Size")
	f := uintptr(mfString)
	if a.paused {
		f |= mfChecked
	}
	add(menu, f, idPause, "Pause")
	add(menu, mfString, idReset, "Put it back in the corner")
	add(menu, mfSeparator, 0, "")
	f = mfString
	if a.autorunOn() {
		f |= mfChecked
	}
	add(menu, f, idAutorun, "Start with Windows")
	add(menu, mfString, idGitHub, "Squish on GitHub")
	add(menu, mfSeparator, 0, "")
	add(menu, mfString, idQuit, "Quit")

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(a.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	pPostMessage.Call(a.hwnd, 0, 0, 0)
	pDestroyMenu.Call(menu)
	if cmd != 0 {
		a.command(int(cmd))
	}
}

func (a *app) command(id int) {
	switch {
	case id == idPause:
		a.paused = !a.paused
	case id == idReset:
		work := a.workArea()
		a.model.Pos = blob.Point{X: work.X + work.W - 200*a.cfg.Scale, Y: work.Y + work.H - 200*a.cfg.Scale}
		a.model.Vel = blob.Point{}
		a.cfg.X, a.cfg.Y, a.cfg.Set = int32(a.model.Pos.X), int32(a.model.Pos.Y), true
		a.saveConfig()
	case id == idAutorun:
		a.setAutorun(!a.autorunOn())
	case id == idGitHub:
		pShellExecute.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(repoURL))), 0, 0, 1)
	case id == idQuit:
		pPostMessage.Call(a.hwnd, wmClose, 0, 0)
	case id >= idSkinBase && id < idSkinBase+len(blob.Skins):
		a.model.Skin = id - idSkinBase
		a.cfg.Skin = blob.Skins[a.model.Skin].Key
		a.saveConfig()
	case id >= idSizeBase && id < idSizeBase+len(sizes):
		a.setScale(sizes[id-idSizeBase].Scale)
	}
}

func (a *app) setScale(scale float64) {
	if scale == a.cfg.Scale {
		return
	}
	a.cfg.Scale = scale
	a.resizeCanvas()
	a.makeSurface()
	a.moveWindow()
	a.draw()
	a.saveConfig()
}

func (a *app) trayData() notifyIconData {
	nd := notifyIconData{Hwnd: a.hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip, CallbackMessage: trayMsg, Icon: a.icon}
	nd.Size = uint32(unsafe.Sizeof(nd))
	tip, _ := windows.UTF16FromString("Squish")
	copy(nd.Tip[:], tip)
	return nd
}

func (a *app) addTray() {
	if a.icon == 0 {
		a.icon = makeIcon(iconImage(32, blob.Skins[a.model.Skin]))
	}
	nd := a.trayData()
	pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&nd)))
}

func (a *app) delTray() {
	nd := a.trayData()
	pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nd)))
	if a.icon != 0 {
		pDestroyIcon.Call(a.icon)
		a.icon = 0
	}
}

func iconImage(px int, s blob.Skin) *image.NRGBA {
	c := blob.NewCanvas(px, px, 3)
	blob.Draw(c, s, blob.Pose{SquashX: 1, SquashY: 1}, float64(px)/2, float64(px)/2, float64(px)*0.42)
	return c.Downsample()
}

func makeIcon(img *image.NRGBA) uintptr {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	bi := bitmapInfoHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	var ptr unsafe.Pointer
	colr, _, _ := pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&ptr)), 0, 0)
	if colr == 0 {
		return 0
	}
	bits := unsafe.Slice((*byte)(ptr), w*h*4)
	px := img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		al := uint32(px[i+3])
		bits[i] = byte(uint32(px[i+2]) * al / 255)
		bits[i+1] = byte(uint32(px[i+1]) * al / 255)
		bits[i+2] = byte(uint32(px[i]) * al / 255)
		bits[i+3] = px[i+3]
	}
	mask, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	ii := iconInfo{FIcon: 1, MaskBmp: mask, Color: colr}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(colr)
	pDeleteObject.Call(mask)
	return icon
}

// migrateAutorun copies the startup entry of older versions (the old value
// name) to the new name once. It never overwrites the new value and leaves
// the old one in place; switching Start with Windows off or on removes it.
func migrateAutorun() {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	_, _ = migrate.CopyValueOnce(
		func(n string) (string, bool) { v, _, err := k.GetStringValue(n); return v, err == nil },
		func(n, v string) error { return k.SetStringValue(n, v) },
		oldRunValue, runValue)
}
