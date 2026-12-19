// Prints the error os.Rename returns on Windows when source and destination are on different volumes.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// ERROR_NOT_SAME_DEVICE from golang.org/x/sys/windows.
const errorNotSameDevice = syscall.Errno(17)

func probe(fromDir, toDir string) bool {
	src := filepath.Join(fromDir, "probe-src")
	dst := filepath.Join(toDir, "probe-dst")
	if err := os.WriteFile(src, []byte("probe"), 0o600); err != nil {
		fmt.Println("write:", err)
		return false
	}
	err := os.Rename(src, dst)
	var errno syscall.Errno
	errors.As(err, &errno)
	fmt.Printf("rename %s -> %s\n", src, dst)
	fmt.Printf("  err   = %v\n", err)
	fmt.Printf("  %%#v   = %#v\n", err)
	fmt.Printf("  errno = %d\n", uint32(errno))
	fmt.Printf("  errors.Is(err, ERROR_NOT_SAME_DEVICE) = %v\n", errors.Is(err, errorNotSameDevice))
	fmt.Printf("  errors.Is(err, syscall.EXDEV)        = %v\n", errors.Is(err, syscall.EXDEV))
	return errors.Is(err, errorNotSameDevice)
}

func main() {
	d := os.Getenv("RUNNER_TEMP") // D: on GitHub Windows runners
	c := os.Getenv("USERPROFILE") // C: on GitHub Windows runners
	fmt.Printf("RUNNER_TEMP=%s (%s)  USERPROFILE=%s (%s)\n", d, filepath.VolumeName(d), c, filepath.VolumeName(c))
	if filepath.VolumeName(d) == filepath.VolumeName(c) {
		fmt.Println("both directories are on the same volume, nothing to probe")
		os.Exit(2)
	}
	ok1 := probe(d, c)
	ok2 := probe(c, d)
	if !ok1 || !ok2 {
		os.Exit(1)
	}
}
