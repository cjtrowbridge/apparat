// Resume complete ranges after interruption. Reject a short or corrupted
// response before marking a component available for import or sharing.
package modelstore

import (
	"context"
	"errors"
	"os"
	"path/filepath"
)

var ErrSpace = errors.New("insufficient staging capacity")
var ErrReservation = errors.New("staging reservation unavailable")

type Fetch func(context.Context, Layer, int64) ([]byte, error)
type Progress func(int64, int64)

func (s *Store) Receive(ctx context.Context, tag string, fetch Fetch, progress Progress) error {
	if !s.staging.TryLock() {
		return ErrUnavailable
	}
	defer s.staging.Unlock()
	err := s.receivePackage(ctx, tag, fetch, progress)
	if spaceFailure(err) {
		return ErrSpace
	}
	return err
}

func (s *Store) receivePackage(ctx context.Context, tag string, fetch Fetch, progress Progress) error {
	p := Lookup(tag)
	total := p.Size()
	if total <= 0 || !filepath.IsAbs(s.cache) {
		return ErrUnavailable
	}
	err := os.MkdirAll(s.cache, 0700)
	if err != nil {
		return err
	}
	dir, err := os.Lstat(s.cache)
	if err != nil || !dir.IsDir() || dir.Mode().Perm()&0077 != 0 {
		return ErrUnavailable
	}
	var done int64
	for _, l := range p.Layers() {
		if !s.available(l) {
			err = s.receive(ctx, l, fetch, func(n, _ int64) {
				progress(done+n, total)
			})
			if err != nil {
				return err
			}
		}
		done += l.Size
		progress(done, total)
	}
	return ctx.Err()
}

func (s *Store) receive(ctx context.Context, l Layer, fetch Fetch, progress Progress) error {
	path := filepath.Join(s.cache, l.name())
	part := path + ".partial"
	root, err := os.OpenRoot(s.cache)
	if err != nil {
		return err
	}
	defer func() {
		_ = root.Close()
	}()
	name := filepath.Base(part)
	info, err := root.Lstat(name)
	if err == nil && (!info.Mode().IsRegular() || info.Size() > l.Size) {
		return ErrUnavailable
	}
	f, err := root.OpenFile(name, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
	}()
	info, err = f.Stat()
	if err != nil {
		return err
	}
	offset := info.Size()
	if offset != l.Size {
		offset -= offset % Block
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	release, err := s.reserve(f, offset, l.Size)
	if err != nil {
		return err
	}
	defer release()
	for offset < l.Size {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		data, e := fetch(ctx, l, offset)
		if e != nil || int64(len(data)) != min(l.Size-offset, int64(Block)) {
			return ErrUnavailable
		}
		_, err = f.WriteAt(data, offset)
		if err != nil {
			return err
		}
		offset += int64(len(data))
		progress(offset, l.Size)
	}
	err = f.Sync()
	if err != nil {
		return err
	}
	verified, err := l.verify(ctx, part)
	if err != nil {
		if ctx.Err() == nil {
			_ = root.Remove(name)
		}
		return err
	}
	err = root.Rename(name, l.name())
	if err != nil {
		return err
	}
	verified.path = path
	s.remember(l, verified)
	return nil
}
