//go:build linux || darwin || freebsd || openbsd || netbsd || dragonfly

package main

import (
	"os"
	"syscall"
)

// Eski Python yazıcısı ile aynı dosya kilidini kullan. Close kilidi bırakır.
func kilitliAc(ad string) (*os.File, error) {
	f, err := os.OpenFile(ad, os.O_RDWR|os.O_APPEND, 0)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
