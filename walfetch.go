//go:build windows

package main

// Copied from wal-g branch fix/wal-fetch-exdev-copy (internal/databases/postgres):
// wal_fetch_cross_device_windows.go and copyPrefetchedFile from wal_fetch_handler.go.
// utility.FastCopy is io.CopyBuffer with a pooled buffer; utility.LoggedClose is Close with logging.

import (
	"errors"
	"io"
	"os"

	"golang.org/x/sys/windows"
)

// isCrossDeviceError reports whether a rename failed because source and destination are on different volumes.
func isCrossDeviceError(err error) bool {
	return errors.Is(err, windows.ERROR_NOT_SAME_DEVICE)
}

// copyPrefetchedFile copies a prefetched WAL file that cannot be renamed across filesystems.
// Like rename, it replaces an existing dst.
func copyPrefetchedFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
	if err != nil {
		return err
	}
	_, err = io.CopyBuffer(out, in, make([]byte, 1<<20))
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	return err
}

// moveCached is the cache branch of HandleWALFetch: rename, and on a cross-volume error copy and remove the cached file.
// copied reports whether the copy path was taken.
func moveCached(prefetched, location string) (copied bool, err error) {
	err = os.Rename(prefetched, location)
	if isCrossDeviceError(err) {
		err = copyPrefetchedFile(prefetched, location)
		if err != nil {
			_ = os.Remove(location)
			return true, err // wal-g downloads from storage here
		}
		_ = os.Remove(prefetched)
		return true, nil
	}
	return false, err
}
