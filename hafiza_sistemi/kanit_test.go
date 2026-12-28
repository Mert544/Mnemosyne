package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func TestKanitSecenekleri(t *testing.T) {
	for _, s := range []string{
		"--kanit --modul gelistirme", "--kanit --veri", "--kanit --guncelle",
		"--kanit --kisa", "--kanit --devir", "--kanit --hafiza", "--kanit --birak 0123456789abcdef",
	} {
		if _, err := secenekler(strings.Fields(s), io.Discard); err == nil {
			t.Errorf("Geçersiz seçenekler kabul edildi • %s", s)
		}
	}
	for _, s := range []string{"--kanit", "--kanit --json"} {
		if _, err := secenekler(strings.Fields(s), io.Discard); err != nil {
			t.Errorf("Geçerli seçenekler reddedildi • %s • %v", s, err)
		}
	}
}

const kanitOrnekOlcum = `# Ölçüm
Gizli görev metni ve müşteri adı burada anlatılır.
- [D-003/1] ihlal yok, yeniden uyarı var, ajan aynı.
- [D-006/1] 5 dolu satır, sınır 6, yeniden uyarı yok, ajan farklı.
- [D-006/2] 7 dolu satır, sınır 6, yeniden uyarı yok, ajan bilinmiyor.
- [İş/aaaaaaaaaaaaaaaa] ilk kabul evet, yeniden açıklama 0.
- [İş/bbbbbbbbbbbbbbbb] ilk kabul bilinmiyor, yeniden açıklama 2.
`

func kanitOrnekVeri(birim string) string {
	return `{"tarih":"2026-01-02T03:04:05Z","surum":"v0.3.3 \"<b>\"","platform":"` + birim + ` <img src=x onerror=alert(1)>","kaynak":"ic-deneme","olcum":{"birim":"token","boyut":{"normal":300,"kisa":100},"devral":{"once":200,"simdi":150},"tekrar":{"ayni":5},"hiz":{"normal_ms":10,"kisa_ms":9,"hazir_ms":1.5,"akista_ms":0.2}}}` + "\n" +
		`{"tarih":"2026-02-03T04:05:06Z","surum":"v0.3.3","platform":"darwin/arm64","kaynak":"ic-deneme","olcum":{"birim":"token","boyut":{"normal":500,"kisa":150},"devral":{"once":240,"simdi":180},"tekrar":{"ayni":7},"hiz":{"normal_ms":12,"kisa_ms":10,"hazir_ms":2.5,"akista_ms":0.3}}}` + "\n"
}

func TestKanitHTMLDegerler(t *testing.T) {
	geciciDefter(t)
	if err := os.WriteFile(veriYolu, []byte(kanitOrnekVeri("darwin/arm64")), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(olcumYolu, []byte(kanitOrnekOlcum), 0600); err != nil {
		t.Fatal(err)
	}
	metin, kod, err := calis(ayar{kanit: true}, strings.NewReader(""))
	if err != nil || kod != 0 {
		t.Fatalf("Kanıt sayfası üretilemedi • %d %v", kod, err)
	}
	if !strings.Contains(metin, "KANIT.html") || !strings.Contains(metin, "2 iç deneme kaydı") {
		t.Errorf("Özet beklenen bilgiyi taşımıyor • %q", metin)
	}
	b, err := os.ReadFile(kanitYolu)
	if err != nil {
		t.Fatal(err)
	}
	sayfa := string(b)
	for _, aranan := range []string{
		"İç deneme", "bağımsız doğrulama değil", "2 Ocak 2026", "3 Şubat 2026",
		"≈ %69 azalma", "≈ %25 azalma",
		"<p class=\"kart-sayi\">125 <span class=\"birim\">token</span></p>",
		"<p class=\"kart-sayi\">165 <span class=\"birim\">token</span></p>",
		"<p class=\"kart-sayi\">6 <span class=\"birim\">token</span></p>",
		"<p class=\"kart-sayi\">0.25 <span class=\"birim\">ms</span></p>",
		"2 Ocak 2026 – 3 Şubat 2026", "v0.3.3 (1)", "v0.3.3 &#34;&lt;b&gt;&#34; (1)",
		"İlk kabul", "Belirsiz", "Yeniden açıklanan iş", "Toplam yeniden açıklama",
		"Farklı ajan", "D-006", "D-003",
	} {
		if !strings.Contains(sayfa, aranan) {
			t.Errorf("Sayfada eksik: %s", aranan)
		}
	}
	if strings.Contains(sayfa, "<img") || strings.Contains(sayfa, "Gizli görev") || strings.Contains(sayfa, "müşteri adı") {
		t.Error("Sayfaya ham HTML veya görev metni sızdı.")
	}
	for _, satir := range strings.Split(strings.TrimSpace(kanitOrnekOlcum), "\n") {
		if strings.HasPrefix(satir, "Gizli") && strings.Contains(sayfa, satir) {
			t.Error("OLCUM.md anlatı satırı sayfaya aktarıldı.")
		}
	}
	// Ders ve teslim sayıları tabloda doğru sırada görünmeli.
	dersSatiri := func(no string, sayilar ...string) string {
		s := "<th scope=\"row\">" + no + "</th>"
		for _, n := range sayilar {
			s += "\n            <td class=\"sayi\">" + n + "</td>"
		}
		return s
	}
	for _, parca := range []string{
		dersSatiri("D-006", "2", "1", "0", "1", "0", "0"),
		dersSatiri("D-003", "1", "0", "1", "0", "0", "0"),
		"<span>Kayıtlı iş</span><strong>2</strong>",
		"<span>İlk kabul</span><strong>1</strong>",
		"<span>Belirsiz</span><strong>1</strong>",
		"<span>Yeniden açıklanan iş</span><strong>1</strong>",
		"<span>Toplam yeniden açıklama</span><strong>2</strong>",
	} {
		if !strings.Contains(sayfa, parca) {
			t.Errorf("Sayfada eksik sayı bloğu: %s", parca)
		}
	}
	// Aynı işi yeni sayfaya ekleyince eski sayfa bozulmadan kalır; geçici dosya bırakılmaz.
	kalan, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range kalan {
		if strings.HasPrefix(g.Name(), ".kanit-") {
			t.Errorf("Geçici dosya kaldı: %s", g.Name())
		}
	}
}

func TestKanitJSON(t *testing.T) {
	geciciDefter(t)
	if err := os.WriteFile(veriYolu, []byte(kanitOrnekVeri("darwin/arm64")), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(olcumYolu, []byte(kanitOrnekOlcum), 0600); err != nil {
		t.Fatal(err)
	}
	metin, kod, err := kanitKomutu(ayar{kanit: true, json: true})
	if err != nil || kod != 0 {
		t.Fatalf("JSON üretilemedi • %d %v", kod, err)
	}
	var bilgi kanitBilgi
	if err := json.Unmarshal([]byte(metin), &bilgi); err != nil {
		t.Fatalf("JSON okunamadı • %v", err)
	}
	if bilgi.Dosya != "KANIT.html" || bilgi.Kayit != 2 || bilgi.Ilk != "2026-01-02T03:04:05Z" ||
		bilgi.Son != "2026-02-03T04:05:06Z" || bilgi.Kaynak != "ic-deneme" || bilgi.Surum != programSurumu {
		t.Errorf("Beklenmeyen bilgi • %+v", bilgi)
	}
}

func TestKanitHataEskiSayfayiKorur(t *testing.T) {
	geciciDefter(t)
	const eski = "eski sayfa korunmalı"
	if err := os.WriteFile(kanitYolu, []byte(eski), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(olcumYolu, []byte(kanitOrnekOlcum), 0600); err != nil {
		t.Fatal(err)
	}
	kontrol := func(ad string) {
		t.Helper()
		if _, kod, err := kanitKomutu(ayar{kanit: true}); err == nil || kod == 0 {
			t.Errorf("%s: hata beklenirken başarı döndü.", ad)
		}
		b, err := os.ReadFile(kanitYolu)
		if err != nil || string(b) != eski {
			t.Errorf("%s: eski sayfa değişti veya okunamadı • %q %v", ad, string(b), err)
		}
	}
	kontrol("VERI.jsonl yok")
	if err := os.WriteFile(veriYolu, []byte("bozuk satır\n"), 0600); err != nil {
		t.Fatal(err)
	}
	kontrol("VERI.jsonl bozuk")
	if err := os.WriteFile(veriYolu, []byte(kanitOrnekVeri("darwin/arm64")), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(olcumYolu); err != nil {
		t.Fatal(err)
	}
	kontrol("OLCUM.md yok")
	if err := os.WriteFile(olcumYolu, []byte("# Ölçüm\n- [D-006/2] 5 dolu satır, sınır 6, yeniden uyarı yok.\n"), 0600); err != nil {
		t.Fatal(err)
	}
	kontrol("OLCUM.md sıra hatası")
}

func TestDersDurumuBolumu(t *testing.T) {
	eski, _ := os.Getwd()
	defer os.Chdir(eski)
	os.Chdir("..")
	s, err := dersDurumu()
	if err != nil || !strings.Contains(s, "Hangi ders işe yarıyor?") || !strings.Contains(s, "D-008") || strings.Contains(s, "kaynak:") {
		t.Errorf("%v\n%s", err, s)
	}
}
