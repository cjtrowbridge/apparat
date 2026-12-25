// Resolves selected worker fingerprints before provider operations and catalog reads.
// Remote registrations retain their host fingerprint across catalog pages.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"golang.org/x/sync/errgroup"
	"strings"
	"time"
)

func (n *Runtime) projectHost(ctx context.Context, host string) (*httpapi.WorkerClient, error) {
	rows, err := n.KnownWorkers(ctx)
	if err != nil {
		return nil, err
	}
	for _, w := range rows {
		if host == "worker-"+w.Fingerprint {
			return n.openSavedWorker(ctx, w)
		}
	}
	return nil, errors.New("unknown project host")
}

func (n *Runtime) GitProviders(ctx context.Context, host string) ([]domain.GitProvider, error) {
	if host == "local" {
		return projectgit.Providers(ctx), nil
	}
	c, err := n.projectHost(ctx, host)
	if err != nil {
		return nil, err
	}
	return c.Providers(ctx)
}

func (n *Runtime) GitOperation(ctx context.Context, host string, req domain.GitRequest) (domain.GitStatus, error) {
	if host == "local" {
		if req.Operation != "install" {
			return domain.GitStatus{}, errors.New("unsupported local operation")
		}
		err := projectgit.InstallProvider(ctx, req.Provider)
		return domain.GitStatus{State: "completed"}, err
	}
	client, err := n.projectHost(ctx, host)
	if err != nil {
		return domain.GitStatus{}, err
	}
	return client.GitOperation(ctx, req)
}

func (n *Runtime) remoteProjects(ctx context.Context) []domain.Project {
	rows, _ := n.remoteCatalog(ctx)
	return rows
}

func (n *Runtime) remoteCatalog(ctx context.Context) ([]domain.Project, domain.CatalogStatus) {
	workers, err := n.KnownWorkers(ctx)
	if err != nil {
		return nil, domain.CatalogStatus{Notice: "Could not read the saved worker directory: " + err.Error()}
	}
	if n.Personal != nil && n.Personal.Fingerprint() == "" {
		return nil, domain.CatalogStatus{Notice: "Only this device was checked. Unlock your identity to check cluster workers."}
	}
	if len(workers) == 0 {
		return nil, domain.CatalogStatus{Notice: "Only this device was checked. No cluster workers are saved."}
	}
	ctx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	pages := make([][]domain.Project, len(workers))
	failures := make([]error, len(workers))
	var group errgroup.Group
	group.SetLimit(8)
	for i, w := range workers {
		group.Go(func() error {
			rows, e := n.remoteProjectPage(ctx, "worker-"+w.Fingerprint, "")
			if e != nil {
				failures[i] = e
			} else {
				pages[i] = rows
			}
			return nil
		})
	}
	_ = group.Wait()
	var out []domain.Project
	names := n.projectOwnerNames(workers)
	var issues []string
	retry := true
	for i, rows := range pages {
		out = append(out, rows...)
		if failures[i] != nil {
			issues = append(issues, hostReadProblem(names[workers[i].Fingerprint], failures[i]))
			retry = retry && catalogInterrupted(failures[i])
		}
	}
	return out, domain.CatalogStatus{Notice: strings.Join(issues, "\n"), Retry: retry && len(issues) > 0}
}

func catalogInterrupted(err error) bool {
	var changed *httpapi.ChangedWorker
	if errors.Is(err, httpapi.ErrDenied) || errors.Is(err, httpapi.ErrWorkspaceLocked) || errors.As(err, &changed) {
		return false
	}
	return domain.ContactInterrupted(err) || errors.Is(err, domain.ErrUnavailable)
}

func hostReadProblem(host string, err error) string {
	switch {
	case errors.Is(err, httpapi.ErrWorkspaceLocked):
		return host + ": unlock your identity to read from this host."
	case errors.Is(err, httpapi.ErrDenied):
		return host + ": access denied for this identity."
	case domain.ContactInterrupted(err) || errors.Is(err, domain.ErrUnavailable):
		return host + ": could not reach the host to finish this read."
	default:
		return host + ": " + err.Error()
	}
}

// GitSession reuses the device-bound bearer for one operation's status requests.
func (n *Runtime) GitSession(ctx context.Context, host string) (func(context.Context, domain.GitRequest) (domain.GitStatus, error), error) {
	if host == "local" {
		return func(ctx context.Context, req domain.GitRequest) (domain.GitStatus, error) {
			return n.GitOperation(ctx, host, req)
		}, nil
	}
	client, err := n.projectHost(ctx, host)
	if err != nil {
		return nil, err
	}
	renew := time.Now().Add(4 * time.Minute)
	return func(ctx context.Context, req domain.GitRequest) (domain.GitStatus, error) {
		if time.Now().After(renew) {
			next, err := n.projectHost(ctx, host)
			if err != nil {
				return domain.GitStatus{}, err
			}
			client = next
			renew = time.Now().Add(4 * time.Minute)
		}
		return client.GitOperation(ctx, req)
	}, nil
}

func (n *Runtime) remoteProjectPage(ctx context.Context, host, before string) ([]domain.Project, error) {
	workers, err := n.KnownWorkers(ctx)
	if err != nil {
		return nil, err
	}
	for _, w := range workers {
		if host != "worker-"+w.Fingerprint {
			continue
		}
		client, err := n.workspaceClient(ctx, host)
		if err != nil {
			return nil, err
		}
		rows, err := client.CatalogPage(ctx, before)
		if err != nil {
			if catalogInterrupted(err) {
				n.invalidateWorkerClient(client)
			}
			return nil, err
		}
		names := n.projectOwnerNames(workers)
		for i := range rows {
			rows[i].ID = host + "/" + rows[i].ID
			rows[i].RemoteHost = names[w.Fingerprint]
		}
		return rows, nil
	}
	return nil, errors.New("unknown project host")
}

func (n *Runtime) projectOwnerNames(workers []domain.ClusterDevice) map[string]string {
	local := n.LocalClusterDevice()
	names := map[string]string{local.ID: local.DisplayName("")}
	for _, w := range workers {
		names[w.Fingerprint] = w.DisplayName()
	}
	return domain.DistinguishDeviceNames(names)
}
