package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Diğer yazıcıları dışarıda tut. Yazma Unix'teki O_APPEND gibi her zaman
// dosya sonuna gider; okuma baştan başlar.
func kilitliAc(ad string) (*os.File, error) {
	yol, err := syscall.UTF16PtrFromString(ad)
	if err != nil {
		return nil, err
	}
	// Kısa süre çakışan yazıcıya kilit bırakılınca sırayı yeniden denetlet.
	for bekle := time.Millisecond; ; bekle *= 2 {
		h, err := syscall.CreateFile(yol, syscall.GENERIC_READ|syscall.FILE_APPEND_DATA, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
		if err == nil {
			return os.NewFile(uintptr(h), ad), nil
		}
		if err != hataPaylasim || bekle > 512*time.Millisecond {
			return nil, err
		}
		time.Sleep(bekle)
	}
}

const (
	hataPaylasim syscall.Errno = 32 // ERROR_SHARING_VIOLATION
)

// Windows'ta açık hedef dosyanın üzerine MoveFileEx ile yazılamaz. Bu yüzden
// METRO.html kilidi geçici dizindeki ayrı bir dosyada tutulur; hedef kulp
// rename sırasında açık olmaz.
func haritaKilitAc() (*os.File, error) {
	abs, err := filepath.Abs(haritaYolu)
	if err != nil {
		return nil, err
	}
	kilitYolu := filepath.Join(os.TempDir(), "mnemosyne-harita-"+iz(strings.ToLower(abs))+".kilit")
	yol, err := syscall.UTF16PtrFromString(kilitYolu)
	if err != nil {
		return nil, err
	}
	for bekle := time.Millisecond; ; bekle *= 2 {
		h, err := syscall.CreateFile(yol, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
		if err == nil {
			return os.NewFile(uintptr(h), kilitYolu), nil
		}
		if err != hataPaylasim || bekle > 512*time.Millisecond {
			return nil, err
		}
		time.Sleep(bekle)
	}
}

// Kilitliyken haritanın güncel içeriğini ve izinlerini oku. Yan kilit
// dosyasında olduğumuz için ayrıca inode tazeleme denetimi gerekmez.
func haritaIcerik(*os.File) ([]byte, os.FileMode, bool, error) {
	simdi, err := os.Lstat(haritaYolu)
	if err != nil {
		return nil, 0, false, err
	}
	if !simdi.Mode().IsRegular() {
		return nil, 0, false, errors.New("Harita doğrudan bir dosya olmalı.")
	}
	b, err := os.ReadFile(haritaYolu)
	if err != nil {
		return nil, 0, false, err
	}
	return b, simdi.Mode().Perm(), false, nil
}

// Başka okuyucu kısa süre dosyayı açık tuttuysa Windows rename'i erteleyip
// yeniden dener.
func renameDene(eski, yeni string) error {
	var err error
	for bekle := 5 * time.Millisecond; ; bekle *= 2 {
		err = os.Rename(eski, yeni)
		if err == nil {
			return nil
		}
		if !errors.Is(err, syscall.ERROR_ACCESS_DENIED) && !errors.Is(err, hataPaylasim) || bekle > 320*time.Millisecond {
			return err
		}
		time.Sleep(bekle)
	}
}
