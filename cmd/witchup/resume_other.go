//go:build !windows

package main

import (
	"errors"
	"io"
)

func resumeCommand([]string, string, string, io.Writer) error {
	return errors.New("same-device resume requires Windows")
}
