//go:build !linux

// Keep desktop supervision unavailable on unqualified platforms.
// The host service manager and local peer checks need a native adapter.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/cjtrowbridge/apparat/internal/app"
)

func desktopStatus([]string) int {
	fmt.Fprintln(os.Stderr, "desktop service unavailable on this platform")
	return 2
}

func desktopService(context.Context, *app.Runtime, string) int {
	return desktopStatus(nil)
}

func initializeWorker([]string) int {
	return desktopStatus(nil)
}
