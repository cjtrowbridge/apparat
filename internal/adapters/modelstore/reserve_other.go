//go:build !linux

// Linux owns the worker role. Other platforms retain the existing portable
// package test path without promising native disk reservation.
package modelstore

import "os"

func reserveComponent(*os.File, int64, int64) (func(), error) {
	return func() {
	}, nil
}

func spaceFailure(error) bool {
	return false
}
