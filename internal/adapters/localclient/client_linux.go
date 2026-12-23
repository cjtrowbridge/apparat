// Authenticate the expected owner before sending any display data.
// Reopen a short-lived watch on timeout without replaying mutations.
package localclient

import (
	"context"
	"crypto/rand"
	"net"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (e Endpoint) ReadWindow(ctx context.Context) (domain.WindowSnapshot, error) {
	return e.call(ctx, command{Method: "read"})
}

func (e Endpoint) ChangeWindow(ctx context.Context, edit domain.WindowEdit) (domain.WindowSnapshot, error) {
	return e.call(ctx, command{Method: "change", Edit: &edit})
}

func (e Endpoint) WatchWindow(ctx context.Context, after uint64) (domain.WindowSnapshot, error) {
	return e.call(ctx, command{Method: "watch", After: after})
}

func (e Endpoint) call(ctx context.Context, r command) (domain.WindowSnapshot, error) {
	var empty domain.WindowSnapshot
	for {
		err := e.check()
		if err != nil {
			return empty, err
		}
		reply, err := e.exchange(ctx, r)
		if err != nil {
			if ctx.Err() != nil {
				return empty, ctx.Err()
			}
			return empty, err
		}
		switch reply.Code {
		case "ok":
			return reply.Snapshot, nil
		case "resume":
			if r.Method != "watch" {
				return empty, ErrFrame
			}
		case "unknown":
			return empty, domain.ErrDisplayUnknown
		case "conflict":
			return empty, domain.ErrWindowConflict
		case "invalid":
			return empty, domain.ErrWindowInvalid
		default:
			return empty, ErrUnavailable
		}
	}
}

func (e Endpoint) exchange(ctx context.Context, r command) (result, error) {
	return e.request(ctx, r, nil, nil)
}
func (e Endpoint) request(ctx context.Context, r command, control *net.Conn, update func(event)) (result, error) {
	var empty result
	d := net.Dialer{Timeout: time.Second}
	c, err := d.DialContext(ctx, "unix", e.Path)
	if err != nil {
		return empty, err
	}
	defer func() {
		if control == nil || *control == nil {
			_ = c.Close()
		}
	}()
	if !sameUser(c.(*net.UnixConn)) {
		return empty, ErrPeer
	}
	stop := context.AfterFunc(ctx, func() {
		_ = c.Close()
	})
	defer stop()
	duration := lifetime
	if r.Method == "prepare-upgrade" {
		duration = 55 * time.Second
	} else if control != nil {
		duration = 3 * time.Minute
	} else if r.Personal != nil {
		duration = 95 * time.Second
		if r.Personal.Action == "receive-identity" || r.Personal.Action == "pair" {
			duration = 8*time.Minute + 5*time.Second
		}
	}
	_ = c.SetDeadline(time.Now().Add(duration))
	var nonce [32]byte
	_, _ = rand.Read(nonce[:])
	err = send(c, nonce[:])
	if err != nil {
		return empty, err
	}
	var hello greeting
	err = e.read(c, "hello", nonce[:], &hello)
	if err != nil || hello.Version != version {
		return empty, ErrPeer
	}
	body := r.Personal
	r.Personal = nil
	err = e.write(c, "request", hello.Nonce[:], r)
	if err != nil {
		return empty, err
	}
	var reply result
	if body != nil {
		err = e.writePersonal(c, hello, "input", body)
		if err != nil {
			return empty, err
		}
		if update != nil {
			return empty, e.notices(ctx, c, hello, update)
		}
		var response personalResult
		err = e.readPersonal(c, hello, "output", &response)
		return result{Personal: &response}, err
	}
	err = e.read(c, "result", hello.Nonce[:], &reply)
	if control != nil && err == nil && reply.Grant != nil {
		_ = c.SetDeadline(time.Time{})
		*control = c
	}
	return reply, err
}

func (e Endpoint) PrepareUpgrade(ctx context.Context) error {
	_, err := e.call(ctx, command{Method: "prepare-upgrade"})
	return err
}

// Diagnostics is returned only over the private service channel. Never log it.
type Diagnostics struct {
	Address string `json:"address"`
	Token   string `json:"token,omitempty"`
}

func (e Endpoint) Diagnostics(ctx context.Context, issue bool) (Diagnostics, error) {
	err := e.check()
	if err != nil {
		return Diagnostics{}, err
	}
	request := command{Method: "api-address"}
	if issue {
		request = command{Method: "api-token"}
	}
	reply, err := e.exchange(ctx, request)
	if err != nil || reply.Code != "ok" || reply.Diagnostics == nil || reply.Diagnostics.Address == "" || (reply.Diagnostics.Token != "") != issue {
		return Diagnostics{}, ErrUnavailable
	}
	return *reply.Diagnostics, nil
}
