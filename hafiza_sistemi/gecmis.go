package main

// "Bunu neden böyle yapmıştık, denemiş miydik?" sorusu için geçmişte arama.
// Günlük, plan/durum notları, ölçüm defteri ve ders kararları parça parça okunur;
// en ilgili üçü kaynağıyla döner. Model ve ek program gerekmez.

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"
)

type gecmisParcasi struct {
	Kaynak string `json:"kaynak"`
	Metin  string `json:"metin"`
	kokler map[string]int
	boy    int
}

// Soru kalıbı sözcükleri aranmaz; "kök" ilk beş harftir (Türkçe ekler için).
var bosSozler = map[string]bool{}

func init() {
	for _, s := range strings.Fields("neden niye nicin nasil ne mi mu miydi miydik muydu musuk biz bu su o boyle soyle bir ve ile icin da de ki daha cok az ya yok var olarak yapmis yapmistik yaptik yapildi yapiliyor denemis denemistik denendi etmis ettik aldik almadik oldu olan olarak hangi kac kendi gore once sonra ama gibi diye sorunu sorun miyiz") {
		bosSozler[s] = true
	}
}

func kokler(m string) []string {
	var s []string
	for _, k := range kelimeler(m) {
		if bosSozler[k] {
			continue
		}
		// Çince ve Japonca sözcükler boşlukla ayrılmaz: ikişer harf aranır.
		if r := []rune(k); slices.ContainsFunc(r, bitisikYazi) {
			for i := 0; i+1 < len(r); i++ {
				s = append(s, string(r[i:i+2]))
			}
			continue
		}
		if r := []rune(k); len(r) > 5 {
			k = string(r[:5])
		}
		if len(k) > 1 {
			s = append(s, k)
		}
	}
	return s
}

func bitisikYazi(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai)
}

// bolParcalar markdown'u başlığıyla birlikte paragraf ve madde parçalarına ayırır.
func bolParcalar(ad, m string, atla ...string) []gecmisParcasi {
	var s []gecmisParcasi
	baslik, birikim, bas := "", []string{}, 0
	kapat := func() {
		if len(birikim) > 0 && !slices.ContainsFunc(atla, func(a string) bool { return strings.HasPrefix(baslik, a) }) {
			metin := strings.Join(birikim, " ")
			if baslik != "" {
				metin = baslik + " — " + metin
			}
			s = append(s, gecmisParcasi{Kaynak: fmt.Sprintf("%s:%d", ad, bas), Metin: metin})
		}
		birikim = nil
	}
	for i, satir := range strings.Split(m, "\n") {
		t := strings.TrimSpace(satir)
		switch {
		case strings.HasPrefix(t, "#"):
			kapat()
			baslik = strings.TrimSpace(strings.TrimLeft(t, "#"))
		case t == "":
			kapat()
		default:
			if strings.HasPrefix(t, "- ") {
				kapat()
			}
			if len(birikim) == 0 {
				bas = i + 1
			}
			birikim = append(birikim, t)
		}
	}
	kapat()
	return s
}

func gecmisParcalari() ([]gecmisParcasi, error) {
	h, err := oku(hafizaYolu)
	if err != nil {
		return nil, err
	}
	s := bolParcalar(hafizaYolu, h, "Günlük", "Dersler")
	satirlar, err := gunluk(h)
	if err != nil {
		return nil, err
	}
	for _, satir := range satirlar {
		p, err := isiAyir(satir)
		if err != nil {
			return nil, err
		}
		s = append(s, gecmisParcasi{Kaynak: "Günlük " + p.Tarih + " " + isKodu(satir), Metin: p.Yapilan + " Sırada: " + p.Kalan})
	}
	if m, err := oku(olcumYolu); err == nil {
		s = append(s, bolParcalar(olcumYolu, m)...)
	}
	if f, err := defterOku(); err == nil {
		for _, d := range f.liste {
			if k := d.Karar; k != nil {
				s = append(s, gecmisParcasi{Kaynak: asil + " " + d.No, Metin: "Karar: " + k.Secim + " Neden: " + k.Gerekce})
			}
		}
	}
	return s, nil
}

// kisalt parçanın soruyla en çok örtüşen yerinden en çok 220 harf alır.
func kisalt(m string, aranan []string) string {
	r := []rune(m)
	if len(r) <= 220 {
		return m
	}
	enIyi, puan := 0, -1
	for bas := 0; bas < len(r); bas += 60 {
		var gorulen []string
		for _, k := range kokler(string(r[bas:min(bas+220, len(r))])) {
			if slices.Contains(aranan, k) && !slices.Contains(gorulen, k) {
				gorulen = append(gorulen, k)
			}
		}
		if len(gorulen) > puan {
			enIyi, puan = bas, len(gorulen)
		}
	}
	s := string(r[enIyi:min(enIyi+220, len(r))])
	if enIyi > 0 {
		s = "…" + s
	}
	if enIyi+220 < len(r) {
		s += "…"
	}
	return s
}

// yakinBasliklar cevap bulunamadığında soruyla tek sözcük bile paylaşan kayıtların başını verir.
func yakinBasliklar(parcalar []gecmisParcasi, soru string) []string {
	aranan := kokler(soru)
	ortak := func(m string) int {
		var gorulen []string
		for _, k := range kokler(m) {
			if slices.Contains(aranan, k) && !slices.Contains(gorulen, k) {
				gorulen = append(gorulen, k)
			}
		}
		return len(gorulen)
	}
	sirali := slices.Clone(parcalar)
	slices.Reverse(sirali) // eşitlikte yeni kayıt önce
	slices.SortStableFunc(sirali, func(a, b gecmisParcasi) int { return ortak(b.Metin) - ortak(a.Metin) })
	var s []string
	for _, p := range sirali[:min(len(sirali), 3)] {
		if ortak(p.Metin) == 0 {
			break
		}
		m := []rune(p.Metin)
		s = append(s, "["+p.Kaynak+"] "+string(m[:min(len(m), 60)]))
	}
	return s
}

// gecmisAra en ilgili en çok üç parçayı verir; soru yeterince karşılanmıyorsa boş döner.
func gecmisAra(parcalar []gecmisParcasi, soru string) []gecmisParcasi {
	aranan := slices.Compact(slices.Sorted(slices.Values(kokler(soru))))
	if len(aranan) == 0 {
		return nil
	}
	df, toplamBoy := map[string]int{}, 0
	for i := range parcalar {
		p := &parcalar[i]
		p.kokler = map[string]int{}
		for _, k := range kokler(p.Metin) {
			p.kokler[k]++
			p.boy++
		}
		toplamBoy += p.boy
		for k := range p.kokler {
			df[k]++
		}
	}
	if toplamBoy == 0 {
		return nil
	}
	n, ort := float64(len(parcalar)), float64(toplamBoy)/float64(len(parcalar))
	idf := func(k string) float64 { return math.Log(1 + (n-float64(df[k])+0.5)/(float64(df[k])+0.5)) }
	hepsi := 0.0
	for _, k := range aranan {
		hepsi += idf(k)
	}
	type aday struct {
		puan float64
		sira int
	}
	var adaylar []aday
	for i, p := range parcalar {
		puan, karsilanan, tutan := 0.0, 0.0, 0
		for _, k := range aranan {
			if tf := float64(p.kokler[k]); tf > 0 {
				puan += idf(k) * tf * 2.2 / (tf + 1.2*(0.25+0.75*float64(p.boy)/ort))
				karsilanan += idf(k)
				tutan++
			}
		}
		// Sorunun ağırlığının üçte biri bile yoksa bu parça cevap değildir.
		if karsilanan >= hepsi/3 && tutan >= min(2, len(aranan)) {
			adaylar = append(adaylar, aday{puan, i})
		}
	}
	// Eşit puanda yeni kayıt (sonda duran) öne geçer.
	slices.SortStableFunc(adaylar, func(a, b aday) int {
		if a.puan != b.puan {
			if a.puan > b.puan {
				return -1
			}
			return 1
		}
		return b.sira - a.sira
	})
	var s []gecmisParcasi
	for _, a := range adaylar[:min(len(adaylar), 3)] {
		p := parcalar[a.sira]
		p.Metin = kisalt(p.Metin, aranan)
		s = append(s, p)
	}
	return s
}
