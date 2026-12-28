package main

import (
	"fmt"
	"io"
	"os"
	"syscall"
)

func dene(ad string, erisim, paylasim uint32) {
	os.Remove("dest.txt")
	os.Remove("src.txt")
	os.WriteFile("dest.txt", []byte("eski"), 0600)
	os.WriteFile("src.txt", []byte("yeni"), 0600)
	p, _ := syscall.UTF16PtrFromString("dest.txt")
	h, err := syscall.CreateFile(p, erisim, paylasim, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		fmt.Println(ad, "open hata:", err)
		return
	}
	err = os.Rename("src.txt", "dest.txt")
	fmt.Printf("%s rename: %v\n", ad, err)
	syscall.CloseHandle(h)
}

func main() {
	dene("acik-yok", syscall.GENERIC_READ|syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_DELETE)
	dene("rw-paylasim", syscall.GENERIC_READ|syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE)
	dene("sadece-oku", syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_DELETE)
	dene("paylasim-yok", syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0)

	// FILE_APPEND_DATA ile yazma nereye gidiyor?
	os.Remove("ek.txt")
	os.WriteFile("ek.txt", []byte("birinci\n"), 0600)
	p, _ := syscall.UTF16PtrFromString("ek.txt")
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.FILE_APPEND_DATA, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		fmt.Println("ek open hata:", err)
	} else {
		f := os.NewFile(uintptr(h), "ek.txt")
		b, _ := io.ReadAll(f)
		fmt.Printf("ek okunan: %q\n", string(b))
		_, werr := f.WriteString("ikinci\n")
		serr := f.Sync()
		f.Close()
		son, _ := os.ReadFile("ek.txt")
		fmt.Printf("ek yazma %v sync %v sonuc: %q\n", werr, serr, string(son))
	}

	// Mevcut yöntem: okuyup yazmak (kilitliEkle gibi)
	os.Remove("ek2.txt")
	os.WriteFile("ek2.txt", []byte("birinci\n"), 0600)
	p2, _ := syscall.UTF16PtrFromString("ek2.txt")
	h2, err := syscall.CreateFile(p2, syscall.GENERIC_READ|syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		fmt.Println("ek2 open hata:", err)
	} else {
		f := os.NewFile(uintptr(h2), "ek2.txt")
		b, _ := io.ReadAll(f)
		_, werr := f.WriteString("ikinci\n")
		f.Close()
		son, _ := os.ReadFile("ek2.txt")
		fmt.Printf("ek2 okunan %q yazma %v sonuc: %q\n", string(b), werr, string(son))
	}
}
