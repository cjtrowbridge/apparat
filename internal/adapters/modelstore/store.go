// Serve only content identified by the embedded public package index.
// The lookup never accepts a caller path. Verify file identity on every range.
package modelstore

import (
	"cmp"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

//go:embed packages.json
var index []byte

const Block = 2 << 20

var ErrUnavailable = errors.New("verified model component unavailable")

type Layer struct {
	MediaType, Digest string
	Size              int64
}
type Package struct {
	Digest   string
	Manifest struct {
		Config Layer
		Layers []Layer
	}
}

var packages = func() map[string]Package {
	var v map[string]Package
	err := json.Unmarshal(index, &v)
	if err != nil {
		panic(err)
	}
	return v
}()

func Lookup(tag string) Package {
	return packages[tag]
}

func (p Package) Layers() []Layer {
	return append([]Layer{p.Manifest.Config}, p.Manifest.Layers...)
}

func (p Package) Size() int64 {
	var total int64
	for _, l := range p.Layers() {
		total += l.Size
	}
	return total
}

func (l Layer) name() string {
	return strings.Replace(l.Digest, ":", "-", 1)
}

type file struct {
	path string
	info os.FileInfo
}
type Store struct {
	staging  sync.Mutex
	reserve  func(*os.File, int64, int64) (func(), error)
	cache    string
	dirs     []string
	mu       sync.RWMutex
	files    map[string]file
	checking map[string]bool
	slots    chan struct{}
}

func New(cache string, sources ...string) *Store {
	cache = filepath.Join(cache, "model-blobs")
	return &Store{reserve: reserveComponent, cache: cache, dirs: append(slices.Clone(sources), cache), files: map[string]file{}, slots: make(chan struct{}, 2)}
}

func (l Layer) open(path string) (*os.File, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != l.Size {
		return nil, ErrUnavailable
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		_ = f.Close()
		return nil, ErrUnavailable
	}
	return f, nil
}

func unchanged(a, b os.FileInfo) bool {
	return os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

func (s *Store) open(l Layer) (*os.File, error) {
	s.mu.RLock()
	saved := s.files[l.Digest]
	s.mu.RUnlock()
	if saved.info == nil {
		return nil, ErrUnavailable
	}
	f, err := l.open(saved.path)
	if err != nil {
		return nil, err
	}
	current, err := f.Stat()
	if err != nil || !unchanged(saved.info, current) {
		_ = f.Close()
		return nil, ErrUnavailable
	}
	return f, nil
}

func (l Layer) verify(ctx context.Context, path string) (file, error) {
	f, err := l.open(path)
	if err != nil {
		return file{}, err
	}
	defer func() {
		_ = f.Close()
	}()
	start, err := f.Stat()
	if err != nil {
		return file{}, err
	}
	hash := sha256.New()
	for ctx.Err() == nil {
		_, err = io.CopyN(hash, f, 4<<20)
		if err == io.EOF {
			break
		}
		if err != nil {
			return file{}, err
		}
	}
	end, err := f.Stat()
	if err != nil || ctx.Err() != nil || !unchanged(start, end) || "sha256:"+hex.EncodeToString(hash.Sum(nil)) != l.Digest {
		return file{}, ErrUnavailable
	}
	return file{path, end}, nil
}

func (s *Store) remember(l Layer, v file) {
	s.mu.Lock()
	s.files[l.Digest] = v
	s.mu.Unlock()
}

func (s *Store) available(l Layer) bool {
	f, err := s.open(l)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

func (s *Store) Scan(ctx context.Context) {
	s.ScanOffers(ctx, func() {})
}

// Announce possible local matches before hashing. Only fully authenticated
// packages become offers, and a large package cannot delay smaller ones.
func (s *Store) ScanOffers(ctx context.Context, notify func()) {
	pending := map[string]bool{}
	for tag, p := range packages {
		if s.candidate(p) {
			pending[tag] = true
		}
	}
	tags := slices.SortedFunc(maps.Keys(packages), func(a, b string) int {
		return cmp.Compare(packages[a].Size(), packages[b].Size())
	})
	s.mu.Lock()
	s.checking = pending
	s.mu.Unlock()
	if len(pending) > 0 {
		notify()
	}
	for _, tag := range tags {
		p := packages[tag]
		for _, l := range p.Layers() {
			if ctx.Err() != nil || s.available(l) {
				continue
			}
			for _, dir := range s.dirs {
				if !filepath.IsAbs(dir) {
					continue
				}
				v, err := l.verify(ctx, filepath.Join(dir, l.name()))
				if err == nil {
					s.remember(l, v)
					break
				}
			}
		}
		s.mu.Lock()
		announced := s.checking[tag]
		delete(s.checking, tag)
		s.mu.Unlock()
		if announced {
			notify()
		}
	}
}

func (s *Store) Checking() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Sorted(maps.Keys(s.checking))
}

func (s *Store) candidate(p Package) bool {
	needed := false
	for _, l := range p.Layers() {
		if s.available(l) {
			continue
		}
		found := false
		for _, dir := range s.dirs {
			if filepath.IsAbs(dir) {
				info, err := os.Lstat(filepath.Join(dir, l.name()))
				if err == nil && info.Mode().IsRegular() && info.Size() == l.Size {
					found = true
					break
				}
			}
		}
		if !found {
			return false
		}
		needed = true
	}
	return needed
}

func (s *Store) Offers() map[string]int64 {
	out := map[string]int64{}
	for tag, p := range packages {
		ok := true
		for _, l := range p.Layers() {
			if !s.available(l) {
				ok = false
				break
			}
		}
		if ok {
			out[tag] = p.Size()
		}
	}
	return out
}

func (s *Store) Read(tag, digest string, offset int64) ([]byte, error) {
	select {
	case s.slots <- struct{}{}:
		defer func() {
			<-s.slots
		}()
	default:
		return nil, ErrUnavailable
	}
	for _, l := range Lookup(tag).Layers() {
		if digest != l.Digest || offset < 0 || offset >= l.Size || offset%Block != 0 {
			continue
		}
		f, err := s.open(l)
		if err != nil {
			return nil, err
		}
		defer func() {
			_ = f.Close()
		}()
		b := make([]byte, min(int64(Block), l.Size-offset))
		_, err = f.ReadAt(b, offset)
		return b, err
	}
	return nil, ErrUnavailable
}
