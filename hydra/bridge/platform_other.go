//go:build !windows

package main

import "errors"

func closed(bool) error            { return errors.New("Windows required") }
func protocol() error              { return errors.New("Windows required") }
func markDownload(string) error    { return nil }
func spaceFor(string, int64) error { return nil }
