//go:build linux && !android

// Verify an explicitly selected physical worker through saved-name discovery.
// Restrict the TLS probe to the independently approved endpoint. Never log pins.
package app

import (
	"context"
	"net/netip"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestMeshPhysicalDiscovery(t *testing.T) {
	host := os.Getenv("APPARAT_TEST_WORKER_NAME")
	if host == "" {
		t.Skip("physical worker not selected")
	}
	expected := os.Getenv("APPARAT_TEST_WORKER_ADDRESS")
	target, err := netip.ParseAddrPort(expected)
	pin := os.Getenv("APPARAT_TEST_WORKER_PIN")
	if err != nil || !target.Addr().Is4() || !target.Addr().IsPrivate() || target.Port() == 0 || len(pin) != 43 {
		t.Fatal("supply a private IPv4 endpoint and independent worker fingerprint")
	}
	previous := os.Getenv("APPARAT_TEST_PREVIOUS_ADDRESS")
	if previous == "" {
		previous = expected
	}
	device := os.Getenv("APPARAT_TEST_WORKER_LOOKUP")
	timeout := 12 * time.Second
	if device == "hostname" {
		timeout = 2 * time.Second
	}
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	if device != "" && previous != expected {
		t.Fatal("previous address applies to saved discovery only")
	}
	start := time.Now()
	var found string
	switch device {
	case "":
		found, err = discovery.ResolveSaved(ctx, host, previous)
	case "hostname":
		if !domain.ValidDeviceName(host) {
			t.Fatal("invalid host label")
		}
		if !slices.Contains(workerNameAddresses(ctx, host), expected) {
			t.Fatal("approved address absent from hostname candidates")
		}
		found = expected
	default:
		found, err = discovery.ResolveWorker(ctx, device, host)
	}
	if err != nil {
		t.Fatal(err)
	}
	if found != expected {
		t.Fatal("unexpected discovery result, no connection attempted")
	}
	resolved := time.Now()
	observed, err := httpapi.ProbeWorker(ctx, found)
	if err != nil {
		t.Fatal("worker TLS verification failed")
	}
	if observed != pin {
		t.Fatal("worker identity changed")
	}
	t.Logf("saved address changed=%t discovery=%v TLS=%v", previous != found, resolved.Sub(start), time.Since(resolved))
}
