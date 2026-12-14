//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

const notifyIconSettingsRoot = `Control Panel\NotifyIconSettings`

func ensureTrayPromoted() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	exe = filepath.Clean(exe)

	root, err := registry.OpenKey(
		registry.CURRENT_USER,
		notifyIconSettingsRoot,
		registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE,
	)
	if err != nil {
		return false
	}
	defer root.Close()

	names, err := root.ReadSubKeyNames(-1)
	if err != nil {
		return false
	}

	changed := false
	for _, name := range names {
		key, err := registry.OpenKey(root, name, registry.QUERY_VALUE|registry.SET_VALUE)
		if err != nil {
			continue
		}
		path, _, err := key.GetStringValue("ExecutablePath")
		if err == nil && strings.EqualFold(filepath.Clean(path), exe) {
			if v, _, verr := key.GetIntegerValue("IsPromoted"); verr == nil && v != 1 {
				if key.SetDWordValue("IsPromoted", 1) == nil {
					changed = true
				}
			}
		}
		key.Close()
	}

	if changed {
		broadcastTraySettings()
	}
	return changed
}

func broadcastTraySettings() {
	text := utf16Ptr("TraySettings")
	if text == nil {
		return
	}
	procSendMessageTimeoutW.Call(
		hwndBroadcast,
		wmSettingChange,
		0,
		uintptr(unsafe.Pointer(text)),
		smtoAbortIfHung,
		1000,
		0,
	)
}
