package main

import (
	"os"
	"syscall"
	"time"
)

// Diğer yazıcıları dışarıda tut. Okuma tamamlandığında imleç dosyanın sonundadır.
func kilitliAc(ad string) (*os.File, error) {
	yol, err := syscall.UTF16PtrFromString(ad)
	if err != nil {
		return nil, err
	}
	// Kısa süre çakışan yazıcıya kilit bırakılınca sırayı yeniden denetlet.
	const paylasimHatasi syscall.Errno = 32 // ERROR_SHARING_VIOLATION
	paylasim := uint32(syscall.FILE_SHARE_READ)
	if ad == haritaYolu {
		paylasim |= syscall.FILE_SHARE_DELETE
	}
	for bekle := time.Millisecond; ; bekle *= 2 {
		h, err := syscall.CreateFile(yol, syscall.GENERIC_READ|syscall.GENERIC_WRITE, paylasim, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
		if err == nil {
			return os.NewFile(uintptr(h), ad), nil
		}
		if err != paylasimHatasi || bekle > 512*time.Millisecond {
			return nil, err
		}
		time.Sleep(bekle)
	}
}
