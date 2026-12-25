// Coordinates the local confirmation, scoped TLS request and durable worker registration.
// Discovery supplies an address. The user verifies the fingerprint through the worker console.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func (node *Runtime) ClaimWorker(ctx context.Context, network, host string, setup, review identity.Dialog) (string, error) {
	if !node.claimMu.TryLock() {
		return "", errors.New("another identity operation is in progress. Try again")
	}
	defer node.claimMu.Unlock()
	if node.Personal == nil || !node.Keys.SetupHostname(setup) {
		return "", errors.New("identity setup is required to claim this worker")
	}
	return node.authenticateWorker(ctx, network, host, review)
}

func (node *Runtime) authenticateWorker(ctx context.Context, network, host string, dialog identity.Dialog) (string, error) {
	_, _, err := node.Personal.Credentials(node.Keys.Public())
	if err != nil {
		return "", errors.New("unlock your saved Apparat identity to connect")
	}
	address, err := node.resolvePeer(ctx, network, host)
	if err != nil {
		return "", err
	}
	node.mu.Lock()
	db := node.database
	node.mu.Unlock()
	if db == nil {
		return "", errors.New("local database unavailable")
	}
	pin, err := db.WorkerPin(ctx, host, address)
	if err != nil {
		return "", err
	}
	observed, err := httpapi.ProbeWorker(ctx, address)
	if err != nil {
		return "", err
	}
	retired, err := db.RetiredPin(ctx, observed)
	if err != nil || retired {
		return "", errors.New("cannot reconnect a retired worker identity")
	}
	if pin != "" && pin != observed {
		err = node.reviewReplacement(ctx, dialog, pin, observed, address)
		if err != nil {
			return "", err
		}
		return "Updated the approved worker identity.", nil
	}
	if pin == "" {
		message := "Compare the worker fingerprint from installation with the one presented by " + host + ":\n" + observed + "\nConnect with your saved Apparat identity?"
		if !approveTrust(dialog, "Authenticate "+host, message) {
			return "", domain.ErrWorkerDeclined
		}
		pin = observed
	}
	client, err := httpapi.OpenWorker(ctx, address, pin, node.Personal, node.Keys)
	if err != nil {
		return "", err
	}
	err = db.SaveWorkerAccess(ctx, host, address, client.Worker, client.Access)
	if err != nil {
		return "", err
	}
	node.mu.Lock()
	if node.serviceManager != nil {
		node.serviceManager.notify()
	}
	node.mu.Unlock()
	node.RequestSync()
	if client.Access.Admin {
		workers, lookupErr := node.KnownWorkers(ctx)
		if lookupErr == nil {
			_, _ = client.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: membershipFor(client.Access.Cluster, workers)})
		}
	}
	if client.Access.Admin {
		return "Connected as a cluster administrator.", nil
	}
	if client.Access.Admission == "approved" {
		return "Connected with your approved user identity.", nil
	}
	return "Your user identity is awaiting administrator approval.", nil
}

func nativeQuestion(dialog identity.Dialog, op, title, message string, options ...string) (string, bool) {
	body, _ := json.Marshal(map[string]any{"Op": op, "Title": title, "Message": message, "Options": options})
	var answer *string
	err := json.Unmarshal([]byte(dialog(string(body))), &answer)
	if err != nil || answer == nil {
		return "", false
	}
	return *answer, true
}

func (node *Runtime) EditScreenName(ctx context.Context, dialog identity.Dialog) {
	if node.Personal == nil || !node.claimMu.TryLock() {
		return
	}
	defer node.claimMu.Unlock()
	profile, _, err := node.Personal.Credentials(node.Keys.Public())
	if err != nil {
		nativeQuestion(dialog, "notice", "Personal identity", "Unlock your personal and device identities first.")
		return
	}
	name, ok := nativeQuestion(dialog, "text", "Edit screen name", "Current screen name: "+profile.Profile.Name)
	if !ok {
		return
	}
	err = node.Personal.Rename(name)
	if err == nil {
		var binding identity.SignedBinding
		profile, binding, err = node.Personal.Credentials(node.Keys.Public())
		node.mu.Lock()
		if err == nil && node.database != nil {
			err = node.database.RememberDevice(ctx, profile, binding)
			if err == nil && node.serviceManager != nil {
				node.serviceManager.notify()
			}
		}
		node.mu.Unlock()
	}
	if err != nil {
		nativeQuestion(dialog, "notice", "Personal identity", err.Error())
	}
}

func (node *Runtime) KnownWorkers(ctx context.Context) ([]domain.ClusterDevice, error) {
	workers, err := node.WorkerDirectory(ctx)
	return domain.ActiveWorkers(workers), err
}

func (node *Runtime) WorkerDirectory(ctx context.Context) ([]domain.ClusterDevice, error) {
	node.mu.Lock()
	defer node.mu.Unlock()
	if node.database == nil {
		return nil, domain.ErrUnavailable
	}
	if node.Personal == nil {
		return nil, nil
	}
	user := node.Personal.Fingerprint()
	rows, err := node.database.WorkerSummaries(ctx, user, identity.Fingerprint(node.Keys.Public()))
	for i, w := range rows {
		// Preserve the registration for a fresh login, even if local
		// cleanup failed or an older sync reply arrived after denial.
		if node.workerAccess[user+"/"+w.Fingerprint].denied {
			rows[i] = domain.ClusterDevice{
				AccessDenied: true,
				Fingerprint:  w.Fingerprint, Host: w.Host, Address: w.Address, Alternate: w.Alternate,
				Cluster: w.Cluster, Paused: w.Paused, Joining: w.Joining, ParticipationPending: w.ParticipationPending,
			}
			continue
		}
		path, known := node.workerPaths.Load(user + "/" + w.Fingerprint)
		if known {
			sample := path.(workerPath)
			rows[i].Path = sample.name
			rows[i].LoginMicros = sample.micros
			rows[i].LoginRelays = sample.relays
		}
		status, present := node.peerInference.Load(user + "/" + w.Fingerprint)
		if present {
			v := status.(domain.InferenceStatus)
			rows[i].Incompatible = v.Incompatible
			if !v.Incompatible {
				rows[i].Inference = &v
			}
		}
		if !rows[i].Incompatible && (!present || rows[i].Inference.OfflineSince != 0) {
			node.restoreTransferDisplay(ctx, user, &rows[i])
		}
		cached, ok := node.peerInventory.Load(user + "/" + w.Fingerprint)
		if ok {
			v := cached.(domain.WorkerInventory)
			rows[i].Inventory = &v
		}
	}
	return rows, err
}

func (n *Runtime) CheckWorker(ctx context.Context, id string, dialog identity.Dialog) {
	rows, err := n.KnownWorkers(ctx)
	if err != nil {
		return
	}
	for _, worker := range rows {
		if worker.Fingerprint != id {
			continue
		}
		client, err := n.openSavedWorker(ctx, worker)
		if err != nil {
			var change *httpapi.ChangedWorker
			if errors.As(err, &change) {
				err = n.reviewReplacement(ctx, dialog, id, change.Presented, change.Address)
				if err != nil {
					nativeQuestion(dialog, "notice", "Worker trust", err.Error())
				}
				return
			}
			nativeQuestion(dialog, "notice", worker.DisplayName(), "Could not authenticate at the saved address. Use discovery to reconnect if the worker moved.")
			return
		}
		access, err := client.WhoAmI(ctx)
		if err != nil || access.Cluster != worker.Cluster || access.User != n.Personal.Fingerprint() {
			nativeQuestion(dialog, "notice", worker.DisplayName(), "The worker did not confirm access for this user and cluster.")
			return
		}
		status := "The worker confirmed your approved user access."
		if access.Admin {
			status = "The worker confirmed your administrator access."
		}
		nativeQuestion(dialog, "notice", worker.DisplayName(), status)
		return
	}
}

func (node *Runtime) resolvePeer(ctx context.Context, network, host string) (string, error) {
	if network == "manual-endpoint" {
		endpoints, err := endpointAddresses(ctx, host)
		if err != nil {
			return "", err
		}
		return endpoints[0], nil
	}
	if node.ResolvePeer != nil {
		return node.ResolvePeer(ctx, network, host)
	}
	return discovery.ResolveWorker(ctx, network, host)
}

func (n *Runtime) openSavedWorker(ctx context.Context, worker domain.ClusterDevice) (*httpapi.WorkerClient, error) {
	client, err := n.openWorkerPaths(ctx, worker)
	if err == nil {
		if client.Access.Cluster != worker.Cluster || client.Access.User != n.Personal.Fingerprint() {
			return nil, errors.New("unexpected worker cluster or user")
		}
		return client, nil
	}
	var changed *httpapi.ChangedWorker
	if !domain.ContactInterrupted(err) || errors.As(err, &changed) || errors.Is(err, httpapi.ErrDenied) {
		return nil, err
	}
	resolver := n.ResolveSaved
	if resolver == nil {
		resolver = discovery.ResolveSaved
	}
	contactErr := err
	address, err := resolver(ctx, worker.Host, worker.Address)
	if err != nil {
		return nil, errors.Join(contactErr, err)
	}
	reads := n.beginWorkerReads()
	started := time.Now()
	client, err = httpapi.OpenWorker(ctx, address, worker.Fingerprint, n.Personal, n.Keys, &n.observations)
	elapsed := time.Since(started)
	if err != nil {
		return nil, err
	}
	if client.Access.Cluster != worker.Cluster || client.Access.User != n.Personal.Fingerprint() {
		return nil, errors.New("unexpected worker cluster or user")
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.database == nil {
		return nil, domain.ErrUnavailable
	}
	err = n.database.MoveWorkerAddress(ctx, worker, client.Access, address)
	if err != nil {
		return nil, err
	}
	reads.recordPathLocked(client, "LAN", elapsed, 0)
	if n.serviceManager != nil {
		n.serviceManager.notify()
	}
	return client, nil
}

func (n *Runtime) ScreenName() string {
	if n.Personal == nil {
		return ""
	}
	return n.Personal.ScreenName()
}
