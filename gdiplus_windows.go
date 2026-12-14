//go:build windows

package main

import (
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	pixelFormat32bppPARGB = 0x000E200B

	smoothingModeAntiAlias    = 4
	textRenderingHintAntiAlias = 4

	stringAlignmentCenter = 1
)

type gdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

type pointI struct {
	X int32
	Y int32
}

type rectF struct {
	X      float32
	Y      float32
	Width  float32
	Height float32
}

type logFont struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

var (
	gdiplus = windows.NewLazySystemDLL("gdiplus.dll")

	procGdiplusStartup              = gdiplus.NewProc("GdiplusStartup")
	procGdiplusShutdown             = gdiplus.NewProc("GdiplusShutdown")
	procGdipCreateBitmapFromScan0   = gdiplus.NewProc("GdipCreateBitmapFromScan0")
	procGdipGetImageGraphicsContext = gdiplus.NewProc("GdipGetImageGraphicsContext")
	procGdipDisposeImage            = gdiplus.NewProc("GdipDisposeImage")
	procGdipDeleteGraphics          = gdiplus.NewProc("GdipDeleteGraphics")
	procGdipSetSmoothingMode        = gdiplus.NewProc("GdipSetSmoothingMode")
	procGdipSetTextRenderingHint    = gdiplus.NewProc("GdipSetTextRenderingHint")
	procGdipFlush                   = gdiplus.NewProc("GdipFlush")
	procGdipCreateSolidFill         = gdiplus.NewProc("GdipCreateSolidFill")
	procGdipDeleteBrush             = gdiplus.NewProc("GdipDeleteBrush")
	procGdipCreatePath              = gdiplus.NewProc("GdipCreatePath")
	procGdipDeletePath              = gdiplus.NewProc("GdipDeletePath")
	procGdipAddPathPolygonI         = gdiplus.NewProc("GdipAddPathPolygonI")
	procGdipFillPath                = gdiplus.NewProc("GdipFillPath")
	procGdipFillEllipseI            = gdiplus.NewProc("GdipFillEllipseI")
	procGdipCreateFontFromLogfontW  = gdiplus.NewProc("GdipCreateFontFromLogfontW")
	procGdipDeleteFont              = gdiplus.NewProc("GdipDeleteFont")
	procGdipCreateStringFormat      = gdiplus.NewProc("GdipCreateStringFormat")
	procGdipDeleteStringFormat      = gdiplus.NewProc("GdipDeleteStringFormat")
	procGdipSetStringFormatAlign    = gdiplus.NewProc("GdipSetStringFormatAlign")
	procGdipSetStringFormatLineAlign = gdiplus.NewProc("GdipSetStringFormatLineAlign")
	procGdipDrawString              = gdiplus.NewProc("GdipDrawString")
	procGdipCreateHICONFromBitmap = gdiplus.NewProc("GdipCreateHICONFromBitmap")
)

func gdiplusStartup(token *uintptr, input *gdiplusStartupInput, output uintptr) int32 {
	r, _, _ := procGdiplusStartup.Call(uintptr(unsafe.Pointer(token)), uintptr(unsafe.Pointer(input)), output)
	return int32(r)
}

func gdiplusShutdown(token uintptr) {
	procGdiplusShutdown.Call(token)
}

func gdipCreateBitmapFromScan0(width, height, stride, format int32, scan0 uintptr, bitmap *uintptr) int32 {
	r, _, _ := procGdipCreateBitmapFromScan0.Call(
		uintptr(uint32(width)), uintptr(uint32(height)), uintptr(uint32(stride)), uintptr(uint32(format)), scan0,
		uintptr(unsafe.Pointer(bitmap)),
	)
	return int32(r)
}

func gdipGetImageGraphicsContext(image uintptr, graphics *uintptr) int32 {
	r, _, _ := procGdipGetImageGraphicsContext.Call(image, uintptr(unsafe.Pointer(graphics)))
	return int32(r)
}

func gdipDisposeImage(image uintptr) {
	procGdipDisposeImage.Call(image)
}

func gdipDeleteGraphics(graphics uintptr) {
	procGdipDeleteGraphics.Call(graphics)
}

func gdipSetSmoothingMode(graphics uintptr, mode int32) {
	procGdipSetSmoothingMode.Call(graphics, uintptr(mode))
}

func gdipSetTextRenderingHint(graphics uintptr, hint int32) {
	procGdipSetTextRenderingHint.Call(graphics, uintptr(hint))
}

func gdipFlush(graphics uintptr, intention int32) {
	procGdipFlush.Call(graphics, uintptr(intention))
}

func gdipCreateSolidFill(argb uint32, brush *uintptr) int32 {
	r, _, _ := procGdipCreateSolidFill.Call(uintptr(argb), uintptr(unsafe.Pointer(brush)))
	return int32(r)
}

func gdipDeleteBrush(brush uintptr) {
	procGdipDeleteBrush.Call(brush)
}

func gdipCreatePath(fillMode int32, path *uintptr) int32 {
	r, _, _ := procGdipCreatePath.Call(uintptr(fillMode), uintptr(unsafe.Pointer(path)))
	return int32(r)
}

func gdipDeletePath(path uintptr) {
	procGdipDeletePath.Call(path)
}

func gdipAddPathPolygonI(path uintptr, points *pointI, count int32) int32 {
	r, _, _ := procGdipAddPathPolygonI.Call(path, uintptr(unsafe.Pointer(points)), uintptr(uint32(count)))
	return int32(r)
}

func gdipFillPath(graphics, brush, path uintptr) int32 {
	r, _, _ := procGdipFillPath.Call(graphics, brush, path)
	return int32(r)
}

func gdipFillEllipseI(graphics, brush uintptr, x, y, width, height int32) int32 {
	r, _, _ := procGdipFillEllipseI.Call(
		graphics, brush,
		uintptr(uint32(x)), uintptr(uint32(y)), uintptr(uint32(width)), uintptr(uint32(height)),
	)
	return int32(r)
}

func gdipCreateFontFromLogfontW(hdc uintptr, lf *logFont, font *uintptr) int32 {
	r, _, _ := procGdipCreateFontFromLogfontW.Call(hdc, uintptr(unsafe.Pointer(lf)), uintptr(unsafe.Pointer(font)))
	return int32(r)
}

func gdipDeleteFont(font uintptr) {
	procGdipDeleteFont.Call(font)
}

func gdipCreateStringFormat(flags int32, language uint16, format *uintptr) int32 {
	r, _, _ := procGdipCreateStringFormat.Call(uintptr(uint32(flags)), uintptr(language), uintptr(unsafe.Pointer(format)))
	return int32(r)
}

func gdipDeleteStringFormat(format uintptr) {
	procGdipDeleteStringFormat.Call(format)
}

func gdipSetStringFormatAlign(format uintptr, align int32) {
	procGdipSetStringFormatAlign.Call(format, uintptr(align))
}

func gdipSetStringFormatLineAlign(format uintptr, align int32) {
	procGdipSetStringFormatLineAlign.Call(format, uintptr(align))
}

func gdipDrawString(graphics uintptr, text *uint16, length int32, font uintptr, rect *rectF, format, brush uintptr) int32 {
	r, _, _ := procGdipDrawString.Call(
		graphics,
		uintptr(unsafe.Pointer(text)),
		uintptr(uint32(length)),
		font,
		uintptr(unsafe.Pointer(rect)),
		format,
		brush,
	)
	return int32(r)
}

func gdipCreateHICONFromBitmap(bitmap uintptr, hicon *uintptr) int32 {
	r, _, _ := procGdipCreateHICONFromBitmap.Call(bitmap, uintptr(unsafe.Pointer(hicon)))
	return int32(r)
}

func newSolidBrush(argb uint32) uintptr {
	var brush uintptr
	if gdipCreateSolidFill(argb, &brush) != 0 {
		return 0
	}
	return brush
}

func createFont(hdc uintptr, face string, sizePx float64, weight int32) uintptr {
	var lf logFont
	lf.Height = -int32(math.Round(sizePx))
	lf.Weight = weight
	lf.CharSet = 1
	lf.Quality = 4
	lf.PitchAndFamily = 0

	name, err := windows.UTF16FromString(face)
	if err != nil {
		return 0
	}
	if len(name) > len(lf.FaceName) {
		name = name[:len(lf.FaceName)]
	}
	copy(lf.FaceName[:], name)

	var font uintptr
	if gdipCreateFontFromLogfontW(hdc, &lf, &font) != 0 {
		return 0
	}
	return font
}

func fillRoundRect(graphics, brush uintptr, x, y, w, h, radius float64) {
	points := roundRectPoints(x, y, w, h, radius, 12)
	if len(points) == 0 {
		return
	}
	var path uintptr
	if gdipCreatePath(0, &path) != 0 {
		return
	}
	defer gdipDeletePath(path)

	if gdipAddPathPolygonI(path, &points[0], int32(len(points))) != 0 {
		return
	}
	gdipFillPath(graphics, brush, path)
}

func roundRectPoints(x, y, w, h, radius float64, segments int) []pointI {
	if radius <= 0 || w <= 0 || h <= 0 {
		return nil
	}
	if radius*2 > w {
		radius = w / 2
	}
	if radius*2 > h {
		radius = h / 2
	}

	points := make([]pointI, 0, segments*4)
	corners := []struct {
		cx    float64
		cy    float64
		start float64
	}{
		{x + radius, y + radius, 180},
		{x + w - radius, y + radius, 270},
		{x + w - radius, y + h - radius, 0},
		{x + radius, y + h - radius, 90},
	}

	for _, corner := range corners {
		for i := 0; i < segments; i++ {
			angle := (corner.start + float64(i)*90/float64(segments)) * math.Pi / 180
			points = append(points, pointI{
				X: int32(math.Round(corner.cx + radius*math.Cos(angle))),
				Y: int32(math.Round(corner.cy + radius*math.Sin(angle))),
			})
		}
	}
	return points
}

func drawString(graphics, hdc uintptr, text string, face string, sizePx float64, weight int32, argb uint32, x, y, w, h float32) {
	font := createFont(hdc, face, sizePx, weight)
	if font == 0 {
		return
	}
	defer gdipDeleteFont(font)

	var format uintptr
	if gdipCreateStringFormat(0, 0, &format) != 0 {
		return
	}
	gdipSetStringFormatAlign(format, stringAlignmentCenter)
	gdipSetStringFormatLineAlign(format, stringAlignmentCenter)

	brush := newSolidBrush(argb)
	defer gdipDeleteBrush(brush)

	utf16, err := windows.UTF16FromString(text)
	if err != nil || len(utf16) == 0 {
		return
	}
	layout := rectF{X: x, Y: y, Width: w, Height: h}
	gdipDrawString(graphics, &utf16[0], int32(len(utf16)-1), font, &layout, format, brush)

	gdipDeleteStringFormat(format)
}
