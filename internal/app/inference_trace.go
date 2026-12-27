// Records transport observations for sealed native inference attempts.
// Diagnostics never decide whether the queue may retry an interrupted job.
package app

import (
	"context"
	"net/http/httptrace"

	"github.com/cjtrowbridge/apparat/internal/adapters/chatprovider"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/logging"
)

func (p *inferencePool) providerTrace(ctx context.Context, c domain.InferenceClaim, provider domain.ChatProvider) context.Context {
	_, native := provider.(*chatprovider.Completions)
	if !native || p.runtime == nil || p.runtime.config.LogsDir == "" || c.Executor != p.self ||
		!domain.ValidID(c.Job) || !domain.ValidID(c.Attempt) {
		return ctx
	}
	logger := p.runtime.logger
	record := func(event string) {
		_ = logger.Write(logging.Event{
			Component: "inference", Event: event, JobID: c.Job, Correlation: c.Attempt,
		})
	}
	return httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			if info.Err != nil {
				record("provider_write_failed")
				return
			}
			record("provider_request_written")
		},
		GotFirstResponseByte: func() {
			record("provider_response_started")
		},
	})
}
