// Publish one ephemeral display capability while an owner holds the root lock.
// The endpoint file is private and never contains a cluster or personal key.
package localclient

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"golang.org/x/sys/unix"
)

const locator = "client-v1.json"

func installation(root string) string {
	digest := sha256.Sum256([]byte(root))
	return hex.EncodeToString(digest[:])
}

func Discover(root string) (Endpoint, error) {
	var empty Endpoint
	path := filepath.Join(root, locator)
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return empty, ErrUnavailable
	}
	f := os.NewFile(uintptr(fd), path)
	defer func() {
		_ = f.Close()
	}()
	var stat unix.Stat_t
	err = unix.Fstat(fd, &stat)
	if err != nil || stat.Mode&unix.S_IFMT != unix.S_IFREG || stat.Mode&077 != 0 || int(stat.Uid) != os.Geteuid() || stat.Size > 4096 {
		return empty, ErrPeer
	}
	data, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil || len(data) > 4096 {
		return empty, ErrPeer
	}
	var e Endpoint
	err = json.Unmarshal(data, &e)
	if err != nil || filepath.Dir(e.Path) != root || e.Installation != installation(root) || e.check() != nil {
		return empty, ErrPeer
	}
	return e, nil
}

// Publish is called only after the daemon acquires the exclusive runtime lock.
func Publish(ctx context.Context, root string, service domain.WindowService) (*Server, error) {
	var random [8]byte
	_, _ = rand.Read(random[:])
	e := Endpoint{Path: filepath.Join(root, "c-"+hex.EncodeToString(random[:])+".sock"), Installation: installation(root)}
	_, _ = rand.Read(e.Secret[:])
	server, err := Listen(ctx, e, service)
	if err != nil {
		return nil, err
	}
	err = writeLocator(root, e)
	if err != nil {
		server.Close()
		return nil, err
	}
	server.locator = filepath.Join(root, locator)
	return server, nil
}

func writeLocator(root string, e Endpoint) error {
	f, err := os.CreateTemp(root, ".client-")
	if err != nil {
		return err
	}
	defer func() {
		_ = os.Remove(f.Name())
	}()
	err = json.NewEncoder(f).Encode(e)
	err = errors.Join(err, f.Close())
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(root, locator))
}

func (e Endpoint) Status(ctx context.Context) (domain.DesktopStatus, error) {
	var empty domain.DesktopStatus
	err := e.check()
	if err != nil {
		return empty, err
	}
	reply, err := e.exchange(ctx, command{Method: "status"})
	if err != nil {
		return empty, err
	}
	if reply.Code != "ok" || reply.Status == nil {
		return empty, ErrUnavailable
	}
	return *reply.Status, nil
}
