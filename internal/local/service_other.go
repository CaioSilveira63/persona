//go:build !linux && !darwin

package local

import "errors"

var errSystem = errors.New("persona install works on macOS and Linux only; use Docker here")

func startService(string, string) error { return errSystem }

func stopService() error { return errSystem }

func logHint(string) string { return "" }
