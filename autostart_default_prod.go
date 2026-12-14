//go:build !dev

package main

func ensureAutoStartDefault() {
	if isAutoStartEnabled() {
		return
	}
	_ = setAutoStart(true)
}
