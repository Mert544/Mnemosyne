//go:build linux || darwin || freebsd || openbsd || netbsd || dragonfly

package main

import (
	"errors"
	"io"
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

// Unix'te kilit doğrudan METRO.html üzerindedir; rename açık dosyayla çalışır.
func haritaKilitAc() (*os.File, error) {
	return kilitliAc(haritaYolu)
}

// Kilitli dosyanın hâlâ güncel harita olup olmadığını denetle; değiştiyse
// tazele ile yeniden denenmesini iste.
func haritaIcerik(f *os.File) ([]byte, os.FileMode, bool, error) {
	eski, err := f.Stat()
	if err != nil {
		return nil, 0, false, err
	}
	simdi, err := os.Lstat(haritaYolu)
	if err != nil {
		return nil, 0, false, err
	}
	if !simdi.Mode().IsRegular() {
		return nil, 0, false, errors.New("Harita doğrudan bir dosya olmalı.")
	}
	if !os.SameFile(eski, simdi) {
		return nil, 0, true, nil
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, 0, false, err
	}
	return b, simdi.Mode().Perm(), false, nil
}

func renameDene(eski, yeni string) error {
	return os.Rename(eski, yeni)
}
