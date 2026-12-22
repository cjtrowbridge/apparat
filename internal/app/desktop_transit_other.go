//go:build !linux

// Unsupported hosts do not create unscoped listeners.
// Only the Linux desktop service has a qualified network binding adapter.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (node *Runtime) superviseTransit(ctx context.Context, note func(string)) {
	note("transit_unavailable")
	<-ctx.Done()
}

func (n *Runtime) desktopNetworks(context.Context, *domain.NetworkInterfaces) (domain.NetworkInterfaces, error) {
	return domain.NetworkInterfaces{}, errors.New("interface selection requires Linux")
}

func (n *Runtime) monitorDiagnostics(context.Context) {}
