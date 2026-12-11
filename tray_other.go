//go:build !windows

package main

import (
	"context"
	"log"
)

func startTray(_ context.CancelFunc, _ *log.Logger) func() { return func() {} }
