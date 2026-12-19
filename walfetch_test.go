//go:build windows

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

const walSegmentSize = 16 << 20

func segment(last byte) []byte {
	b := make([]byte, walSegmentSize)
	for i := range b {
		b[i] = byte(i)
	}
	b[len(b)-1] = last
	return b
}

func volumes(t *testing.T) (cacheDir, pgWal string) {
	d, c := os.Getenv("RUNNER_TEMP"), os.Getenv("USERPROFILE")
	if d == "" || c == "" || filepath.VolumeName(d) == filepath.VolumeName(c) {
		t.Skipf("need two volumes: RUNNER_TEMP=%q USERPROFILE=%q", d, c)
	}
	cacheDir, err := os.MkdirTemp(d, "cache-")
	if err != nil {
		t.Fatal(err)
	}
	pgWal, err = os.MkdirTemp(c, "pg_wal-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(cacheDir); os.RemoveAll(pgWal) })
	return cacheDir, pgWal
}

func check(t *testing.T, prefetched, location string, want []byte) {
	t.Helper()
	copied, err := moveCached(prefetched, location)
	t.Logf("moveCached %s -> %s: copied=%v err=%v", prefetched, location, copied, err)
	if err != nil || !copied {
		t.Fatalf("want the copy path without error, got copied=%v err=%v", copied, err)
	}
	got, err := os.ReadFile(location)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("content differs: %d bytes, want %d", len(got), len(want))
	}
	if _, err := os.Stat(prefetched); !os.IsNotExist(err) {
		t.Fatalf("cached file must be removed, stat err=%v", err)
	}
	t.Logf("OK: %d bytes copied, cached file removed", len(got))
}

// D: cache -> C: pg_wal, destination does not exist.
func TestCopyAcrossVolumes(t *testing.T) {
	cacheDir, pgWal := volumes(t)
	want := segment(1)
	prefetched := filepath.Join(cacheDir, "000000010000000000000003")
	if err := os.WriteFile(prefetched, want, 0600); err != nil {
		t.Fatal(err)
	}
	check(t, prefetched, filepath.Join(pgWal, "RECOVERYXLOG"), want)
}

// RECOVERYXLOG left from the previous segment, larger than the new one: it must be replaced, not appended to.
func TestCopyAcrossVolumesReplacesExisting(t *testing.T) {
	cacheDir, pgWal := volumes(t)
	location := filepath.Join(pgWal, "RECOVERYXLOG")
	if err := os.WriteFile(location, make([]byte, walSegmentSize+4096), 0600); err != nil {
		t.Fatal(err)
	}
	want := segment(2)
	prefetched := filepath.Join(cacheDir, "000000010000000000000004")
	if err := os.WriteFile(prefetched, want, 0600); err != nil {
		t.Fatal(err)
	}
	check(t, prefetched, location, want)
}

// Same volume: plain rename, no copy.
func TestSameVolumeRenames(t *testing.T) {
	dir := t.TempDir()
	prefetched := filepath.Join(dir, "000000010000000000000005")
	if err := os.WriteFile(prefetched, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	copied, err := moveCached(prefetched, filepath.Join(dir, "RECOVERYXLOG"))
	t.Logf("same volume: copied=%v err=%v", copied, err)
	if err != nil || copied {
		t.Fatalf("want a plain rename, got copied=%v err=%v", copied, err)
	}
}
