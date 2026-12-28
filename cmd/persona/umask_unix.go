//go:build !windows

package main

import "syscall"

// privateFiles keeps the database unreadable to other users of the machine.
func privateFiles() { syscall.Umask(0o077) }
