//go:build windows

package main

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	menuClassName = "YearProgressMenu"

	menuWidthDIP  = 176.0
	menuRowDIP    = 38.0
	menuPadDIP    = 6.0
	menuRadiusDIP = 12.0
	menuFontDIP   = 15.0
	menuGap       = 8
)

var (
	menuWndProcCallback uintptr
	menuClassRegistered bool
)

func menuEntries() []string {
	return []string{"显示窗口", "开机自启", "退出"}
}

func menuEntryID(index int32) int {
	switch index {
	case 0:
		return menuShow
	case 1:
		return menuAuto
	case 2:
		return menuQuit
	}
	return 0
}

func (a *App) showTrayMenu() {
	a.closeMenu()
	if isWindowVisible(a.hwnd) {
		showWindow(a.hwnd, swHide)
	}
	cx, cy := getCursorPos()

	scale := a.scale
	if scale <= 0 {
		scale = 1
	}
	width := int32(menuWidthDIP * scale)
	rowH := int32(menuRowDIP * scale)
	pad := int32(menuPadDIP * scale)
	height := pad*2 + rowH*3

	x := cx - width/2
	y := cy - height - menuGap
	work := workArea()
	if y < work.Top {
		y = cy + menuGap
	}
	x = clampInt32(x, work.Left, work.Right-width)
	y = clampInt32(y, work.Top, work.Bottom-height)

	inst := getModuleHandle()
	className := utf16Ptr(menuClassName)
	if className == nil {
		return
	}
	if !menuClassRegistered {
		menuWndProcCallback = syscall.NewCallback(menuWndProc)
		wc := wndClassEx{
			Size:      uint32(unsafe.Sizeof(wndClassEx{})),
			WndProc:   menuWndProcCallback,
			Instance:  windows.Handle(inst),
			ClassName: className,
		}
		registerWindowClass(&wc)
		menuClassRegistered = true
	}

	hwnd := createWindow(wsExLayered|wsExTool|wsExTopmost, wsPopup, className, utf16Ptr("菜单"), x, y, width, height, inst)
	if hwnd == 0 {
		return
	}
	a.menuHwnd = hwnd
	a.menuSel = -1
	a.menuPad = pad
	a.menuRowH = rowH
	a.redrawMenu()
	showWindow(hwnd, swShow)
	setForegroundWindow(hwnd)
	startTimer(hwnd, timerMenu, 100)
}

func (a *App) closeMenu() {
	if a.menuHwnd == 0 {
		return
	}
	hwnd := a.menuHwnd
	a.menuHwnd = 0
	a.menuSel = -1
	destroyWindow(hwnd)
}

func (a *App) menuRowAt(x, y int32) int32 {
	if a.menuHwnd == 0 || a.menuRowH <= 0 {
		return -1
	}
	row := (y - a.menuPad) / a.menuRowH
	if row < 0 || row > 2 {
		return -1
	}
	return row
}

func (a *App) redrawMenu() {
	if a.menuHwnd == 0 {
		return
	}
	rect, ok := getWindowRect(a.menuHwnd)
	if !ok {
		return
	}
	w := int32(rect.Right - rect.Left)
	h := int32(rect.Bottom - rect.Top)
	if w <= 0 || h <= 0 {
		return
	}
	scale := a.scale
	if scale <= 0 {
		scale = 1
	}

	var bmi bitmapInfo
	bmi.Header.Size = 40
	bmi.Header.Width = w
	bmi.Header.Height = -h
	bmi.Header.Planes = 1
	bmi.Header.BitCount = 32

	var bits uintptr
	screenDC := getDC(0)
	if screenDC == 0 {
		return
	}
	defer releaseDC(0, screenDC)

	memDC := createCompatibleDC(screenDC)
	if memDC == 0 {
		return
	}
	defer deleteDC(memDC)

	hbmp := createDIBSection(screenDC, &bmi, &bits)
	if hbmp == 0 || bits == 0 {
		return
	}
	defer deleteObject(hbmp)

	oldBmp := selectObject(memDC, hbmp)
	defer selectObject(memDC, oldBmp)

	var bmp uintptr
	if gdipCreateBitmapFromScan0(w, h, w*4, pixelFormat32bppPARGB, bits, &bmp) != 0 {
		return
	}
	defer gdipDisposeImage(bmp)

	var g uintptr
	if gdipGetImageGraphicsContext(bmp, &g) != 0 {
		return
	}
	defer gdipDeleteGraphics(g)

	gdipSetSmoothingMode(g, smoothingModeAntiAlias)
	gdipSetTextRenderingHint(g, textRenderingHintAntiAlias)

	radius := menuRadiusDIP * scale
	if bg := newSolidBrush(colorPanel); bg != 0 {
		fillRoundRect(g, bg, 0, 0, float64(w), float64(h), radius)
		gdipDeleteBrush(bg)
	}

	pad := float64(a.menuPad)
	rowH := float64(a.menuRowH)
	autoOn := isAutoStartEnabled()
	for i, label := range menuEntries() {
		rowY := pad + float64(i)*rowH
		if int32(i) == a.menuSel {
			if hl := newSolidBrush(colorInactive); hl != 0 {
				fillRoundRect(g, hl, pad, rowY+2, float64(w)-pad*2, rowH-4, radius-4*scale)
				gdipDeleteBrush(hl)
			}
		}
		text := label
		if i == 1 && autoOn {
			text = "✓  " + label
		}
		drawString(g, memDC, text, uiFontFamily, menuFontDIP*scale, 500, colorWhite, float32(pad), float32(rowY), float32(w)-float32(pad)*2, float32(rowH))
	}
	gdipFlush(g, 1)

	updateLayered(a.menuHwnd, screenDC, memDC, winPoint{X: rect.Left, Y: rect.Top}, winSize{CX: w, CY: h})
}

func menuWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	app := globalApp
	if app == nil {
		return defWindowProc(hwnd, msg, wparam, lparam)
	}

	switch uint32(msg) {
	case wmNCHitTest:
		return htClient

	case wmMouseMove:
		if app.menuHwnd == hwnd {
			x := int32(lparam & 0xFFFF)
			y := int32((lparam >> 16) & 0xFFFF)
			row := app.menuRowAt(x, y)
			if row != app.menuSel {
				app.menuSel = row
				app.redrawMenu()
			}
		}
		return 0

	case wmLButtonUp:
		if app.menuHwnd == hwnd {
			x := int32(lparam & 0xFFFF)
			y := int32((lparam >> 16) & 0xFFFF)
			row := app.menuRowAt(x, y)
			app.closeMenu()
			app.runMenuEntry(menuEntryID(row))
		}
		return 0

	case wmTimer:
		if app.menuHwnd == hwnd && wparam == timerMenu {
			app.menuTick()
		}
		return 0

	case wmActivate:
		return 0

	case wmKeyDown:
		if app.menuHwnd == hwnd && wparam == vkEscape {
			app.closeMenu()
		}
		return 0

	case wmDestroy:
		if app.menuHwnd == hwnd {
			app.menuHwnd = 0
			app.menuSel = -1
		}
		return 0
	}

	return defWindowProc(hwnd, msg, wparam, lparam)
}

func (a *App) menuTick() {
	if a.menuHwnd == 0 {
		return
	}
	r, ok := getWindowRect(a.menuHwnd)
	if !ok {
		a.closeMenu()
		return
	}
	cx, cy := getCursorPos()
	if pointInRect(cx, cy, r) {
		return
	}
	if keyDown(vkLButton) || keyDown(vkEscape) {
		a.closeMenu()
	}
}

func (a *App) runMenuEntry(id int) {
	switch id {
	case menuShow:
		a.showWindow()
	case menuAuto:
		_ = setAutoStart(!isAutoStartEnabled())
	case menuQuit:
		a.quitApp()
	}
}
