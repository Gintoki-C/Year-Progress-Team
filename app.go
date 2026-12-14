//go:build windows

package main

import (
	"fmt"
	"math"
	"sync"
	"time"
)

type viewMode int

const (
	viewYear viewMode = iota
	viewMonth
	viewWeek
)

const nativeWindowClass = "YearProgressNative"

const (
	windowWidthDIP    = 280.0
	panelMinHeightDIP = 320.0
	panelRadiusDIP    = 28.0
	paddingDIP        = 24.0
	dotSizeDIP        = 12.0
	dotGapDIP         = 6.0
	percentSizeDIP    = 28.0
	daysSizeDIP       = 14.0
	yearSizeDIP       = 12.0
	percentLineDIP    = 34.0
	daysLineDIP       = 18.0
	yearLineDIP       = 16.0
	textBlockGapDIP   = 8.0
	textLineGapDIP    = 4.0
)

const (
	colorPanel    uint32 = 0xFF1C1C1E
	colorWhite    uint32 = 0xFFFFFFFF
	colorOrange   uint32 = 0xFFFF9500
	colorDays     uint32 = 0xFF8E8E93
	colorYear     uint32 = 0xFF636366
	colorInactive uint32 = 0xFF3A3A3C
)

type App struct {
	mu sync.Mutex

	hwnd  uintptr
	mode  viewMode
	scale float64

	lastWheel time.Time
	quitting  bool

	gdipToken uintptr

	trayHwnd     uintptr
	trayIcon     uintptr
	hoverIn      bool
	hoverHideAt  time.Time
	lastTrayKey string

	menuHwnd uintptr
	menuSel  int32
	menuPad  int32
	menuRowH int32
}

var globalApp *App

func NewApp() *App {
	return &App{scale: screenScale()}
}

func (a *App) initGDIPlus() error {
	var token uintptr
	input := gdiplusStartupInput{GdiplusVersion: 1}
	if status := gdiplusStartup(&token, &input, 0); status != 0 {
		return fmt.Errorf("GdiplusStartup 返回 %d", status)
	}
	a.gdipToken = token
	return nil
}

func (a *App) shutdownGDIPlus() {
	if a.gdipToken != 0 {
		gdiplusShutdown(a.gdipToken)
		a.gdipToken = 0
	}
}

func (a *App) stats(now time.Time) (pct, left, totalDots, completed int, unitText string) {
	year, month, day := now.Date()

	var total, current int
	switch a.mode {
	case viewYear:
		total = 365
		if isLeapYear(year) {
			total = 366
		}
		current = now.YearDay()
		unitText = fmt.Sprintf("%d 年", year)
		totalDots = 364
	case viewMonth:
		total = daysInMonth(year, month)
		current = day
		unitText = fmt.Sprintf("%d 年 %d 月", year, int(month))
		totalDots = 35
	case viewWeek:
		total = 7
		current = int(now.Weekday())
		if current == 0 {
			current = 7
		}
		_, week := now.ISOWeek()
		unitText = fmt.Sprintf("%d 年 第%d周", year, week)
		totalDots = 7
	}

	pct = int(math.Round(float64(current) / float64(total) * 100))
	left = total - current
	completed = int(float64(current) / float64(total) * float64(totalDots))
	if completed > totalDots {
		completed = totalDots
	}
	return
}

func isLeapYear(year int) bool {
	return (year%4 == 0 && year%100 != 0) || year%400 == 0
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
}

func (a *App) gridDims() (cols, rows int) {
	switch a.mode {
	case viewYear:
		return 13, 28
	case viewMonth:
		return 7, 5
	default:
		return 7, 1
	}
}

func (a *App) viewHeightDIP() float64 {
	switch a.mode {
	case viewMonth:
		return 540
	case viewWeek:
		return 420
	default:
		return 740
	}
}

func (a *App) panelHeightDIP() float64 {
	_, rows := a.gridDims()
	gridHeight := float64(rows)*dotSizeDIP + float64(rows-1)*dotGapDIP
	height := gridHeight + paddingDIP*2 + paddingDIP +
		percentLineDIP + textBlockGapDIP + daysLineDIP + textLineGapDIP + yearLineDIP
	if height < panelMinHeightDIP {
		height = panelMinHeightDIP
	}
	return height
}

func (a *App) windowSize() (int32, int32) {
	w := int32(math.Round(windowWidthDIP * a.scale))
	h := int32(math.Round(a.viewHeightDIP() * a.scale))
	return w, h
}

func scaledDIP(v float64, scale float64) int32 {
	return int32(math.Round(v * scale))
}
