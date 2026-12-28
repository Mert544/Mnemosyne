package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const ornekDers = `## D-006 | aktif
kural: Türkçe, kısa yaz.
kontrol: En başa sonucu koy, en çok 6 satır.
kapsam: Ayrıntı serbest.
kaynak: "özel kaynak"
tekrar: 1
yakaladi: 1
kanit: özel kanıt
denk: 0
son: 2026-01-01
`

func TestDersArama(t *testing.T) {
	f, err := defteriAyir(ornekDers)
	if err != nil {
		t.Fatal(err)
	}
	for sorgu, adet := range map[string]int{
		" d-006 ": 1, "TURKCE kisa": 1, "BAŞA ayrinti": 1, "sonuc": 1,
		"kontrol": 0, "kapsam": 0, "özel": 0, "kısa çiz": 0,
	} {
		if bulunan, err := f.bul(sorgu); err != nil || len(bulunan) != adet {
			t.Errorf("%q için %d ders bekleniyordu, %d bulundu (%v)", sorgu, adet, len(bulunan), err)
		}
	}
}

func TestAyniKuralVeKapsam(t *testing.T) {
	ikinci := strings.Replace(ornekDers, "D-006", "D-007", 1)
	ikinci = strings.Replace(ikinci, "Türkçe, kısa", "TÜRKÇE,   kısa", 1)
	if _, err := defteriAyir(ornekDers + ikinci); err == nil {
		t.Error("Aynı ders farklı numarayla kabul edildi.")
	}
	f, err := defteriAyir(ornekDers + strings.Replace(ikinci, "Ayrıntı serbest.", "her zaman", 1))
	if err != nil {
		t.Fatalf("Farklı kapsamdaki ders reddedildi: %v", err)
	}
	if bulunan, err := f.bul("her zaman"); err != nil || len(bulunan) != 1 || bulunan[0].No != "D-007" {
		t.Errorf("Metinde gösterilmeyen kapsam aranamadı: %+v (%v)", bulunan, err)
	}
}

func TestSonIs(t *testing.T) {
	f, err := defteriAyir(ornekDers)
	if err != nil {
		t.Fatal(err)
	}
	const eski = "## Günlük\n- 2026-01-01 | A | D-099 | Eski iş.\n"
	const son = "- 2026-01-02 | B | D-006, D-006. ÖD-123 D-555ş | Yeni iş.\n"
	p, err := f.devir(eski + son)
	if err != nil || p.Kalan != "Yeni iş." || len(p.Dersler) != 1 || p.Dersler[0].No != "D-006" {
		t.Fatalf("Son iş hatalı: %+v (%v)", p, err)
	}
	for _, hatali := range []string{"- 2026-01-03 | A | iş | ", "- 2026-01-03 | A | iş | D-099", "## Günlük\n" + son} {
		if _, err := f.devir(eski + son + hatali); err == nil {
			t.Errorf("Bozuk son kayıt atlandı: %q", hatali)
		}
	}
}

func TestTurkceSinir(t *testing.T) {
	if n, err := sinir("şen çok 9 satır, en çok 8 satırı, en çok 6 dolu satır."); n != 6 || err != nil {
		t.Errorf("Beklenen sınır 6, okunan %d (%v)", n, err)
	}
}

func geciciDefter(t *testing.T) {
	t.Helper()
	eski, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(eski); err != nil {
			t.Fatal(err)
		}
	})
	if err := os.Mkdir(klasor, 0700); err != nil {
		t.Fatal(err)
	}
}

func TestKararVeDevir(t *testing.T) {
	geciciDefter(t)
	yaz := func(ad, m string) {
		t.Helper()
		if err := os.WriteFile(ad, []byte(m), 0600); err != nil {
			t.Fatal(err)
		}
	}
	okuRapor := func(a ayar) string {
		t.Helper()
		m, err := raporOku(a)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(m, "özel") || strings.Contains(m, `"kaynak":`) || strings.Contains(m, `"kanit":`) {
			t.Fatal("Kaynak veya kanıt devre karıştı.")
		}
		return m
	}
	const harita = `<script id="veri" type="application/json"></script><script id="performansVeri" type="application/json"></script>`
	yaz(asil, ornekDers+"karar: Özetle.\ngerekce: Okuması kolay.\ndayanak: METRO.html\niz: "+iz(harita))
	yaz(hafizaYolu, "## Dersler\n- [D-006] en çok 6 satır | tekrar: 1\n## Günlük\n- 2026-01-01 | A | D-006 | Özetlemeye devam et.")
	yaz(cekirdekYolu, "eski")
	kisa := ayar{devir: true, kisa: true}
	if _, err := raporOku(kisa); err == nil || !strings.Contains(err.Error(), "CEKIRDEK.md") {
		t.Fatalf("Eski çekirdek saptanmadı: %v", err)
	}
	if !strings.Contains(okuRapor(ayar{uret: true, devir: true}), "okunamadı. Uygulamadan önce yeniden incele.") {
		t.Fatal("Eksik dayanak uyarısı yok.")
	}
	yaz(haritaYolu, harita)
	not := okuRapor(kisa)
	metin, surum, _ := strings.Cut(not, "\nSürüm ")
	if !strings.Contains(metin, "[Ayrıntı serbest.] Karar • Özetle. Okuması kolay.") || surum != iz(metin) {
		t.Fatalf("Karar veya sürüm hatalı: %s", not)
	}
	var paket struct {
		Devir   is
		Dersler []ders
	}
	m := okuRapor(ayar{devir: true, json: true, bul: "kolay"})
	if err := json.Unmarshal([]byte(m), &paket); err != nil || len(paket.Devir.Dersler) != 1 || len(paket.Dersler) != 1 {
		t.Fatalf("Gerekçeyle bulunan ders veya devir JSON'da eksik: %s (%v)", m, err)
	}
	kisa.surum = surum
	yaz(haritaYolu, strings.ReplaceAll(harita, "</script>", "{}</script>"))
	if okuRapor(kisa) != "Değişmedi." {
		t.Fatal("Sayaç yenilenince sürüm değişti.")
	}
	yaz(haritaYolu, "Yeni ekran"+harita)
	if guncel := okuRapor(kisa); !strings.Contains(guncel, "değişti. Uygulamadan önce yeniden incele.") || strings.HasSuffix(guncel, surum) {
		t.Fatalf("Yeni sürüm veya uyarı eksik: %s", guncel)
	}
}
