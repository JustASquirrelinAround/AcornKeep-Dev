//go:build !linux

package main

import (
	"errors"
	"io"
)

func runScan([]string, io.Writer) error {
	return errors.New("Run the scan on the Linux machine you want to document.")
}
