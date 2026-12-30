//go:build !windows

package main

func markDownload(string) error    { return nil }
func spaceFor(string, int64) error { return nil }
