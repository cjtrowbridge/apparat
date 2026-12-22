// Check subcommand help before an owner's private directory exists.
// Use disposable paths and preserve flag parsing for ordinary operations.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdministrativeHelp(t *testing.T) {
	root := filepath.Join(t.TempDir(), "unused")
	t.Setenv("APPARAT_RUNTIME_DIR", root)
	original := os.Args
	defer func() {
		os.Args = original
	}()
	for _, name := range strings.Fields("desktop-status prepare-upgrade identity-setup initialize-worker user-fingerprint trust-host network-setup api-list api-grant api-revoke api-disable updates-check updates-status updates-enable updates-disable") {
		var out bytes.Buffer
		if !administrativeHelp([]string{name, "-h"}, &out) || !strings.HasPrefix(out.String(), "apparatd "+name) {
			t.Fatal("missing help", name)
		}
		os.Args = []string{"apparatd", name, "--help"}
		if run() != 0 {
			t.Fatal(name)
		}
	}
	_, err := os.Stat(root)
	if !os.IsNotExist(err) {
		t.Fatal("help accessed installation")
	}
	var out bytes.Buffer
	if administrativeHelp([]string{"api-revoke", "rule"}, &out) || administrativeHelp([]string{"chat", "--help"}, &out) {
		t.Fatal("unexpected help dispatch")
	}
}
