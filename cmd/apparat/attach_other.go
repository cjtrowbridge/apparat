//go:build !linux

// Refuse a Linux desktop attachment on unsupported platforms.
// Never substitute an embedded node for an explicitly requested client.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/cjtrowbridge/apparat/internal/adapters/gui"
)

func attach(_ []string, _ func(context.Context, gui.RuntimeInfo) error) int {
	fmt.Fprintln(os.Stderr, "Desktop attachment requires Linux.")
	return 2
}

func desktopOwner(string) bool {
	return false
}
