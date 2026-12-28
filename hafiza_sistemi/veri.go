package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Ölçüm geçmişi kalıcı veri setinde birikir. Her kayıt iç denemedir;
// bağımsız şirket veya müşteri doğrulaması sayılmaz. Görev metni ve
// kişisel bilgi yazılmaz.
func veriEkle(olcum veri) error {
	if _, err := os.Stat(veriYolu); os.IsNotExist(err) {
		f, err := os.OpenFile(veriYolu, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil && !os.IsExist(err) {
			return err
		}
		if f != nil {
			if err := f.Close(); err != nil {
				return err
			}
		}
	}
	f, err := kilitliAc(veriYolu)
	if err != nil {
		return err
	}
	// Tarihi kilit alındıktan sonra üret ki dosya sırası zaman sırasıyla uyumlu olsun.
	kayit := veri{
		"tarih":    time.Now().UTC().Format(time.RFC3339),
		"surum":    programSurumu,
		"platform": runtime.GOOS + "/" + runtime.GOARCH,
		"kaynak":   "ic-deneme",
		"olcum":    olcum,
	}
	j, err := jsonMetni(kayit)
	if err != nil {
		f.Close()
		return err
	}
	_, yaz := fmt.Fprintln(f, j)
	return errors.Join(yaz, f.Close())
}

type veriKaydi struct {
	Tarih    string `json:"tarih"`
	Surum    string `json:"surum"`
	Platform string `json:"platform"`
	Kaynak   string `json:"kaynak"`
	Olcum    veri   `json:"olcum"`
}

func veriOku() ([]veriKaydi, error) {
	m, err := oku(veriYolu)
	if err != nil {
		return nil, errors.New("Veri seti yok. Önce --modul performans --guncelle --veri çalıştır.")
	}
	var kayitlar []veriKaydi
	for i, s := range strings.Split(strings.TrimSpace(m), "\n") {
		if s == "" {
			continue
		}
		var k veriKaydi
		if err := json.Unmarshal([]byte(s), &k); err != nil || k.Kaynak != "ic-deneme" || k.Olcum == nil {
			return nil, fmt.Errorf("Veri satırı %d bozuk.", i+1)
		}
		// Tarih RFC3339 olmalı: özet ilk/son gün için [:10] dilimler, kısa tarih panic verir.
		if _, err := time.Parse(time.RFC3339, k.Tarih); err != nil {
			return nil, fmt.Errorf("Veri satırı %d bozuk.", i+1)
		}
		kayitlar = append(kayitlar, k)
	}
	if len(kayitlar) == 0 {
		return nil, errors.New("Veri seti boş. Önce --modul performans --guncelle --veri çalıştır.")
	}
	return kayitlar, nil
}

func medyan(degerler []float64) float64 {
	if len(degerler) == 0 {
		return 0
	}
	slices.Sort(degerler)
	n := len(degerler)
	if n%2 == 1 {
		return degerler[n/2]
	}
	return (degerler[n/2-1] + degerler[n/2]) / 2
}

// İç içe JSON alanından sayı al. Okunan kayıtlarda sayılar float64'tür.
func sayiAl(v veri, yol ...string) (float64, bool) {
	var cur any = map[string]any(v)
	for _, ad := range yol {
		m, ok := cur.(map[string]any)
		if !ok {
			return 0, false
		}
		cur, ok = m[ad]
		if !ok {
			return 0, false
		}
	}
	f, ok := cur.(float64)
	return f, ok
}

var veriAlanlari = []string{
	"boyut.normal", "boyut.kisa", "devral.once", "devral.simdi",
	"tekrar.ayni", "hiz.normal_ms", "hiz.kisa_ms", "hiz.hazir_ms", "hiz.akista_ms",
}

// Medyan değeri yoksa "—" bas; eksik alan %!f(<nil>) üretmesin.
func veriDeger(m veri, alan, bicim string) string {
	if f, ok := m[alan].(float64); ok {
		return fmt.Sprintf(bicim, f)
	}
	return "—"
}

// Kayıtların gerçek zaman aralığını UTC RFC3339 olarak döndür.
func veriTarihAraligi(kayitlar []veriKaydi) (string, string, error) {
	if len(kayitlar) == 0 {
		return "", "", errors.New("Veri seti boş.")
	}
	ilk, err := time.Parse(time.RFC3339, kayitlar[0].Tarih)
	if err != nil {
		return "", "", err
	}
	son := ilk
	for _, k := range kayitlar[1:] {
		t, err := time.Parse(time.RFC3339, k.Tarih)
		if err != nil {
			return "", "", err
		}
		if t.Before(ilk) {
			ilk = t
		}
		if t.After(son) {
			son = t
		}
	}
	return ilk.UTC().Format(time.RFC3339), son.UTC().Format(time.RFC3339), nil
}

func veriOzet(jsonIste bool) (string, int, error) {
	kayitlar, err := veriOku()
	if err != nil {
		return "", 1, err
	}
	ilk, son, err := veriTarihAraligi(kayitlar)
	if err != nil {
		return "", 1, err
	}
	gruplar := map[string][]veriKaydi{}
	for _, k := range kayitlar {
		birim, _ := k.Olcum["birim"].(string)
		if birim == "" {
			birim = "bilinmiyor"
		}
		gruplar[birim] = append(gruplar[birim], k)
	}
	ozet := veri{
		"kayit": len(kayitlar), "ilk": ilk, "son": son,
		"kaynak": "ic-deneme", "birimler": veri{},
	}
	var metin strings.Builder
	fmt.Fprintf(&metin, "Veri seti • %d kayıt, %s .. %s. Kaynak: iç deneme; bağımsız doğrulama değil.\n",
		len(kayitlar), ilk[:10], son[:10])
	for _, birim := range slices.Sorted(maps.Keys(gruplar)) {
		g := gruplar[birim]
		medyanlar := veri{}
		for _, alan := range veriAlanlari {
			var degerler []float64
			for _, k := range g {
				if f, ok := sayiAl(k.Olcum, strings.Split(alan, ".")...); ok {
					degerler = append(degerler, f)
				}
			}
			if len(degerler) > 0 {
				medyanlar[alan] = math.Round(medyan(degerler)*100) / 100
			}
		}
		b := veri{"kayit": len(g), "medyan": medyanlar}
		kisa, ok1 := medyanlar["boyut.kisa"].(float64)
		normal, ok2 := medyanlar["boyut.normal"].(float64)
		if ok1 && ok2 && normal > 0 {
			b["kisaOran"] = math.Round(kisa/normal*1000) / 1000
		}
		simdi, ok3 := medyanlar["devral.simdi"].(float64)
		once, ok4 := medyanlar["devral.once"].(float64)
		if ok3 && ok4 && once > 0 {
			b["tekCagriOran"] = math.Round(simdi/once*1000) / 1000
		}
		ozet["birimler"].(veri)[birim] = b
		fmt.Fprintf(&metin, "%s • %d kayıt medyan: normal not %s, kısa not %s; tek çağrı %s, iki çağrı %s; hız %s ms, açık program %s ms.\n",
			birim, len(g),
			veriDeger(medyanlar, "boyut.normal", "%.0f"), veriDeger(medyanlar, "boyut.kisa", "%.0f"),
			veriDeger(medyanlar, "devral.simdi", "%.0f"), veriDeger(medyanlar, "devral.once", "%.0f"),
			veriDeger(medyanlar, "hiz.normal_ms", "%.2f"), veriDeger(medyanlar, "hiz.akista_ms", "%.2f"))
	}
	if jsonIste {
		j, err := jsonMetni(ozet)
		return j, 0, err
	}
	return strings.TrimSpace(metin.String()), 0, nil
}
