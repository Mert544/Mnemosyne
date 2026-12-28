package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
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
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Dosya saatini değil içeriği izle. Aynı boyutta kaydedilen bir düzeltme
// de görünmeli. Tek kopya yalnız bu işlem boyunca bellekte kalır.
func depoIzi() (string, error) {
	h := sha256.New()
	var dersler []byte
	for _, ad := range append([]string{asil, hafizaYolu, cekirdekYolu, olcumYolu}, dayanaklar...) {
		if ad != asil && ad != hafizaYolu && ad != cekirdekYolu && ad != olcumYolu {
			if ad != haritaYolu && !bytes.Contains(dersler, []byte(ad)) {
				continue
			}
			yol, err := filepath.EvalSymlinks(ad)
			if err != nil || filepath.ToSlash(yol) != ad {
				return "", errors.New("Karar dosyası doğrulanamadı.")
			}
		}
		b, err := os.ReadFile(ad)
		if err != nil {
			return "", err
		}
		if ad == asil {
			dersler = b
		}
		fmt.Fprintf(h, "%s/%d/", ad, len(b))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)[:12]), nil
}

type tekKopya struct{ surum, metin string }

func (k *tekKopya) oku(uret func() (string, error)) (string, error) {
	once, err := depoIzi()
	if err != nil {
		k.surum = ""
		return uret()
	}
	if once == k.surum {
		return k.metin, nil
	}
	m, err := uret()
	if err != nil {
		return "", err
	}
	son, hata := depoIzi()
	if hata != nil || son != once {
		return "", errors.New("Kayıtlar değişti. Yeniden oku.")
	}
	k.surum, k.metin = once, m
	return m, nil
}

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
	var kilit sync.Mutex
	var arsiv isArsivi
	var sayfaKopyasi tekKopya
	sayfaOku := func() (string, string, error) {
		kilit.Lock()
		defer kilit.Unlock()
		m, err := sayfaKopyasi.oku(func() (string, error) { return panoHTML(gunluk) })
		return m, sayfaKopyasi.surum, err
	}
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
		case "/", "/durum":
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", "GET")
				hata(http.StatusMethodNotAllowed, "Bu adres yalnızca okunabilir.")
				return
			}
			// Anahtar ve sürüm yalnız bu oturumda sunulan kopyaya eklenir.
			const yer = `<meta name="mn-pano" content="">`
			const surumYer = `<meta name="mn-surum" content="">`
			sayfa, surum, err := sayfaOku()
			if err != nil || surum == "" || strings.Count(sayfa, yer) != 1 || strings.Count(sayfa, surumYer) != 1 {
				hata(http.StatusInternalServerError, "Pano hazırlanamadı. Haritayı ve kayıtları kontrol et.")
				return
			}
			if r.URL.Path == "/durum" {
				json.NewEncoder(w).Encode(veri{"surum": surum})
				return
			}
			sayfa = strings.Replace(sayfa, surumYer, `<meta name="mn-surum" content="`+surum+`">`, 1)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, strings.Replace(sayfa, yer, `<meta name="mn-pano" content="`+anahtar+`">`, 1))
		case "/sonuc", "/onizle", "/ara":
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
			if r.URL.Path == "/ara" {
				if !gunluk {
					hata(http.StatusForbidden, "Tam arama için panoyu --gunluk ile aç.")
					return
				}
				var q struct {
					Metin string
					Sayfa int
				}
				if json.Unmarshal(b, &q) != nil || aramaKontrol(q.Metin, q.Sayfa) != nil {
					hata(http.StatusBadRequest, "Daha kısa bir arama yaz ve sayfayı kontrol et.")
					return
				}
				kilit.Lock()
				sayfa, err := arsiv.ara(q.Metin, q.Sayfa)
				kilit.Unlock()
				if err != nil {
					hata(http.StatusInternalServerError, "İş geçmişi okunamadı.")
					return
				}
				json.NewEncoder(w).Encode(sayfa)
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
