//go:build windows

package main

import (
	"fmt"
	"math"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	trayClassName = "YearProgressTray"
	trayUID       = 1

	hoverInterval  = 150
	hoverHideDelay = 300 * time.Millisecond

	workStartMinute = 8*60 + 30  // 08:30
	workEndMinute   = 17*60 + 30 // 17:30
	workDurationMin = workEndMinute - workStartMinute

	trayTickInterval = 1000 // 下班倒计时每秒刷新

	menuShow = 1
	menuAuto = 2
	menuQuit = 3
)

var trayWndProcCallback uintptr

func (a *App) startTray() {
	inst := getModuleHandle()
	className := utf16Ptr(trayClassName)
	if className == nil {
		return
	}

	trayWndProcCallback = syscall.NewCallback(trayWndProc)
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   trayWndProcCallback,
		Instance:  windows.Handle(inst),
		ClassName: className,
	}
	registerWindowClass(&wc)

	hwnd := createWindow(0, wsPopup, className, utf16Ptr("年度进度助手托盘"), 0, 0, 0, 0, inst)
	if hwnd == 0 {
		return
	}
	a.trayHwnd = hwnd
	a.refreshTray()
	startTimer(hwnd, timerHover, hoverInterval)
	startTimer(hwnd, timerTrayTick, trayTickInterval)
}

func (a *App) stopTray() {
	if a.trayHwnd != 0 {
		nid := a.trayNid()
		shellNotifyIcon(nimDelete, &nid)
		destroyWindow(a.trayHwnd)
		a.trayHwnd = 0
	}
	if a.trayIcon != 0 {
		destroyIcon(a.trayIcon)
		a.trayIcon = 0
	}
}

func trayWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	app := globalApp

	switch uint32(msg) {
	case wmTrayCallback:
		if app == nil {
			return 0
		}
		event := uint32(lparam & 0xFFFF)
		switch event {
		case wmLButtonUp, wmLButtonDblClk, ninSelect:
			app.closeMenu()
			app.toggleWindow()
		case wmRButtonUp, wmContextMenu:
			app.showTrayMenu()
		}
		return 0

	case wmTimer:
		if app != nil {
			if wparam == timerHover {
				app.hoverTick()
			} else if wparam == timerTrayTick {
				app.refreshTray()
			}
		}
		return 0

	case wmDestroy:
		return 0
	}

	return defWindowProc(hwnd, msg, wparam, lparam)
}

func (a *App) trayNid() notifyIconData {
	nid := notifyIconData{}
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = windows.Handle(a.trayHwnd)
	nid.UID = trayUID
	nid.UCallbackMessage = wmTrayCallback
	return nid
}

func (a *App) refreshTray() {
	if a.trayHwnd == 0 {
		return
	}
	now := time.Now()
	iconKey := fmt.Sprintf("%d-%02d-%02d%02d", now.Year(), int(now.Month()), now.Day(), now.Hour()*60+now.Minute())
	needIcon := a.trayIcon == 0 || iconKey != a.lastTrayKey
	if !needIcon {
		return
	}

	hicon := buildTrayIcon()
	if hicon == 0 {
		return
	}

	nid := a.trayNid()
	nid.UFlags = nifIcon
	nid.HIcon = windows.Handle(hicon)

	if a.trayIcon == 0 {
		nid.UFlags |= nifMessage
		if !shellNotifyIcon(nimAdd, &nid) {
			destroyIcon(hicon)
			return
		}
		nid.UVersion = 4
		shellNotifyIcon(nimSetVersion, &nid)
	} else {
		shellNotifyIcon(nimModify, &nid)
		destroyIcon(a.trayIcon)
	}

	a.trayIcon = hicon
	a.lastTrayKey = iconKey
}

func (a *App) trayIconRect() (windows.Rect, bool) {
	if a.trayHwnd == 0 {
		return windows.Rect{}, false
	}
	id := notifyIconIdentifier{}
	id.CbSize = uint32(unsafe.Sizeof(id))
	id.HWnd = windows.Handle(a.trayHwnd)
	id.UID = trayUID
	return shellNotifyIconRect(&id)
}

func (a *App) hoverTick() {
	if a.hwnd == 0 || a.trayHwnd == 0 || a.isQuitting() || a.menuHwnd != 0 {
		return
	}

	cx, cy := getCursorPos()

	inIcon := false
	if r, ok := a.trayIconRect(); ok {
		if !taskbarButtonAt((r.Left+r.Right)/2, (r.Top+r.Bottom)/2) {
			inIcon = pointInRect(cx, cy, r)
		}
	}

	visible := isWindowVisible(a.hwnd)
	inWin := false
	if visible {
		if r, ok := getWindowRect(a.hwnd); ok {
			inWin = pointInRect(cx, cy, r)
		}
	}

	a.mu.Lock()
	if inIcon {
		wasHover := a.hoverIn
		a.hoverIn = true
		a.hoverHideAt = time.Time{}
		a.mu.Unlock()
		if !wasHover && !visible {
			a.showNearTray()
		}
		return
	}
	a.hoverIn = false
	hideAt := a.hoverHideAt
	if inWin {
		a.hoverHideAt = time.Time{}
	}
	a.mu.Unlock()

	if inWin || !visible {
		return
	}

	if hideAt.IsZero() {
		a.mu.Lock()
		a.hoverHideAt = time.Now().Add(hoverHideDelay)
		a.mu.Unlock()
		return
	}

	if time.Now().After(hideAt) {
		a.mu.Lock()
		a.hoverHideAt = time.Time{}
		a.mu.Unlock()
		showWindow(a.hwnd, swHide)
	}
}

func (a *App) cursorOnSelf() bool {
	cx, cy := getCursorPos()
	if r, ok := a.trayIconRect(); ok {
		if !taskbarButtonAt((r.Left+r.Right)/2, (r.Top+r.Bottom)/2) && pointInRect(cx, cy, r) {
			return true
		}
	}
	if a.hwnd != 0 {
		if r, ok := getWindowRect(a.hwnd); ok && pointInRect(cx, cy, r) {
			return true
		}
	}
	return false
}

func (a *App) showNearTray() {
	if a.hwnd == 0 {
		return
	}
	r, ok := a.trayIconRect()
	if !ok {
		a.showWindow()
		return
	}

	w, h := a.windowSize()
	cx := (r.Left + r.Right) / 2
	x := cx - w/2
	y := r.Top - h - 8

	work := workArea()
	if y < work.Top {
		y = r.Bottom + 8
	}
	x = clampInt32(x, work.Left, work.Right-w)
	y = clampInt32(y, work.Top, work.Bottom-h)

	setWindowPos(a.hwnd, x, y, w, h, swpNoActivate)
	a.showWindow()
}

func buildTrayIcon() uintptr {
	const size = 32

	var bmi bitmapInfo
	bmi.Header.Size = 40
	bmi.Header.Width = size
	bmi.Header.Height = -size
	bmi.Header.Planes = 1
	bmi.Header.BitCount = 32

	screenDC := getDC(0)
	if screenDC == 0 {
		return 0
	}
	defer releaseDC(0, screenDC)

	var bits uintptr
	hbmp := createDIBSection(screenDC, &bmi, &bits)
	if hbmp == 0 {
		return 0
	}
	defer deleteObject(hbmp)

	var bmp, g uintptr
	if gdipCreateBitmapFromScan0(size, size, size*4, pixelFormat32bppPARGB, bits, &bmp) != 0 {
		return 0
	}
	defer gdipDisposeImage(bmp)

	if gdipGetImageGraphicsContext(bmp, &g) != 0 {
		return 0
	}
	defer gdipDeleteGraphics(g)

	gdipSetSmoothingMode(g, smoothingModeAntiAlias)
	gdipSetSmoothingMode(g, smoothingModeAntiAlias)

	if bg := newSolidBrush(colorPanel); bg != 0 {
		fillRoundRect(g, bg, 0, 0, size, size, 7)
		gdipDeleteBrush(bg)
	}

	now := time.Now()
	workMin := now.Hour()*60 + now.Minute()
	var pct float64
	switch {
	case workMin <= workStartMinute:
		pct = 0
	case workMin >= workEndMinute:
		pct = 1
	default:
		pct = float64(workMin-workStartMinute) / float64(workDurationMin)
	}

	const (
		ringInset  = 3.0
		ringRadius = 5.5
		ringHalf   = 2.5
	)
	rx := ringInset
	ry := ringInset
	rw := float64(size) - ringInset*2
	rh := float64(size) - ringInset*2

	outer, inner := roundedSquareBand(rx, ry, rw, rh, ringRadius, 1.0, ringHalf, 96)
	if outer != nil {
		fillBand(g, colorInactive, outer, inner)
	}

// 橙色表示未用时间（剩余），随时间流逝逐步缩短
	if rem := 1 - pct; rem > 0.001 {
		outer2, inner2 := roundedSquareBand(rx, ry, rw, rh, ringRadius, rem, ringHalf, 96)
		if outer2 != nil {
			fillBand(g, colorOrange, outer2, inner2)
		}
	}

	gdipFlush(g, 1)

	var hicon uintptr
	if gdipCreateHICONFromBitmap(bmp, &hicon) != 0 {
		return 0
	}
	return hicon
}

type outlineSeg struct {
	kind   byte
	x0, y0 float64
	x1, y1 float64
	cx, cy float64
	a0, a1 float64
}

func squareOutlineSegs(x, y, w, h, r float64) []outlineSeg {
	return []outlineSeg{
		{'l', x + w/2, y, x + w - r, y, 0, 0, 0, 0},
		{'a', 0, 0, 0, 0, x + w - r, y + r, math.Pi * 1.5, math.Pi * 2},
		{'l', x + w, y + r, x + w, y + h - r, 0, 0, 0, 0},
		{'a', 0, 0, 0, 0, x + w - r, y + h - r, 0, math.Pi / 2},
		{'l', x + w - r, y + h, x + r, y + h, 0, 0, 0, 0},
		{'a', 0, 0, 0, 0, x + r, y + h - r, math.Pi / 2, math.Pi},
		{'l', x, y + h - r, x, y + r, 0, 0, 0, 0},
		{'a', 0, 0, 0, 0, x + r, y + r, math.Pi, math.Pi * 1.5},
		{'l', x + r, y, x + w/2, y, 0, 0, 0, 0},
	}
}

func roundedSquareBand(x, y, w, h, r, frac, halfWidth float64, n int) (outer, inner []pointI) {
	if r <= 0 || w <= 2*r || h <= 2*r || frac <= 0 || n < 3 {
		return nil, nil
	}
	segs := squareOutlineSegs(x, y, w, h, r)
	lengths := make([]float64, len(segs))
	per := 0.0
	for i := range segs {
		s := &segs[i]
		if s.kind == 'l' {
			lengths[i] = math.Hypot(s.x1-s.x0, s.y1-s.y0)
		} else {
			lengths[i] = (s.a1 - s.a0) * r
		}
		per += lengths[i]
	}

	pointAt := func(t float64) pointI {
		cum := 0.0
		for i := range segs {
			if t <= cum+lengths[i] || i == len(segs)-1 {
				s := &segs[i]
				u := 0.0
				if lengths[i] > 0 {
					u = (t - cum) / lengths[i]
				}
				if u < 0 {
					u = 0
				}
				if u > 1 {
					u = 1
				}
				if s.kind == 'l' {
					return pointI{
						X: int32(math.Round(s.x0 + (s.x1-s.x0)*u)),
						Y: int32(math.Round(s.y0 + (s.y1-s.y0)*u)),
					}
				}
				theta := s.a0 + (s.a1-s.a0)*u
				return pointI{
					X: int32(math.Round(s.cx + r*math.Cos(theta))),
					Y: int32(math.Round(s.cy + r*math.Sin(theta))),
				}
			}
			cum += lengths[i]
		}
		return pointI{}
	}

	mid := make([]pointI, n)
	target := frac * per
	for i := 0; i < n; i++ {
		mid[i] = pointAt(target * float64(i) / float64(n-1))
	}

	outer = make([]pointI, n)
	inner = make([]pointI, n)
	for i := 0; i < n; i++ {
		var a, b int
		switch {
		case i == 0:
			a, b = 0, 1
		case i == n-1:
			a, b = n-2, n-1
		default:
			a, b = i-1, i+1
		}
		dx := float64(mid[b].X - mid[a].X)
		dy := float64(mid[b].Y - mid[a].Y)
		ln := math.Hypot(dx, dy)
		if ln == 0 {
			dx, dy, ln = 1, 0, 1
		}
		nx, ny := dy/ln, -dx/ln
		outer[i] = pointI{
			X: int32(math.Round(float64(mid[i].X) + nx*halfWidth)),
			Y: int32(math.Round(float64(mid[i].Y) + ny*halfWidth)),
		}
		inner[i] = pointI{
			X: int32(math.Round(float64(mid[i].X) - nx*halfWidth)),
			Y: int32(math.Round(float64(mid[i].Y) - ny*halfWidth)),
		}
	}
	return outer, inner
}

func fillBand(g uintptr, argb uint32, outer, inner []pointI) {
	if len(outer) < 3 || len(inner) < 3 || len(outer) != len(inner) {
		return
	}
	pts := make([]pointI, 0, len(outer)+len(inner))
	pts = append(pts, outer...)
	for i := len(inner) - 1; i >= 0; i-- {
		pts = append(pts, inner[i])
	}

	var path uintptr
	if gdipCreatePath(0, &path) != 0 {
		return
	}
	defer gdipDeletePath(path)

	if gdipAddPathPolygonI(path, &pts[0], int32(len(pts))) != 0 {
		return
	}

	brush := newSolidBrush(argb)
	if brush == 0 {
		return
	}
	defer gdipDeleteBrush(brush)
	gdipFillPath(g, brush, path)
}
