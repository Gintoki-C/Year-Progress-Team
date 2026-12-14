//go:build windows

package main

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wsPopup     = 0x80000000
	wsExLayered = 0x00080000
	wsExTool    = 0x00000080
	wsExTopmost = 0x00000008

	csHRedraw = 0x0002
	csVRedraw = 0x0001
	idcArrow  = 32512

	swHide = 0
	swShow = 5

	hwndTopmost   = ^uintptr(0)
	swpNoActivate = 0x0010
	swpNoMove     = 0x0002
	swpNoSize     = 0x0001

	wmActivate   = 0x0006
	wmDestroy    = 0x0002
	wmEraseBkgnd = 0x0014
	wmPaint      = 0x000F
	wmTimer      = 0x0113
	wmNCHitTest  = 0x0084
	wmMouseWheel = 0x020A
	wmMouseMove  = 0x0200
	wmKeyDown    = 0x0100
	wmDPICHanged = 0x02E0
	wmQuit       = 0x0012

	waInactive = 0
	htCaption  = 2
	htClient   = 1
	vkEscape   = 0x1B
	vkLButton  = 0x01

	spiGetWorkArea = 0x0030
	ulwAlpha       = 0x00000002
	dibRGBColors   = 0

	loGPixelsX = 88

	timerHide     = 1
	timerRefresh  = 2
	timerHover    = 3
	timerMenu     = 4
	timerTrayTick = 5

	wmAppToggle = 0x8000 + 1
	wmAppShow   = 0x8000 + 2
	wmAppQuit   = 0x8000 + 3

	wmTrayCallback = 0x8000 + 100

	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmContextMenu   = 0x007B
	ninSelect       = 0x0400

	nifMessage = 0x01
	nifIcon    = 0x02
	nifTip     = 0x04
	nifShowTip = 0x80

	nimAdd        = 0
	nimModify     = 1
	nimDelete     = 2
	nimSetVersion = 4

	wmSettingChange = 0x001A
	smtoAbortIfHung = 0x0002
	hwndBroadcast   = 0xFFFF

	errAlreadyExists = windows.ERROR_ALREADY_EXISTS
)

type winPoint struct {
	X int32
	Y int32
}

type winSize struct {
	CX int32
	CY int32
}

type blendFunction struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
}

type notifyIconData struct {
	CbSize           uint32
	HWnd             windows.Handle
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            windows.Handle
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     windows.Handle
}

type notifyIconIdentifier struct {
	CbSize   uint32
	HWnd     windows.Handle
	UID      uint32
	GuidItem windows.GUID
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	procRegisterClassExW              = user32.NewProc("RegisterClassExW")
	procCreateWindowExW               = user32.NewProc("CreateWindowExW")
	procDefWindowProcW                = user32.NewProc("DefWindowProcW")
	procDestroyWindow                 = user32.NewProc("DestroyWindow")
	procShowWindow                    = user32.NewProc("ShowWindow")
	procIsWindowVisible               = user32.NewProc("IsWindowVisible")
	procSetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	procGetForegroundWindow           = user32.NewProc("GetForegroundWindow")
	procGetCursorPos                  = user32.NewProc("GetCursorPos")
	procGetWindowRect                 = user32.NewProc("GetWindowRect")
	procSetWindowPos                  = user32.NewProc("SetWindowPos")
	procSetTimer                      = user32.NewProc("SetTimer")
	procKillTimer                     = user32.NewProc("KillTimer")
	procGetMessageW                   = user32.NewProc("GetMessageW")
	procTranslateMessage              = user32.NewProc("TranslateMessage")
	procDispatchMessageW              = user32.NewProc("DispatchMessageW")
	procPostQuitMessage               = user32.NewProc("PostQuitMessage")
	procPostMessageW                  = user32.NewProc("PostMessageW")
	procGetDC                         = user32.NewProc("GetDC")
	procReleaseDC                     = user32.NewProc("ReleaseDC")
	procUpdateLayeredWindow           = user32.NewProc("UpdateLayeredWindow")
	procLoadCursorW                   = user32.NewProc("LoadCursorW")
	procEnumWindows                   = user32.NewProc("EnumWindows")
	procGetClassNameW                 = user32.NewProc("GetClassNameW")
	procSystemParametersInfoW         = user32.NewProc("SystemParametersInfoW")
	procGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	procMessageBoxW                   = user32.NewProc("MessageBoxW")
	procDestroyIcon                   = user32.NewProc("DestroyIcon")
	procWindowFromPoint               = user32.NewProc("WindowFromPoint")
	procSendMessageTimeoutW           = user32.NewProc("SendMessageTimeoutW")
	procGetAsyncKeyState              = user32.NewProc("GetAsyncKeyState")

	procShellNotifyIconW       = shell32.NewProc("Shell_NotifyIconW")
	procShellNotifyIconGetRect = shell32.NewProc("Shell_NotifyIconGetRect")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procGetDeviceCaps      = gdi32.NewProc("GetDeviceCaps")
)

func utf16Ptr(s string) *uint16 {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return nil
	}
	return p
}

func showFatal(msg string) {
	text := utf16Ptr(msg)
	caption := utf16Ptr("年度进度助手")
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(caption)), 0x10)
}

func setDPIAwareness() {
	const perMonitorAwareV2 = ^uintptr(3)
	if r, _, _ := procSetProcessDpiAwarenessContext.Call(perMonitorAwareV2); r != 0 {
		return
	}
	procSetProcessDPIAware.Call()
}

func screenScale() float64 {
	dc, _, _ := procGetDC.Call(0)
	if dc == 0 {
		return 1
	}
	defer procReleaseDC.Call(0, dc)
	dpi, _, _ := procGetDeviceCaps.Call(dc, loGPixelsX)
	if dpi == 0 {
		return 1
	}
	return float64(dpi) / 96.0
}

func dpiScale(hwnd uintptr) float64 {
	dpi, _, _ := procGetDpiForWindow.Call(hwnd)
	if dpi == 0 {
		return 1
	}
	return float64(dpi) / 96.0
}

func getModuleHandle() uintptr {
	h, _, _ := procGetModuleHandleW.Call(0)
	return h
}

func loadArrowCursor() uintptr {
	h, _, _ := procLoadCursorW.Call(0, idcArrow)
	return h
}

func registerWindowClass(wc *wndClassEx) uintptr {
	r, _, _ := procRegisterClassExW.Call(uintptr(unsafe.Pointer(wc)))
	return r
}

func createWindow(exStyle, style uintptr, class, title *uint16, x, y, w, h int32, inst uintptr) uintptr {
	r, _, _ := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(class)),
		uintptr(unsafe.Pointer(title)),
		style,
		uintptr(uint32(x)),
		uintptr(uint32(y)),
		uintptr(uint32(w)),
		uintptr(uint32(h)),
		0, 0, inst, 0,
	)
	return r
}

func defWindowProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
	return r
}

func showWindow(hwnd uintptr, cmd int32) {
	procShowWindow.Call(hwnd, uintptr(cmd))
}

func isWindowVisible(hwnd uintptr) bool {
	r, _, _ := procIsWindowVisible.Call(hwnd)
	return r != 0
}

func setForegroundWindow(hwnd uintptr) {
	procSetForegroundWindow.Call(hwnd)
}

func getForegroundWindow() uintptr {
	r, _, _ := procGetForegroundWindow.Call()
	return r
}

func keyDown(vk int) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return int16(r) < 0
}

func getCursorPos() (int32, int32) {
	var pt winPoint
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt.X, pt.Y
}

func getWindowRect(hwnd uintptr) (windows.Rect, bool) {
	var rect windows.Rect
	ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	return rect, ok != 0
}

func setWindowPos(hwnd uintptr, x, y, w, h int32, flags uintptr) {
	procSetWindowPos.Call(
		hwnd,
		hwndTopmost,
		uintptr(uint32(x)),
		uintptr(uint32(y)),
		uintptr(uint32(w)),
		uintptr(uint32(h)),
		flags,
	)
}

func startTimer(hwnd uintptr, id uintptr, ms uint32) {
	procSetTimer.Call(hwnd, id, uintptr(ms), 0)
}

func stopTimer(hwnd uintptr, id uintptr) {
	procKillTimer.Call(hwnd, id)
}

func getMessage(m *winMsg) int32 {
	r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(m)), 0, 0, 0)
	return int32(r)
}

func translateMessage(m *winMsg) {
	procTranslateMessage.Call(uintptr(unsafe.Pointer(m)))
}

func dispatchMessage(m *winMsg) {
	procDispatchMessageW.Call(uintptr(unsafe.Pointer(m)))
}

func postQuitMessage(code int32) {
	procPostQuitMessage.Call(uintptr(uint32(code)))
}

func postMessage(hwnd uintptr, msg uint32, wparam, lparam uintptr) {
	procPostMessageW.Call(hwnd, uintptr(msg), wparam, lparam)
}

func destroyWindow(hwnd uintptr) {
	procDestroyWindow.Call(hwnd)
}

func getDC(hwnd uintptr) uintptr {
	r, _, _ := procGetDC.Call(hwnd)
	return r
}

func releaseDC(hwnd, dc uintptr) {
	procReleaseDC.Call(hwnd, dc)
}

func findWindow(class string) uintptr {
	var found uintptr
	cb := syscall.NewCallback(func(hwnd, lparam uintptr) uintptr {
		var buf [256]uint16
		n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n > 0 && windows.UTF16ToString(buf[:n]) == class {
			found = hwnd
			return 0
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return found
}

func workArea() windows.Rect {
	var rect windows.Rect
	procSystemParametersInfoW.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&rect)), 0)
	if rect.Right == 0 || rect.Bottom == 0 {
		rect.Right = 1920
		rect.Bottom = 1080
	}
	return rect
}

func createCompatibleDC(dc uintptr) uintptr {
	r, _, _ := procCreateCompatibleDC.Call(dc)
	return r
}

func createDIBSection(dc uintptr, bmi *bitmapInfo, bits *uintptr) uintptr {
	r, _, _ := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(bmi)), dibRGBColors, uintptr(unsafe.Pointer(bits)), 0, 0)
	return r
}

func selectObject(dc, obj uintptr) uintptr {
	r, _, _ := procSelectObject.Call(dc, obj)
	return r
}

func deleteObject(obj uintptr) {
	procDeleteObject.Call(obj)
}

func deleteDC(dc uintptr) {
	procDeleteDC.Call(dc)
}

func updateLayered(hwnd, screenDC, memDC uintptr, ptDst winPoint, size winSize) bool {
	ptSrc := winPoint{}
	blend := blendFunction{BlendOp: 0, BlendFlags: 0, SourceConstantAlpha: 255, AlphaFormat: 1}
	r, _, _ := procUpdateLayeredWindow.Call(
		hwnd,
		screenDC,
		uintptr(unsafe.Pointer(&ptDst)),
		uintptr(unsafe.Pointer(&size)),
		memDC,
		uintptr(unsafe.Pointer(&ptSrc)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ulwAlpha,
	)
	return r != 0
}

func clampInt32(v, min, max int32) int32 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func pointInRect(x, y int32, r windows.Rect) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

func windowClassName(hwnd uintptr) string {
	var buf [64]uint16
	n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func taskbarButtonAt(x, y int32) bool {
	pt := uintptr(uint32(x)) | uintptr(uint32(y))<<32
	h, _, _ := procWindowFromPoint.Call(pt)
	if h == 0 {
		return false
	}
	return windowClassName(h) == "Button"
}

func shellNotifyIcon(msg uint32, data *notifyIconData) bool {
	r, _, _ := procShellNotifyIconW.Call(uintptr(msg), uintptr(unsafe.Pointer(data)))
	return r != 0
}

func shellNotifyIconRect(id *notifyIconIdentifier) (windows.Rect, bool) {
	var r windows.Rect
	hr, _, _ := procShellNotifyIconGetRect.Call(uintptr(unsafe.Pointer(id)), uintptr(unsafe.Pointer(&r)))
	return r, int32(hr) == 0
}

func destroyIcon(h uintptr) {
	procDestroyIcon.Call(h)
}
