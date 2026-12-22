// Bind a bounded frame to a single challenge and account-local display grant.
// The grant is independent of device and personal credentials.
package localclient

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"golang.org/x/sys/unix"
)

const version = 1
const limit = 16384
const lifetime = 8 * time.Second

var ErrPeer = errors.New("local client handshake failed")
var ErrFrame = errors.New("invalid local frame")
var ErrUnavailable = errors.New("local operation unavailable")

type Endpoint struct {
	Path         string
	Installation string
	Secret       [32]byte
}

func (e Endpoint) check() error {
	if e.Installation == "" || len(e.Installation) > 128 || e.Secret == [32]byte{} || !filepath.IsAbs(e.Path) || filepath.Clean(e.Path) != e.Path {
		return ErrPeer
	}
	dir := filepath.Dir(e.Path)
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil || resolved != dir {
		return ErrPeer
	}
	var stat unix.Stat_t
	err = unix.Lstat(dir, &stat)
	if err != nil || int(stat.Uid) != os.Geteuid() || stat.Mode&077 != 0 || stat.Mode&unix.S_IFMT != unix.S_IFDIR {
		return ErrPeer
	}
	return nil
}

func sameUser(conn *net.UnixConn) bool {
	return peerPID(conn) > 0
}
func peerPID(conn *net.UnixConn) int {
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0
	}
	var pid int
	err = raw.Control(func(fd uintptr) {
		cred, e := unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
		if e == nil && int(cred.Uid) == os.Geteuid() {
			pid = int(cred.Pid)
		}
	})
	if err != nil {
		return 0
	}
	return pid
}

type greeting struct {
	Version int
	Epoch   [16]byte
	Nonce   [32]byte
}

type command struct {
	Access   string
	Personal *personalRequest
	Display  *domain.DisplayEdit
	Method   string
	After    uint64
	Edit     *domain.WindowEdit
}

type result struct {
	Diagnostics *Diagnostics `json:",omitempty"`
	Grant       *sessionGrant
	Personal    *personalResult
	Preferences *domain.Preferences
	Services    []domain.Service
	Status      *domain.DesktopStatus
	Code        string
	Snapshot    domain.WindowSnapshot
}

func send(w io.Writer, data []byte) error {
	if len(data) > limit {
		return ErrFrame
	}
	frame := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
	frame = append(frame, data...)
	n, err := w.Write(frame)
	if err == nil && n != len(frame) {
		return io.ErrShortWrite
	}
	return err
}

func receive(r io.Reader) ([]byte, error) {
	var size [4]byte
	_, err := io.ReadFull(r, size[:])
	if err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(size[:])
	if n == 0 || n > limit {
		return nil, ErrFrame
	}
	b := make([]byte, n)
	_, err = io.ReadFull(r, b)
	return b, err
}

func (e Endpoint) proof(label string, challenge, data []byte) []byte {
	h := hmac.New(sha256.New, e.Secret[:])
	for _, part := range [][]byte{[]byte(label), []byte(e.Installation), challenge, data} {
		_, _ = h.Write(binary.BigEndian.AppendUint32(nil, uint32(len(part))))
		_, _ = h.Write(part)
	}
	return h.Sum(nil)
}

func (e Endpoint) write(w io.Writer, label string, challenge []byte, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return send(w, append(e.proof(label, challenge, data), data...))
}

func (e Endpoint) read(r io.Reader, label string, challenge []byte, v any) error {
	frame, err := receive(r)
	if err != nil {
		return err
	}
	if len(frame) <= sha256.Size || !hmac.Equal(frame[:sha256.Size], e.proof(label, challenge, frame[sha256.Size:])) {
		return ErrPeer
	}
	d := json.NewDecoder(bytes.NewReader(frame[sha256.Size:]))
	d.DisallowUnknownFields()
	err = d.Decode(v)
	if err != nil || d.Decode(new(any)) != io.EOF {
		return ErrFrame
	}
	return nil
}
