package main

import (
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"strings"
	"unsafe"
)

func closed(remove bool) error {
	h, e := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return e
	}
	defer windows.CloseHandle(h)
	var p windows.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for e = windows.Process32First(h, &p); e == nil; e = windows.Process32Next(h, &p) {
		n := strings.ToLower(windows.UTF16ToString(p.ExeFile[:]))
		if n == "aster.exe" || (!remove && (n == "hydra.exe" || n == "hydra-neo.exe" || n == "hydralauncher.exe" || n == "hydra launcher.exe")) {
			return fmt.Errorf("exit %s from the tray and retry", n)
		}
	}
	if e != windows.ERROR_NO_MORE_FILES {
		return e
	}
	return nil
}
func protocol() error {
	k, e := registry.OpenKey(registry.CLASSES_ROOT, `hydralauncher\shell\open\command`, registry.QUERY_VALUE)
	if e != nil {
		return errors.New("Hydra launch links are not registered. Start the installed Hydra Neo once, then exit and retry")
	}
	defer k.Close()
	s, _, e := k.GetStringValue("")
	if e != nil || s == "" {
		return errors.New("invalid Hydra URL registration")
	}
	fmt.Println("Windows Hydra link handler:", s)
	return nil
}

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
