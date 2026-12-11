//go:build !windows

package main

import "log"

// Fail closed outside Windows. Tests inject their own consent callback.
func nativeConsent(origin, lang string) bool { return false }
func startupError(text string)               { log.Print(text) }
