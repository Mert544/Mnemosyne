package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"strings"
	"time"
)

func panoBaslat(gunluk bool, cikti io.Writer) error {
	var anahtar [32]byte
	if _, err := rand.Read(anahtar[:]); err != nil {
		return err
	}
	dinleyici, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer dinleyici.Close()
	host := dinleyici.Addr().String()
	sunucu := http.Server{
		Handler:           panoIsleyici(host, hex.EncodeToString(anahtar[:]), gunluk),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	if _, err := fmt.Fprintf(cikti, "Takip ekranı http://%s/\nKapatmak için Ctrl+C\n", host); err != nil {
		return err
	}
	return sunucu.Serve(dinleyici)
}

func panoIsleyici(host, anahtar string, gunluk bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'; base-uri 'none'; connect-src 'self'")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		hata := func(kod int, mesaj string) {
			w.WriteHeader(kod)
			json.NewEncoder(w).Encode(veri{"hata": mesaj})
		}
		if r.Host != host {
			hata(http.StatusForbidden, "Geçersiz pano adresi.")
			return
		}
		switch r.URL.Path {
		case "/":
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", "GET")
				hata(http.StatusMethodNotAllowed, "Bu adres yalnızca okunabilir.")
				return
			}
			// Anahtar yalnız bu oturumda sunulan kopyaya eklenir.
			const yer = `<meta name="mn-pano" content="">`
			sayfa, err := panoHTML(gunluk)
			if err != nil || strings.Count(sayfa, yer) != 1 {
				hata(http.StatusInternalServerError, "Pano hazırlanamadı. Haritayı ve kayıtları kontrol et.")
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, strings.Replace(sayfa, yer, `<meta name="mn-pano" content="`+anahtar+`">`, 1))
		case "/sonuc", "/onizle":
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", "POST")
				hata(http.StatusMethodNotAllowed, "Sonuç göndermek için POST kullan.")
				return
			}
			if len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != "http://"+host ||
				len(r.Header.Values("X-Mnemosyne")) != 1 ||
				subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Mnemosyne")), []byte(anahtar)) != 1 {
				hata(http.StatusForbidden, "Pano oturumu geçersiz. Sayfayı yenile.")
				return
			}
			tur, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || tur != "application/json" || len(r.Header.Values("Content-Type")) != 1 {
				hata(http.StatusUnsupportedMediaType, "Sonuç JSON biçiminde olmalı.")
				return
			}
			b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
			if err != nil {
				hata(http.StatusRequestEntityTooLarge, "Sonuç okunamadı veya 4096 baytı aşıyor.")
				return
			}
			var sonuc any
			if r.URL.Path == "/onizle" {
				// Dosya seçimi kayıt izni vermez. Kaydederken kilit altında yeniden doğrula.
				var s sonucGirdisi
				s, err = sonucOku(bytes.NewReader(b))
				if err == nil {
					var m string
					if m, err = oku(olcumYolu); err == nil {
						_, _, err = s.hazirla(m)
					}
				}
				sonuc = json.RawMessage(b)
			} else {
				sonuc, err = sonucKaydet(bytes.NewReader(b))
			}
			var dosyaHatasi *fs.PathError
			if errors.As(err, &dosyaHatasi) {
				hata(http.StatusInternalServerError, "Kayıt dosyasına erişilemedi.")
			} else if err != nil {
				hata(http.StatusBadRequest, err.Error())
			} else {
				json.NewEncoder(w).Encode(sonuc)
			}
		default:
			hata(http.StatusNotFound, "Sayfa bulunamadı.")
		}
	})
}
