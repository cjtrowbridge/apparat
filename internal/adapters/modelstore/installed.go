// Keep public installed revisions separate from the registry's moving tags.
// An approved local manifest is indexed by content and never supplied by a peer.
package modelstore

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

//go:embed installed.json
var installed []byte

var representations = map[string][]byte{}

func Manifest(key string) []byte {
	return bytes.Clone(representations[key])
}

func init() {
	for _, data := range [][]byte{index, installed} {
		var entries map[string]struct{ Manifest json.RawMessage }
		e := json.Unmarshal(data, &entries)
		if e != nil {
			panic(e)
		}
		for key, p := range entries {
			var b bytes.Buffer
			e = json.Compact(&b, p.Manifest)
			if e != nil {
				panic(e)
			}
			representations[key] = append(b.Bytes(), '\n')
		}
	}
	err := json.Unmarshal(installed, &packages)
	if err != nil {
		panic(err)
	}
}

func Key(tag, revision string) string {
	if revision == "" {
		return tag
	}
	key := tag + "@" + revision
	if len(revision) != 64 || Lookup(key).Digest != revision {
		return ""
	}
	return key
}

// Restrict alternate packages to live installed tags or completed peer copies.
func (s *Store) Select(installedTags map[string]string) (map[string]int64, map[string]string, []string) {
	offers := map[string]int64{}
	versions := map[string]string{}
	var checking []string
	for _, key := range s.Checking() {
		tag, revision, _ := strings.Cut(key, "@")
		if revision == "" || installedTags[tag] == revision {
			checking = append(checking, tag)
		}
	}
	for key, size := range s.Offers() {
		tag, revision, _ := strings.Cut(key, "@")
		if revision == "" {
			if versions[tag] == "" {
				offers[tag] = size
			}
			continue
		}
		if installedTags[tag] == revision {
			offers[tag] = size
			versions[tag] = revision
		}
	}
	return offers, versions, checking
}

// Release only newly received staging files when the provider has its own
// verified copy. Never remove a pre-existing cache file or a provider file.
func (s *Store) ReleaseStaging(ctx context.Context, key string, received map[string]bool) {
	for _, l := range Lookup(key).Layers() {
		if !received[l.Digest] || l.Size < 1<<20 {
			continue
		}
		p := filepath.Join(s.cache, l.name())
		s.mu.RLock()
		prior := s.files[l.Digest]
		s.mu.RUnlock()
		if prior.path != p || prior.info == nil {
			continue
		}
		for _, dir := range s.dirs {
			if !filepath.IsAbs(dir) || dir == s.cache {
				continue
			}
			v, err := l.verify(ctx, filepath.Join(dir, l.name()))
			if err != nil || os.SameFile(prior.info, v.info) {
				continue
			}
			s.remember(l, v)
			info, err := os.Lstat(p)
			if err == nil && unchanged(prior.info, info) {
				_ = os.Remove(p)
			}
			break
		}
	}
}

func (s *Store) Missing(key string) map[string]bool {
	missing := map[string]bool{}
	for _, l := range Lookup(key).Layers() {
		_, err := os.Lstat(filepath.Join(s.cache, l.name()))
		if os.IsNotExist(err) && !s.available(l) {
			missing[l.Digest] = true
		}
	}
	return missing
}
