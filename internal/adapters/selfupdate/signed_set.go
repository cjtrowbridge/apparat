// Authenticate platform pairs at the same immutable revision as verified.json.
// The signing trust anchor is bundled with the client, never downloaded.
package selfupdate

import (
	"context"
	"crypto/ed25519"
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"encoding/pem"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

//go:embed linux-public.pem
var linuxPublic []byte

type signedSet struct {
	Body      []byte
	Signature []byte
}

type component struct {
	SHA256 string
	Size   int64
}

type releaseSet struct {
	Format  string
	Version string
	Issued  int64
	Expires int64
	Schema  int
	API     int
	Files   map[string]component
}

func pinnedKey() ed25519.PublicKey {
	block, _ := pem.Decode(linuxPublic)
	if block == nil {
		return nil
	}
	value, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil
	}
	key, _ := value.(ed25519.PublicKey)
	return key
}

func atLeast(candidate, minimum string) bool {
	if !releaseNumber.MatchString(candidate) || !releaseNumber.MatchString(minimum) {
		return false
	}
	a, b := strings.Split(candidate, "."), strings.Split(minimum, ".")
	for i := range a {
		x, _ := strconv.Atoi(a[i])
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return true
}

func (c *Client) verifySet(ctx context.Context, r Release) error {
	resp, err := c.request(ctx, c.Raw+"/"+r.Revision+"/releases/linux/manifest.json")
	if err != nil {
		return err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32769))
	if err != nil || len(data) > 32768 {
		return ErrMetadata
	}
	return c.verifyCatalog(data, r)
}

func (c *Client) verifyCatalog(data []byte, r Release) error {
	var envelope signedSet
	err := json.Unmarshal(data, &envelope)
	key := c.releaseKey
	if key == nil {
		key = pinnedKey()
	}
	if err != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, envelope.Body, envelope.Signature) {
		return ErrVerification
	}
	var set releaseSet
	err = json.Unmarshal(envelope.Body, &set)
	if err != nil || set.Format != "apparat-linux-set-v1" || set.Version != r.Version || set.Schema != 43 || set.API != 1 {
		return ErrMetadata
	}
	now := time.Now().Unix()
	if set.Issued > now || set.Expires <= now || set.Issued < set.Expires-90*86400 || len(set.Files) != 4 {
		return ErrMetadata
	}
	if !atLeast(set.Version, "0.2.1") || !atLeast(set.Version, domain.ReleaseVersion()) {
		return ErrMetadata
	}
	for _, arch := range []string{"amd64", "arm64"} {
		for _, program := range []string{"apparat", "apparatd"} {
			f := set.Files["linux/"+arch+"/"+program]
			if !hexDigest.MatchString(f.SHA256) || f.Size <= 0 || f.Size > MaxBinaryBytes {
				return ErrMetadata
			}
		}
	}
	target, ok := set.Files["linux/"+c.Arch+"/"+c.program()]
	if !ok || target.SHA256 != r.SHA256 {
		return ErrVerification
	}
	return nil
}

// NewPinnedClient binds one immutable trust anchor supplied by the composition
// root. Production uses NewClient and the embedded Linux public key.
func NewPinnedClient(key ed25519.PublicKey) *Client {
	c := NewClient()
	c.releaseKey = append(ed25519.PublicKey{}, key...)
	return c
}

// VerifiedDisplay checks the actual kernel peer executable against the signed
// release alongside this daemon. No client-supplied path or PID is accepted.
func VerifiedDisplay(pid int) bool {
	if runtime.GOOS != "linux" || pid <= 0 {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	dir := filepath.Dir(exe)
	path := filepath.Join(dir, "manifest.json")
	_, err = os.Lstat(path)
	if os.IsNotExist(err) {
		path = filepath.Join(dir, "apparat-release.json")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 32768 {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 32768 {
		return false
	}
	peer := "/proc/" + strconv.Itoa(pid) + "/exe"
	digest, err := Digest(peer)
	if err != nil {
		return false
	}
	return NewClient().verifyCatalog(data, Release{Version: domain.ReleaseVersion(), SHA256: digest}) == nil
}
