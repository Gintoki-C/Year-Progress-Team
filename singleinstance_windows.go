//go:build windows

package main

import (
	"golang.org/x/sys/windows"
)

var instanceMutex windows.Handle

func ensureSingleInstance() bool {
	name, err := windows.UTF16PtrFromString(`Local\YearProgressNative.SingleInstance`)
	if err != nil {
		return true
	}
	handle, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		return err != windows.ERROR_ALREADY_EXISTS
	}
	instanceMutex = handle
	return true
}
