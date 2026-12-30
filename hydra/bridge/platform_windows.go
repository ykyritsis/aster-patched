package main

import (
	"errors"
	"golang.org/x/sys/windows"
	"os"
)

// Apply the internet zone on filesystems supporting alternate data streams.
// Never put a signed download URL into metadata.
func markDownload(path string) error {
	err := os.WriteFile(path+":Zone.Identifier", []byte("[ZoneTransfer]\r\nZoneId=3\r\n"), 0600)
	if errors.Is(err, windows.ERROR_INVALID_NAME) || errors.Is(err, windows.ERROR_NOT_SUPPORTED) || errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return nil
	}
	return err
}
func spaceFor(path string, bytes int64) error {
	p, e := windows.UTF16PtrFromString(path)
	if e != nil {
		return e
	}
	var available uint64
	if e = windows.GetDiskFreeSpaceEx(p, &available, nil, nil); e != nil {
		return e
	}
	if available < uint64(max(bytes, 0))+(128<<20) {
		return errors.New("Insufficient space on the destination drive")
	}
	return nil
}
