// Reserve remaining component bytes on the destination filesystem before
// network transfer. KEEP_SIZE preserves the durable resume offset on restart.
package modelstore

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func spaceFailure(err error) bool {
	return errors.Is(err, unix.ENOSPC) || errors.Is(err, unix.EDQUOT)
}

func reserveComponent(file *os.File, start, end int64) (func(), error) {
	if start >= end {
		return func() {
		}, nil
	}
	fd := int(file.Fd())
	err := unix.Fallocate(fd, unix.FALLOC_FL_KEEP_SIZE, start, end-start)
	if err != nil {
		if spaceFailure(err) {
			return nil, ErrSpace
		}
		return nil, ErrReservation
	}
	return func() {
		info, e := file.Stat()
		if e == nil && info.Size() < end {
			_ = unix.Fallocate(fd, unix.FALLOC_FL_PUNCH_HOLE|unix.FALLOC_FL_KEEP_SIZE, info.Size(), end-info.Size())
		}
	}, nil
}
