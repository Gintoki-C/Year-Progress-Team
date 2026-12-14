//go:build windows

package main

import (
	goruntime "runtime"
	"runtime/debug"
	"time"
)

func main() {
	goruntime.LockOSThread()

	debug.SetGCPercent(30)
	go func() {
		time.Sleep(3 * time.Second)
		debug.FreeOSMemory()
	}()

	setDPIAwareness()
	if !ensureSingleInstance() {
		focusExistingInstance()
		return
	}

	app := NewApp()
	globalApp = app

	if err := app.initGDIPlus(); err != nil {
		showFatal("初始化 GDI+ 失败：" + err.Error())
		return
	}
	defer app.shutdownGDIPlus()

	if err := app.createWindow(); err != nil {
		showFatal("创建窗口失败：" + err.Error())
		return
	}

	ensureAutoStartDefault()
	app.startTray()
	go func() {
		time.Sleep(1500 * time.Millisecond)
		ensureTrayPromoted()
	}()

	app.runMessageLoop()
	app.stopTray()
}
