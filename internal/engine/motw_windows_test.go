//go:build windows

package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMarkFromInternetDoesNotAddAndClearsZoneIdentifier(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "sample.exe")
	if err := os.WriteFile(filePath, []byte("MZtest"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !namedStreams(filePath) {
		t.Skip("filesystem does not support NTFS alternate data streams")
	}

	// 1. Calling markFromInternet on a fresh file must not create :Zone.Identifier.
	markFromInternet(filePath, "https://example.com/sample.exe", "https://example.com/")
	if _, err := os.Stat(filePath + ":Zone.Identifier"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no :Zone.Identifier stream after markFromInternet, got err=%v", err)
	}

	// 2. If a :Zone.Identifier stream already exists, markFromInternet must clear it.
	if err := os.WriteFile(filePath+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	markFromInternet(filePath, "https://example.com/sample.exe", "https://example.com/")
	if _, err := os.Stat(filePath + ":Zone.Identifier"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected :Zone.Identifier stream to be removed, got err=%v", err)
	}
}
