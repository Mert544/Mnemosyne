package main

// İşe kaldığı yerden devam için: her devirde dosya özetleri parmak iziyle saklanır.
// Devralan, değişmemiş dosyayı baştan okumak zorunda kalmaz; değişen dosya adıyla söylenir.
// Özet yalnız yol gösterir: düzenlenecek yer her zaman gerçek dosyadan okunur.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	dosyaNotuYolu = klasor + "DOSYA_NOTU.json"
	dosyaNotuAdet = 20      // en çok saklanan özet
	dosyaBoyu     = 1 << 20 // bundan büyük dosyanın izi boy ve zamandan alınır
)

type dosyaOzeti struct {
	Yol   string `json:"yol"`
	Ozet  string `json:"ozet"`
	Iz    string `json:"iz"`
	Satir int    `json:"satir"`
}

type dosyaNotu struct {
	Islem    string            `json:"islem,omitempty"` // devir anındaki git işlemesi
	Kirli    map[string]string `json:"kirli,omitempty"` // o an işlenmemiş dosyalar ve izleri
	Dosyalar []dosyaOzeti      `json:"dosyalar,omitempty"`
}

// projeKoku özetlenen dosyaların bulunduğu kök: git varsa deponun tepesi.
func projeKoku() (string, bool) {
	if b, err := git(".", "rev-parse", "--show-toplevel"); err == nil {
		return filepath.FromSlash(strings.TrimSpace(string(b))), true
	}
	if projeKimligi != "" {
		return "..", false
	}
	return ".", false
}

// dosyaIz dosyanın parmak izi ve satır sayısı; okunamıyorsa boş.
func dosyaIz(kok, yol string) (string, int) {
	p := filepath.Join(kok, filepath.FromSlash(yol))
	bilgi, err := os.Lstat(p)
	if err != nil || !bilgi.Mode().IsRegular() {
		return "", 0
	}
	if bilgi.Size() > dosyaBoyu {
		return fmt.Sprintf("b%d-%d", bilgi.Size(), bilgi.ModTime().UnixNano()), 0
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", 0
	}
	n := bytes.Count(b, []byte("\n"))
	if len(b) > 0 && b[len(b)-1] != '\n' {
		n++
	}
	return iz(string(b)), n
}

// ozetleriAyir "yol: özet" satırlarını doğrular ve izlerini alır.
func ozetleriAyir(satirlar []string) ([]dosyaOzeti, error) {
	bozuk := errors.New(`"dosyalar" en çok 12 satır olmalı; her biri "proje/ici/yol: kısa özet" (en çok 160 harf).`)
	if len(satirlar) > 12 {
		return nil, bozuk
	}
	kok, _ := projeKoku()
	var s []dosyaOzeti
	for _, satir := range satirlar {
		yol, ozet, ok := strings.Cut(satir, ":")
		yol, ozet = filepath.ToSlash(filepath.Clean(strings.TrimSpace(yol))), strings.TrimSpace(ozet)
		if !ok || ozet == "" || utf8.RuneCountInString(satir) > 160 || !utf8.ValidString(satir) ||
			strings.IndexFunc(satir, unicode.IsControl) >= 0 || !filepath.IsLocal(yol) {
			return nil, bozuk
		}
		parmak, n := dosyaIz(kok, yol)
		if parmak == "" {
			return nil, fmt.Errorf("Özetlenen dosya bulunamadı: %s (yol proje köküne göre olmalı).", yol)
		}
		s = append(s, dosyaOzeti{yol, ozet, parmak, n})
	}
	return s, nil
}

func dosyaNotuOku() (dosyaNotu, bool) {
	var n dosyaNotu
	b, err := os.ReadFile(dosyaNotuYolu)
	return n, err == nil && json.Unmarshal(b, &n) == nil
}

// degisenler son işlemeye göre ya da işlenen sonrası farklı duran dosyalar.
func gitDosyalari(kok, islem string) ([]string, error) {
	var adlar []string
	for _, arg := range [][]string{
		{"diff", "-z", "--name-only", "--no-renames", islem, "--"},
		{"ls-files", "-z", "--others", "--exclude-standard"},
	} {
		b, err := git(kok, arg...)
		if err != nil {
			return nil, err
		}
		for _, ad := range strings.Split(string(b), "\x00") {
			if ad != "" && !defterDosyasi(ad) && !slices.Contains(adlar, ad) {
				adlar = append(adlar, ad)
			}
		}
	}
	return adlar, nil
}

// Devrin kendi yazdığı dosyalar "değişti" diye sayılmaz.
func defterDosyasi(ad string) bool {
	return ad == hafizaYolu || strings.HasSuffix(ad, dosyaNotuYolu) || strings.HasSuffix(ad, ".agents/skills/mnemosyne/SKILL.md")
}

// dosyaNotuYaz yeni özetleri eskilere ekler ve çalışma ağacının anlık halini saklar.
func dosyaNotuYaz(yeni []dosyaOzeti) error {
	n, _ := dosyaNotuOku()
	liste := yeni
	for _, d := range n.Dosyalar {
		if !slices.ContainsFunc(liste, func(y dosyaOzeti) bool { return y.Yol == d.Yol }) {
			liste = append(liste, d)
		}
	}
	n = dosyaNotu{Dosyalar: liste[:min(len(liste), dosyaNotuAdet)]}
	kok, gitVar := projeKoku()
	if b, err := git(kok, "rev-parse", "--verify", "-q", "HEAD"); gitVar && err == nil {
		n.Islem = strings.TrimSpace(string(b))
		adlar, err := gitDosyalari(kok, n.Islem)
		if err != nil {
			return err
		}
		n.Kirli = map[string]string{}
		for _, ad := range adlar {
			n.Kirli[ad], _ = dosyaIz(kok, ad)
		}
	}
	b, err := json.MarshalIndent(n, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(dosyaNotuYolu, append(b, '\n'), 0o644)
}

// devamNotu devralana dosyaların durumunu söyler.
func devamNotu() string {
	n, var_ := dosyaNotuOku()
	if !var_ {
		return ""
	}
	kok, gitVar := projeKoku()
	var s []string
	eski := []string{}
	for _, d := range n.Dosyalar {
		switch parmak, _ := dosyaIz(kok, d.Yol); parmak {
		case d.Iz:
			s = append(s, fmt.Sprintf("  %s (%d satır): %s", d.Yol, d.Satir, d.Ozet))
		case "":
			eski = append(eski, d.Yol+" (artık yok)")
		default:
			eski = append(eski, d.Yol)
		}
	}
	if len(s) > 0 {
		s = append([]string{"Değişmemiş dosyalar (baştan okuma; değiştireceğin yeri yine dosyadan oku):"}, s...)
	}
	if len(eski) > 0 {
		s = append(s, "Özeti eskimiş, dosyadan oku: "+strings.Join(eski, ", "))
	}
	if !gitVar || n.Islem == "" {
		return strings.Join(s, "\n")
	}
	adlar, err := gitDosyalari(kok, n.Islem)
	if err != nil {
		return strings.Join(append(s, "Son devirden beri ne değiştiği bilinemiyor (git geçmişi değişmiş)."), "\n")
	}
	for ad := range n.Kirli { // devirde işlenmemiş olup sonra geri alınan
		if !slices.Contains(adlar, ad) {
			adlar = append(adlar, ad)
		}
	}
	var degisen []string
	for _, ad := range adlar {
		parmak, _ := dosyaIz(kok, ad)
		if eskiIz, kayitli := n.Kirli[ad]; !kayitli || eskiIz != parmak {
			degisen = append(degisen, ad)
		}
	}
	if len(degisen) > 0 {
		slices.Sort(degisen)
		m := strings.Join(degisen[:min(len(degisen), 10)], ", ")
		if len(degisen) > 10 {
			m += fmt.Sprintf(" ve %d dosya daha", len(degisen)-10)
		}
		s = append(s, "Son devir notundan SONRA değişti (nota girmemiş iş; önce bunlara bak): "+m)
	}
	return strings.Join(s, "\n")
}
