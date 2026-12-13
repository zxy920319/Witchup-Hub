//go:build !windows

package main

func protect([]byte, bool) ([]byte, error) { return nil, invalid }
