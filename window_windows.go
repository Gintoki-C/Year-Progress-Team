//go:build windows

package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var wndProcCallback uintptr

func (a *App) createWindow() error {
	inst := getModuleHandle()
	className := utf16Ptr(nativeWindowClass)
	title := utf16Ptr("年度进度助手")
	if className == nil || title == nil {
		return fmt.Errorf("窗口类名转换失败")
	}

	wndProcCallback = syscall.NewCallback(wndProc)

	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		Style:     csHRedraw | csVRedraw,
		WndProc:   wndProcCallback,
		Instance:  windows.Handle(inst),
		Cursor:    windows.Handle(loadArrowCursor()),
		ClassName: className,
	}
	registerWindowClass(&wc)

	w, h := a.windowSize()
	work := workArea()
	margin := scaledDIP(30, a.scale)
	x := work.Right - w - margin
	y := work.Bottom - h - margin

	hwnd := createWindow(wsExLayered|wsExTool|wsExTopmost, wsPopup, className, title, x, y, w, h, inst)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW 失败（错误码 %v）", windows.GetLastError())
	}

	a.hwnd = hwnd
	a.redraw()
	showWindow(hwnd, swShow)
	setForegroundWindow(hwnd)
	startTimer(hwnd, timerRefresh, 30000)
	return nil
}

func (a *App) runMessageLoop() {
	var m winMsg
	for {
		ret := getMessage(&m)
		if ret <= 0 {
			return
		}
		translateMessage(&m)
		dispatchMessage(&m)
	}
}

func wndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	app := globalApp

	switch uint32(msg) {
	case wmNCHitTest:
		return htCaption

	case wmMouseWheel:
		if app != nil {
			delta := int16((wparam >> 16) & 0xFFFF)
			app.cycleView(delta < 0)
		}
		return 0

	case wmActivate:
		if app == nil {
			return 0
		}
		if uint16(wparam&0xFFFF) == waInactive {
			if !app.isQuitting() {
				startTimer(hwnd, timerHide, 300)
			}
			return 0
		}
		stopTimer(hwnd, timerHide)
		return 0

	case wmTimer:
		switch wparam {
		case timerHide:
			stopTimer(hwnd, timerHide)
			if app != nil && !app.isQuitting() && getForegroundWindow() != hwnd && !app.cursorOnSelf() {
				showWindow(hwnd, swHide)
			}
		case timerRefresh:
			if app != nil {
				if isWindowVisible(hwnd) {
					app.redraw()
				}
				app.refreshTray()
			}
		}
		return 0

	case wmEraseBkgnd:
		return 1

	case wmDPICHanged:
		if app != nil {
			app.mu.Lock()
			app.scale = dpiScale(hwnd)
			app.mu.Unlock()
			if lparam != 0 {
				r := (*windows.Rect)(unsafe.Pointer(lparam))
				setWindowPos(hwnd, r.Left, r.Top, r.Right-r.Left, r.Bottom-r.Top, swpNoActivate)
			}
			app.redraw()
		}
		return 0

	case wmAppToggle:
		if app != nil {
			app.toggleWindow()
		}
		return 0

	case wmAppShow:
		if app != nil {
			app.showWindow()
		}
		return 0

	case wmAppQuit:
		if app != nil {
			app.quitApp()
		}
		return 0

	case wmDestroy:
		postQuitMessage(0)
		return 0
	}

	return defWindowProc(hwnd, msg, wparam, lparam)
}

func (a *App) isQuitting() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.quitting
}

func (a *App) showWindow() {
	if a.isQuitting() || a.hwnd == 0 {
		return
	}
	stopTimer(a.hwnd, timerHide)
	a.redraw()
	showWindow(a.hwnd, swShow)
	setForegroundWindow(a.hwnd)
}

func (a *App) hideWindow() {
	if a.hwnd == 0 {
		return
	}
	if getForegroundWindow() == a.hwnd {
		return
	}
	showWindow(a.hwnd, swHide)
}

func (a *App) toggleWindow() {
	if a.hwnd == 0 {
		return
	}
	if isWindowVisible(a.hwnd) {
		showWindow(a.hwnd, swHide)
		return
	}
	a.showWindow()
}

func (a *App) cycleView(down bool) {
	a.mu.Lock()
	if !a.lastWheel.IsZero() && time.Since(a.lastWheel) < 350*time.Millisecond {
		a.mu.Unlock()
		return
	}
	a.lastWheel = time.Now()
	if down {
		a.mode = (a.mode + 1) % 3
	} else {
		a.mode = (a.mode + 2) % 3
	}
	a.mu.Unlock()

	a.applyViewSize()
	a.redraw()
}

func (a *App) applyViewSize() {
	if a.hwnd == 0 {
		return
	}
	rect, ok := getWindowRect(a.hwnd)
	if !ok {
		return
	}
	w, h := a.windowSize()
	x := rect.Right - w
	y := rect.Bottom - h
	setWindowPos(a.hwnd, x, y, w, h, swpNoActivate)
}

func (a *App) quitApp() {
	a.mu.Lock()
	if a.quitting {
		a.mu.Unlock()
		return
	}
	a.quitting = true
	hwnd := a.hwnd
	a.mu.Unlock()

	a.stopTray()
	if hwnd != 0 {
		stopTimer(hwnd, timerRefresh)
		destroyWindow(hwnd)
	}
}

func focusExistingInstance() {
	hwnd := findWindow(nativeWindowClass)
	if hwnd == 0 {
		return
	}
	showWindow(hwnd, swShow)
	setForegroundWindow(hwnd)
}
