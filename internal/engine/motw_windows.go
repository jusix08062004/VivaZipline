//go:build windows

package engine

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// markFromInternet on Windows does not attach a Mark of the Web (:Zone.Identifier) stream
// and removes any existing :Zone.Identifier alternate data stream so Windows does not block
// downloaded files or show security warnings in File Properties.
func markFromInternet(path, _, _ string) {
	if !namedStreams(path) {
		return
	}
	if err := clearZoneID(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		logf("clear zone identifier: %s: %v", filepath.Base(path), err)
	}
}

func clearZoneID(path string) error {
	err := os.Remove(path + ":Zone.Identifier")
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// namedStreams says whether the drive holding path keeps alternate data streams. NTFS and
// ReFS do; FAT32 and exFAT don't, and Wine's drives would turn a stream into a stray file
// named "file:Zone.Identifier".
func namedStreams(path string) bool {
	root, err := syscall.UTF16PtrFromString(volumeRoot(filepath.Dir(path)))
	if err != nil {
		return false
	}
	var flags uint32
	r, _, _ := pGetVolumeInformationW.Call(uintptr(unsafe.Pointer(root)), 0, 0, 0, 0, uintptr(unsafe.Pointer(&flags)), 0, 0)
	return r != 0 && flags&fileNamedStreams != 0
}

const fileNamedStreams = 0x00040000
