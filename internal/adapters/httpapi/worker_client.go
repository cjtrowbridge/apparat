// Authenticates a personal device with a pinned TLS worker and a one-time signed challenge.
// Short-lived credentials stay in memory and the client never follows a redirect.
package httpapi

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/adapters/telemetry"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"io"
	"net"
	"net/http"
	"net/netip"
	"runtime"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

var ErrDenied = domain.ErrWorkerDenied

type WorkerClient struct {
	metrics                *telemetry.Ring
	http                   *http.Client
	directory              bool
	queuePages             bool
	watch64K               bool
	ParticipationSupported bool
	base                   string
	token                  string
	Worker                 string
	Access                 persistence.Access
}

func OpenWorker(ctx context.Context, addr, pin string, person *identity.Personal, device *identity.Session, observers ...*telemetry.Ring) (*WorkerClient, error) {
	return OpenRoutedWorker(ctx, addr, pin, person, device, nil, observers...)
}

type RouteDial func(context.Context, string, string) (net.Conn, error)

func OpenRoutedWorker(ctx context.Context, addr, pin string, person *identity.Personal, device *identity.Session, dial RouteDial, observers ...*telemetry.Ring) (*WorkerClient, error) {
	address, err := netip.ParseAddrPort(addr)
	if err != nil || address.Port() == 0 {
		return nil, errors.New("invalid worker address")
	}
	config := claimClientTLS(pin)
	if pin == "" {
		return nil, errors.New("approve the worker fingerprint before signing in")
	}
	leaf, err := nodeCertificate(device, x509.ExtKeyUsageClientAuth)
	if err != nil {
		return nil, err
	}
	config.Certificates = []tls.Certificate{leaf}
	client := &WorkerClient{base: "https://" + address.String(), http: &http.Client{Timeout: 8 * time.Second, Transport: &http.Transport{DialContext: dial, TLSClientConfig: config, DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}}
	if len(observers) > 0 {
		client.metrics = observers[0]
	}
	var challenge struct{ Worker, Challenge, Directory, Participation, QueuePages, Watch64K string }
	err = client.call(ctx, "GET", "/v1/auth/challenge", nil, &challenge)
	if err != nil {
		return nil, err
	}
	if challenge.Worker != pin {
		return nil, errors.New("worker challenge unavailable")
	}
	platform := ""
	if challenge.Directory == "1" {
		platform = runtime.GOOS
	}
	proof, err := person.SignLogin(device, pin, challenge.Challenge, platform)
	if err != nil {
		return nil, err
	}
	var response struct {
		Access persistence.Access
		Token  string
	}
	err = client.call(ctx, "POST", "/v1/auth", proof, &response)
	if err != nil {
		return nil, err
	}
	if response.Access.User != identity.Fingerprint(proof.Profile.Profile.Public) || response.Access.Device != identity.Fingerprint(proof.Device.Binding.Device) {
		return nil, errors.New("wrong authenticated identity")
	}
	client.ParticipationSupported = challenge.Participation == "1"
	client.directory = challenge.Directory == "1"
	client.queuePages = challenge.QueuePages == "1"
	client.watch64K = challenge.Watch64K == "1"
	client.Worker = pin
	client.token = response.Token
	client.Access = response.Access
	return client, nil
}

func (c *WorkerClient) call(ctx context.Context, method, path string, input, output any) (err error) {
	var data []byte
	start := time.Now()
	bytesIn := 0
	id := ""
	q, ok := input.(domain.WorkspaceRequest)
	if ok {
		id = q.Correlation
	}
	defer func() {
		traffic(c.metrics, start, path, id, bytesIn, len(data), err != nil)
	}()
	if input != nil {
		data, err = json.Marshal(input)
		if err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	jobPath := parseJobRoute(path)
	if jobPath.action != "" && method == "POST" {
		key := jobPath.id
		switch job := input.(type) {
		case persistence.DeviceJob:
			key = job.ID
		case JobPoll:
			key = job.Poll
		case LeaseUpdate:
			key = updateKey(jobPath.id, job)
		}
		req.Header.Set("Idempotency-Key", key)
	}
	req.Header.Set("Apparat-Device-Directory", "1")
	req.Header.Set("Apparat-Participation", "1")
	req.Header.Set("Apparat-Thinking-Default", "1")
	cursor, isSync := input.(persistence.SyncCursor)
	if isSync && c.queuePages {
		req.Header.Set("Apparat-Queue-Pages", "1")
	}
	if isSync && cursor.UsageHead != "" {
		req.Header.Set("Apparat-Device-Usage", cursor.UsageHead)
	}
	if id != "" {
		req.Header.Set("Apparat-Operation-ID", id)
	}
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		var change *ChangedWorker
		if errors.As(err, &change) {
			return &ChangedWorker{Expected: change.Expected, Presented: change.Presented, Address: req.URL.Host}
		}
		return fmt.Errorf("could not verify or contact the worker: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized {
		if path == "/v1/auth" {
			return accessExplanation("The worker rejected sign-in. Unlock both identities and ask a cluster admin to check this user and device before reconnecting.")
		}
		if resp.StatusCode == http.StatusUnauthorized && c.token != "" {
			return errors.Join(ErrDenied, domain.ErrWorkerSessionExpired)
		}
		if ok {
			return workspaceDenial(resp.StatusCode, resp.Body, q, c.Access)
		}
		return ErrDenied
	}
	if path == "/v1/sync" && resp.StatusCode == http.StatusConflict {
		return persistence.ErrQueueAhead
	}
	if resp.StatusCode == http.StatusServiceUnavailable && (path == "/v1/sync" || path == "/v1/auth" || path == "/v1/inventory") {
		return domain.ErrUnavailable
	}
	if resp.StatusCode == http.StatusLocked {
		return errors.New("worker participation is paused or could not be verified. Check Cluster → Devices before retrying")
	}
	if resp.StatusCode == http.StatusPreconditionFailed {
		if ok && q.Action == "run" {
			return domain.ErrTaskChanged
		}
		return ErrWorkspaceConflict
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20+1))
	bytesIn = len(body)
	command, modelRequest := input.(domain.InferenceCommand)
	if modelRequest && (command.Operation == "install-model" || command.Operation == "cancel-model") && resp.StatusCode == 409 && err == nil {
		var detail struct{ Error string }
		if json.Unmarshal(body, &detail) == nil {
			return domain.ModelError(detail.Error)
		}
	}
	expected := 200
	if jobPath.action != "" {
		if resp.StatusCode == 204 && jobPath.action == "claims" {
			return nil
		}
		if resp.StatusCode == 409 {
			return persistence.ErrJobConflict
		}
		if method == "POST" && jobPath.action != "claims" {
			expected = 202
		}
	}
	if err != nil || len(body) > 1<<20 || resp.StatusCode != expected {
		return errors.New("worker denied the operation or returned an invalid response")
	}
	return json.Unmarshal(body, output)
}

func (c *WorkerClient) WhoAmI(ctx context.Context) (persistence.Access, error) {
	var access persistence.Access
	err := c.call(ctx, "GET", "/v1/me", nil, &access)
	return access, err
}

func (c *WorkerClient) Policy(ctx context.Context, after persistence.PolicyCursor) (persistence.PolicyPage, error) {
	var page persistence.PolicyPage
	err := c.call(ctx, "POST", "/v1/admin/policy", after, &page)
	return page, err
}

func (c *WorkerClient) ChangePolicy(ctx context.Context, p *identity.Personal, d *identity.Session, edit identity.PolicyEdit, previous string) (persistence.PolicyEvent, error) {
	proposal, err := p.Propose(d, edit)
	if err != nil {
		return persistence.PolicyEvent{}, err
	}
	var event persistence.PolicyEvent
	if edit.Kind == "order_on_worker" {
		signed, err := persistence.SignHandoff(proposal, previous, d)
		if err != nil {
			return event, err
		}
		err = c.call(ctx, "POST", "/v1/admin/order-on-worker", signed, &event)
		return event, err
	}
	err = c.call(ctx, "POST", "/v1/admin/propose", proposal, &event)
	return event, err
}

func (c *WorkerClient) Governance(ctx context.Context) (persistence.GovernanceView, error) {
	var v persistence.GovernanceView
	err := c.call(ctx, "GET", "/v1/admin/view", nil, &v)
	if err == nil && (v.Worker != c.Worker || v.Cluster != c.Access.Cluster) {
		err = errors.New("wrong worker governance view")
	}
	return v, err
}

func (c *WorkerClient) GitAccounts(ctx context.Context) ([]string, error) {
	var data struct{ Usernames []string }
	err := c.call(ctx, "GET", "/v1/admin/git/accounts", nil, &data)
	return data.Usernames, err
}

func (c *WorkerClient) Providers(ctx context.Context) ([]domain.GitProvider, error) {
	var out []domain.GitProvider
	err := c.call(ctx, "GET", "/v1/admin/git/providers", nil, &out)
	return out, err
}
func (c *WorkerClient) GitOperation(ctx context.Context, req domain.GitRequest) (domain.GitStatus, error) {
	var out domain.GitStatus
	err := c.call(ctx, "POST", "/v1/admin/git/operation", req, &out)
	return out, err
}

func (c *WorkerClient) RemoteProjects(ctx context.Context) ([]domain.Project, error) {
	var rows []domain.Project
	err := c.call(ctx, "GET", "/v1/admin/git/projects", nil, &rows)
	return rows, err
}

// Relays the GUI authority's signed setting change to its worker for normal policy replay.
func (c *WorkerClient) ChangeThinkingPolicyAsAuthority(ctx context.Context, p *identity.Personal, d *identity.Session, edit identity.PolicyEdit, previous string) error {
	proposal, err := p.Propose(d, edit)
	if err != nil {
		return err
	}
	signed, err := persistence.SignThinkingDefault(proposal, previous, d)
	if err != nil {
		return err
	}
	var event persistence.PolicyEvent
	return c.call(ctx, "POST", "/v1/admin/thinking-default", signed, &event)
}

func (c *WorkerClient) SetInferencePool(ctx context.Context, p *identity.Personal, d *identity.Session, e identity.PolicyEdit, authority, previous string) error {
	if authority != identity.Fingerprint(d.Public()) {
		_, err := c.ChangePolicy(ctx, p, d, e, previous)
		return err
	}
	proposal, err := p.Propose(d, e)
	if err != nil {
		return err
	}
	event, err := persistence.SignInferencePool(proposal, previous, d)
	if err != nil {
		return err
	}
	var receipt persistence.PolicyEvent
	return c.call(ctx, "POST", "/v1/admin/inference-pool", event, &receipt)
}

func (c *WorkerClient) Participation(ctx context.Context, change *identity.Proposal) ([]identity.Proposal, error) {
	var out []identity.Proposal
	method := "GET"
	if change != nil {
		method = "POST"
	}
	err := c.call(ctx, method, "/v1/participation", change, &out)
	return out, err
}
