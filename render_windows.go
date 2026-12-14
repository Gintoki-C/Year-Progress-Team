//go:build windows

package main

import (
	"fmt"
	"time"
)

const uiFontFamily = "Microsoft YaHei UI"

func nowLocal() time.Time {
	return time.Now()
}

func (a *App) redraw() {
	if a.hwnd == 0 {
		return
	}
	rect, ok := getWindowRect(a.hwnd)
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
	bmi.Header.Compression = 0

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

	a.drawUI(g, memDC, w, h, scale)
	gdipFlush(g, 1)

	updateLayered(a.hwnd, screenDC, memDC, winPoint{X: rect.Left, Y: rect.Top}, winSize{CX: w, CY: h})
}

func (a *App) drawUI(g, hdc uintptr, w, h int32, scale float64) {
	panelW := scaledDIP(windowWidthDIP, scale)
	panelH := scaledDIP(a.panelHeightDIP(), scale)
	if panelW > w {
		panelW = w
	}
	if panelH > h {
		panelH = h
	}
	panelX := int32(0)
	panelY := h - panelH

	panelBrush := newSolidBrush(colorPanel)
	if panelBrush == 0 {
		return
	}
	fillRoundRect(g, panelBrush, float64(panelX), float64(panelY), float64(panelW), float64(panelH), panelRadiusDIP*scale)
	gdipDeleteBrush(panelBrush)

	pad := paddingDIP * scale
	gap := dotGapDIP * scale
	dot := dotSizeDIP * scale

	cols, rows := a.gridDims()
	totalDots := cols * rows
	pct, left, _, completed, unitText := a.stats(nowLocal())

	innerW := float64(panelW) - pad*2
	cellW := (innerW - gap*float64(cols-1)) / float64(cols)
	if cellW <= 0 {
		return
	}

	whiteBrush := newSolidBrush(colorWhite)
	orangeBrush := newSolidBrush(colorOrange)
	inactiveBrush := newSolidBrush(colorInactive)
	defer gdipDeleteBrush(whiteBrush)
	defer gdipDeleteBrush(orangeBrush)
	defer gdipDeleteBrush(inactiveBrush)

	x0 := float64(panelX) + pad
	y0 := float64(panelY) + pad

	for i := 0; i < totalDots; i++ {
		row := i / cols
		col := i % cols
		cx := x0 + float64(col)*(cellW+gap) + cellW/2
		cy := y0 + float64(row)*(dot+gap) + dot/2

		size := dot
		var brush uintptr
		switch {
		case i < completed:
			brush = whiteBrush
		case i == completed:
			size = dot * 1.2
			brush = orangeBrush
		default:
			brush = inactiveBrush
		}
		gdipFillEllipseI(g, brush,
			int32(cx-size/2), int32(cy-size/2),
			int32(size), int32(size),
		)
	}

	textBlockH := (percentLineDIP + textBlockGapDIP + daysLineDIP + textLineGapDIP + yearLineDIP) * scale
	textTop := float64(panelY) + float64(panelH) - pad - textBlockH
	textW := float32(panelW)
	textX := float32(panelX)

	percentY := float32(textTop)
	daysY := percentY + float32((percentLineDIP+textBlockGapDIP)*scale)
	yearY := daysY + float32((daysLineDIP+textLineGapDIP)*scale)

	drawString(g, hdc, fmt.Sprintf("%d%%", pct), uiFontFamily, percentSizeDIP*scale, 600, colorWhite,
		textX, percentY, textW, float32(percentLineDIP*scale))
	drawString(g, hdc, fmt.Sprintf("%d 天剩余", left), uiFontFamily, daysSizeDIP*scale, 400, colorDays,
		textX, daysY, textW, float32(daysLineDIP*scale))
	drawString(g, hdc, unitText, uiFontFamily, yearSizeDIP*scale, 400, colorYear,
		textX, yearY, textW, float32(yearLineDIP*scale))
}
