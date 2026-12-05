//go:build !windows && !linux && !darwin

package engine

func bindToInterface(fd uintptr, i netIf) error { return nil }
