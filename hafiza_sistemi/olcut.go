package main

// Sabit soru takımı: her iyileştirme katı aynı sorularla ölçülür.
// Model çağırmaz. Dört puan ayrı durur.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode/utf8"
)

const olcutYolu = klasor + "OLCUT.jsonl"

type olcutSorusu struct {
	Tur      string   `json:"tur"` // secim ya da devir
	Gorev    string   `json:"gorev,omitempty"`
	Yer      string   `json:"yer,omitempty"`
	Beklenen []string `json:"beklenen,omitempty"` // gelmesi gereken dersler
	Yasak    []string `json:"yasak,omitempty"`    // gelirse zarar olan dersler
	Yapilan  string   `json:"yapilan,omitempty"`
	Kalan    string   `json:"kalan,omitempty"`
	Karar    string   `json:"karar,omitempty"`   // karar verildi, yapılmadı
	Kanit    string   `json:"kanit,omitempty"`   // yapılanın denendiğine kanıt
	Olmasin  []string `json:"olmasin,omitempty"` // notta bulunmaması gerekenler
	Ara      []string `json:"ara,omitempty"`     // devralanın notunda bulunması gerekenler
}

type olcutPuani struct {
	Hatirla [2]int // bulunan, beklenen
	Devret  [2]int // ulaşan, gönderilen
	Zarar   [2]int // yersiz gelen, yasak sayısı
	Not     int    // görev başına ortalama ders metni, harf
	Fazla   int    // beklenmeyen ama gelen ders sayısı
	Kacan   []string
	Yollar  [3]yolPuani // seçilenler; silme + kısa liste; hepsi tam
}

// yolPuani notun nasıl kurulacağını karşılaştırır. Kısa adı listelenen dersi
// ajanın açıp açmadığı modelsiz görülemez.
type yolPuani struct {
	Tam, Gorunur, Harf, Yasak int // gereken ders tam / en az adıyla; harf toplamı; tam gelen yasak
}

func (p *olcutPuani) yollariOlc(f defter, q olcutSorusu, secilen []ders) {
	yer, sozler := kelimeler(q.Yer), kelimeler(q.Gorev)
	var yerde []ders
	for _, d := range f.liste {
		if len(yer) == 0 || d.yerinde(sozler, yer) {
			yerde = append(yerde, d)
		}
	}
	silmeli := slices.Clone(secilen)
	if !slices.ContainsFunc(silmeli, func(d ders) bool { return d.No == "D-008" }) {
		if d, ok := f.indeks["D-008"]; ok {
			silmeli = append(silmeli, d)
		}
	}
	for i, tamlar := range [][]ders{secilen, silmeli, yerde} {
		y := &p.Yollar[i]
		tam := map[string]bool{}
		for _, d := range tamlar {
			tam[d.No] = true
			y.Harf += utf8.RuneCountInString(d.metin(true))
		}
		ad := map[string]bool{}
		if i == 1 {
			for _, d := range yerde {
				if !tam[d.No] {
					ad[d.No] = true
					y.Harf += utf8.RuneCountInString(d.No + " " + d.Kural)
				}
			}
		}
		for _, no := range q.Beklenen {
			if tam[no] {
				y.Tam++
			}
			if tam[no] || ad[no] {
				y.Gorunur++
			}
		}
		for _, no := range q.Yasak {
			if tam[no] {
				y.Yasak++
			}
		}
	}
}

func olc(f defter, sorular []olcutSorusu) (olcutPuani, error) {
	var p olcutPuani
	secim, harf := 0, 0
	for i, q := range sorular {
		switch q.Tur {
		case "secim":
			secilen, err := f.oner(q.Gorev, q.Yer)
			if err != nil {
				return p, fmt.Errorf("soru %d: %w", i+1, err)
			}
			secim++
			p.yollariOlc(f, q, secilen)
			var gelen []string
			for _, d := range secilen {
				gelen = append(gelen, d.No)
				if !slices.Contains(q.Beklenen, d.No) {
					p.Fazla++
				}
				harf += utf8.RuneCountInString(d.metin(true))
			}
			for _, no := range q.Beklenen {
				p.Hatirla[1]++
				if slices.Contains(gelen, no) {
					p.Hatirla[0]++
				} else {
					p.Kacan = append(p.Kacan, fmt.Sprintf("soru %d: %s gelmedi", i+1, no))
				}
			}
			for _, no := range q.Yasak {
				p.Zarar[1]++
				if slices.Contains(gelen, no) {
					p.Zarar[0]++
					p.Kacan = append(p.Kacan, fmt.Sprintf("soru %d: %s yersiz geldi", i+1, no))
				}
			}
		case "devir":
			girdi := map[string]string{"ajan": "A", "yapilan": q.Yapilan, "kalan": q.Kalan}
			for ad, v := range map[string]string{"yer": q.Yer, "karar": q.Karar, "kanit": q.Kanit} {
				if v != "" {
					girdi[ad] = v
				}
			}
			b, err := json.Marshal(girdi)
			if err != nil {
				return p, err
			}
			// Kayıt kabul edilmiyorsa bilgi hiç ulaşmamış sayılır.
			not, err := devirNotu(f, string(b))
			if err != nil {
				p.Devret[1] += len(q.Ara) + len(q.Olmasin)
				p.Kacan = append(p.Kacan, fmt.Sprintf("soru %d: %v", i+1, err))
				continue
			}
			for _, a := range q.Olmasin {
				p.Devret[1]++
				if strings.Contains(not, a) {
					p.Kacan = append(p.Kacan, fmt.Sprintf("soru %d: notta %q olmamalıydı", i+1, a))
				} else {
					p.Devret[0]++
				}
			}
			for _, a := range q.Ara {
				p.Devret[1]++
				if strings.Contains(not, a) {
					p.Devret[0]++
				} else {
					p.Kacan = append(p.Kacan, fmt.Sprintf("soru %d: notta %q yok", i+1, a))
				}
			}
		default:
			return p, errors.New("Soru türü secim ya da devir olmalı.")
		}
	}
	if secim > 0 {
		p.Not = harf / secim
		for i := range p.Yollar {
			p.Yollar[i].Harf /= secim
		}
	}
	return p, nil
}

// devirNotu bir Günlük girdisinden devralanın göreceği kısa notu üretir.
func devirNotu(f defter, girdi string) (string, error) {
	satir, err := birakSatiri(strings.NewReader(girdi))
	if err != nil {
		return "", err
	}
	r := rapor{kaynak: f}
	if r.devir, err = f.devirSatiri(satir); err != nil {
		return "", err
	}
	if r.devir.Dersler, err = r.devirDersleri(); err != nil {
		return "", err
	}
	return r.kisaIcerik(), nil
}

// olcutKomutu dosya verilirse saklı takımı ölçer ve soru ayrıntısı göstermez:
// ona bakarak geliştirilirse ölçü ezbere döner.
func olcutKomutu(dosya string, ayrinti bool) (string, error) {
	f, err := defterOku()
	if err != nil {
		return "", err
	}
	yol, ad := olcutYolu, "açık takım"
	if dosya != "" {
		if _, err := os.Stat(dosya); err != nil {
			return "", errors.New("Soru dosyası bulunamadı.")
		}
		yol, ad, ayrinti = dosya, "saklı takım", false
	}
	sorular, err := jsonSatirlari[olcutSorusu](yol)
	if err != nil {
		return "", err
	}
	if len(sorular) == 0 {
		return "Soru yok.", nil
	}
	cekirdek, err := f.cekirdek()
	if err != nil {
		return "", err
	}
	p, err := olc(f, sorular)
	if err != nil {
		return "", err
	}
	s := fmt.Sprintf("Ölçüm • %s • %d soru\nHatırla %d/%d (yüksek iyi)\nDevret %d/%d (yüksek iyi)\nZarar %d/%d yersiz ders (düşük iyi)\nMaliyet: beklenmeyen ders %d, görev başına %d harf ders, çekirdek %d harf (düşük iyi)\nModelli sınav: ölçülmedi",
		ad, len(sorular), p.Hatirla[0], p.Hatirla[1], p.Devret[0], p.Devret[1], p.Zarar[0], p.Zarar[1], p.Fazla, p.Not, utf8.RuneCountInString(cekirdek))
	s += "\nNot kurma yolları (gereken ders tam / en az adıyla • görev başına harf • tam gelen yasak):"
	for i, ad := range []string{"yalnız seçilenler", "seçilenler + silme + kısa liste", "bütün dersler tam (üründeki yol)"} {
		y := p.Yollar[i]
		s += fmt.Sprintf("\n- %s: %d / %d (%d üzerinden) • %d • %d", ad, y.Tam, y.Gorunur, p.Hatirla[1], y.Harf, y.Yasak)
	}
	if ayrinti && len(p.Kacan) > 0 {
		s += "\n" + strings.Join(p.Kacan, "\n")
	}
	return s, nil
}
