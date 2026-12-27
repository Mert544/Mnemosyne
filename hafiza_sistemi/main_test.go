package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func TestSecenekler(t *testing.T) {
	for _, s := range []string{
		"--devral --kaydet 1", "--devral --surum hata", "--akis --uret", "--plan --devir", "--plan --surum bozuk", "--akis --kaydet 1",
		"--modul performans --alt boyut --guncelle", "--bu-kez 3",
		"--yanit --bu-kez 0", "--yanit --bu-kez 0xa", "--kaydet 1 --uyari belki",
		"--kaydet 1 --ders D-003 --uyari yok", "--teslim 0123456789abcdef --ilk-kabul evet",
	} {
		if _, err := secenekler(strings.Fields(s), io.Discard); err == nil {
			t.Errorf("Geçersiz seçenekler kabul edildi • %s", s)
		}
	}
	a, err := secenekler(strings.Fields("--kaydet 010 --bu-kez 08 --uyari yok"), io.Discard)
	if err != nil || a.kaydet != 10 || a.buKez != 8 {
		t.Fatalf("Sayılar onluk okunmadı • %+v %v", a, err)
	}
}

func TestPlanVeAkis(t *testing.T) {
	geciciDefter(t)
	yaz := func(ad, s string) {
		t.Helper()
		if err := os.WriteFile(ad, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const bas = "## Dersler\n- [D-006] en çok 6 satır | tekrar: 1\n## Plan\n"
	const son = "\n## Günlük\n- 2026-01-01 | A | D-006 | Son iş."
	const plan = "Go\nHatırla, Devret, Ölç."
	yaz(hafizaYolu, bas+plan+son)
	yaz(asil, ornekDers)
	yaz(olcumYolu, "")
	if _, err := raporOku(ayar{devir: true, uret: true}); err != nil {
		t.Fatal(err)
	}
	not, err := raporOku(ayar{devir: true, kisa: true, olcum: true})
	if err != nil {
		t.Fatal(err)
	}
	metin, kod, _ := strings.Cut(not, "\nSürüm ")
	istekler := []string{`{"plan":true}`, `{}`, `{"surum":"` + kod + `"}`, `{"plan":true,"surum":"` + iz(plan) + `"}`,
		`{"kaydet":1}`, `{"surum":"hata"}`, `{}{}`, `null`, `{`, `{}`}
	var yanit bytes.Buffer
	if err := akisOku(strings.NewReader(strings.Join(istekler, "\n")), &yanit); err != nil {
		t.Fatal(err)
	}
	var satirlar []veri
	for _, s := range strings.Split(strings.TrimSpace(yanit.String()), "\n") {
		var v veri
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			t.Fatal(err)
		}
		satirlar = append(satirlar, v)
	}
	if len(satirlar) != len(istekler) || satirlar[0]["not"] != plan || satirlar[1]["not"] != metin || satirlar[1]["surum"] != kod || satirlar[9]["not"] != metin {
		t.Fatalf("Plan, kısa not veya hata sonrası okuma bozuk • %v", satirlar)
	}
	for _, v := range satirlar[2:4] {
		if v["degisti"] != false || v["not"] != nil {
			t.Fatalf("Değişmeyen not gönderildi • %v", v)
		}
	}
	for _, v := range satirlar[4:9] {
		if v["hatalar"] == nil {
			t.Fatal(v)
		}
	}
	if m, err := oku(olcumYolu); err != nil || m != "" {
		t.Fatal("Akış ölçüme yazdı.")
	}
	yaz(haritaYolu, "Örnek")
	var onbellek tekKopya
	girdi := []byte("{}")
	v1, err := akisNotu(girdi, &onbellek)
	if err != nil || onbellek.surum == "" || !strings.Contains(v1, "Son iş.") {
		t.Fatal(v1, err)
	}
	paket, err := devral(ayar{json: true})
	var sonuc veri
	if err != nil || json.Unmarshal([]byte(paket), &sonuc) != nil || sonuc["son_is"] != iz(strings.Split(son, "\n")[2]) || sonuc["not"] != metin {
		t.Fatal(paket, err)
	}
	if kisa, err := gorevNotu(ayar{gorev: "Geliştir!", json: true}); err != nil || kisa != paket {
		t.Fatal(kisa, err)
	}
	if kisa, err := devral(ayar{surum: sonuc["surum"].(string)}); err != nil || kisa != "Değişmedi." {
		t.Fatal(kisa, err)
	}
	// Dosya boyu değişmeden iş değişir. Eski kopya geri verilmemeli.
	yaz(hafizaYolu, bas+plan+strings.Replace(son, "Son iş.", "Tek iş.", 1))
	if v2, err := akisNotu(girdi, &onbellek); err != nil || v2 == v1 || !strings.Contains(v2, "Tek iş.") {
		t.Fatal(v2, err)
	}
	yaz(hafizaYolu, bas+plan+strings.Replace(son, "| A |", "| B |", 1))
	if kisa, err := devral(ayar{surum: sonuc["surum"].(string)}); err != nil || kisa == "Değişmedi." {
		t.Fatal(kisa, err)
	}
	yaz(hafizaYolu, bas+plan+son+" Yeni görev.")
	if s, err := akisIstegi([]byte(istekler[2])); err != nil || !strings.Contains(s, "Yeni görev.") {
		t.Fatalf("Eski devir • %s %v", s, err)
	}
	if s, err := planOku(ayar{surum: iz(plan)}); err != nil || s != "Değişmedi." {
		t.Fatal(s, err)
	}
	yaz(hafizaYolu, bas+plan+"\n## Plan\nBaşka plan."+son)
	if _, err := planOku(ayar{}); err == nil {
		t.Fatal("İki plan kabul edildi.")
	}
	yaz(cekirdekYolu, "bozuk")
	if _, err := akisIstegi([]byte(istekler[2])); err == nil {
		t.Fatal("Bozuk çekirdek atlandı.")
	}
}

func TestHaritaModulleri(t *testing.T) {
	geciciDefter(t)
	const sayfa = `<script id="veri" type="application/json">{}</script><script id="performansVeri" type="application/json">{}</script>`
	if err := os.WriteFile(haritaYolu, []byte(sayfa), 0600); err != nil {
		t.Fatal(err)
	}
	once := dosyaIzi(haritaYolu)
	basla, hata := make(chan struct{}), make(chan error, 2)
	for _, ad := range []string{"veri", "performansVeri"} {
		go func() { <-basla; hata <- haritaYaz(ad, `{"alan":"`+ad+`"}`) }()
	}
	close(basla)
	for range 2 {
		if err := <-hata; err != nil {
			t.Error(err)
		}
	}
	m, err := oku(haritaYolu)
	if err != nil || once == "" || dosyaIzi(haritaYolu) != once || !strings.Contains(m, `{"alan":"veri"}`) || !strings.Contains(m, `{"alan":"performansVeri"}`) {
		t.Fatalf("İki güncellemeden biri kayboldu veya ekran izi değişti. %v %s", err, m)
	}
	if _, _, err := metro(ayar{modul: "performans", guncelle: true}); err == nil {
		t.Fatal("Eksik defterle performans ölçüldü.")
	}
	if m, err := oku(haritaYolu); err != nil || !strings.Contains(m, `{"alan":"veri"}`) || !strings.Contains(m, `{"durum":"durdu"}`) {
		t.Fatal(m, err)
	}
}
