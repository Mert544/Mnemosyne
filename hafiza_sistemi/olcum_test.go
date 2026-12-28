package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func olcumDosyasi(t *testing.T) string {
	t.Helper()
	yol := filepath.Join(t.TempDir(), "OLCUM.md")
	if err := os.WriteFile(yol, []byte("# Ölçüm"), 0600); err != nil {
		t.Fatal(err)
	}
	return yol
}

func TestOlcumYanit(t *testing.T) {
	yol := olcumDosyasi(t)
	if _, err := ekle(yol, "Gizli", gozlemleriSay); err == nil {
		t.Fatal("Ham metin kayıt olarak kabul edildi")
	}
	f := defter{indeks: map[string]ders{"D-006": {No: "D-006", Kontrol: "en çok 6 satır"}}}
	metin := "Gizli\r\n \t\u00a0\r\n" + strings.Repeat("ş", 35000) + "\n"
	for _, d := range []struct {
		args, girdi string
		kod         int
		aranan      string
	}{
		{"--yanit --bu-kez 1", metin, 1, "En az 1 satır kısalt."},
		{"--yanit", metin, 0, "2 dolu satır. Satır sınırına uygun."},
		{"--yanit", "a\rb\n\x1c\n", 0, "1 dolu satır. Satır sınırına uygun."},
		{"--yanit", strings.Repeat("a\n", 6), 0, "6 dolu satır. Satır sınırına uygun."},
		{"--yanit", strings.Repeat("a\n", 7), 1, "En az 1 satır kısalt."},
		{"--yanit --ayrinti", strings.Repeat("a\n", 7), 0, "ölçüm dışında"},
		{"--kaydet 1 --uyari yok", "\r\n\t ", 2, ""},
		{"--kaydet 1 --uyari yok", "a\xff", 2, ""},
		{"--kaydet 1 --uyari yok --bu-kez 1", metin, 0, "1 sınır aşımı"},
		{"--kaydet 2 --uyari var", metin, 0, "2 yanıt, 1 sınır aşımı, 1 yeniden uyarı"},
	} {
		a, err := secenekler(strings.Fields(d.args), io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		s, durum, err := f.yanit(a, strings.NewReader(d.girdi), yol)
		if durum != d.kod || (err != nil) != (d.kod == 2) || !strings.Contains(s, d.aranan) || strings.Contains(s, "Gizli") {
			t.Errorf("%s • kod %d, %.180q, %v", d.args, durum, s, err)
		}
	}
	beklenen := "# Ölçüm\n" +
		"- [D-006/1] 2 dolu satır, sınır 1, yeniden uyarı yok, ajan bilinmiyor.\n" +
		"- [D-006/2] 2 dolu satır, sınır 6, yeniden uyarı var, ajan bilinmiyor.\n"
	if m, err := oku(yol); err != nil || m != beklenen {
		t.Errorf("Yalnız iki sayım saklanmalı • %.250q, %v", m, err)
	}
}

func TestOlcumDersler(t *testing.T) {
	m := "- [D-006/1] 3 dolu satır, sınır 2, yeniden uyarı yok.\n" +
		"- [D-003/1] ihlal yok, yeniden uyarı var, ajan farklı.\n" +
		"- [D-003/2] ihlal var, yeniden uyarı yok, ajan aynı.\n"
	grup, err := olcumOku(m)
	if err != nil || grup["D-006"] != (ozet{sayac: sayac{1, 1, 0}}) ||
		grup["D-003"] != (ozet{sayac{2, 1, 1}, sayac{1, 0, 1}, true}) {
		t.Fatalf("Dersler veya ajanlar karıştı • %+v, %v", grup, err)
	}
	son := "- [D-003/3] ihlal yok, yeniden uyarı yok, ajan farklı."
	if grup, err = olcumOku(m + son); err != nil || grup["D-003"].incele {
		t.Fatalf("Son devir temiz olmalı • %+v, %v", grup, err)
	}
	for _, s := range []string{m, strings.Replace(son, "/3", "/4", 1), "- [D-006/2] ihlal var, yeniden uyarı yok.", "- [D-003/3] bozuk"} {
		if _, err = olcumOku(m + s); err == nil {
			t.Errorf("Hatalı gözlem kabul edildi • %q", s)
		}
	}
}

func TestEmekTeslim(t *testing.T) {
	yol := olcumDosyasi(t)
	if _, err := ekle(yol, "Gizli", teslimleriSay); err == nil {
		t.Fatal("Ham metin teslim olarak kabul edildi")
	}
	const is = "- 2026-01-01 | Ajan | Gizli D-003 D-006 | Ölç"
	const hafiza = "## Günlük\n" + is
	a := ayar{teslim: iz(is), kabul: "bilinmiyor", aciklama: 1, json: true}
	if _, err := teslimRaporu(a, hafiza+"\n"+is, yol); err == nil {
		t.Fatal("İki günlük satırı aynı kodu taşıyor")
	}
	for _, d := range []struct {
		kabul    string
		sayi     int
		beklenen emek
	}{
		{"bilinmiyor", 1, emek{1, 0, 1, 1, 1}},
		{"bilinmiyor", 1, emek{}},
		{"evet", 1, emek{}},
		{"hayır", 0, emek{}},
		{"hayır", 2, emek{1, 0, 0, 1, 2}},
		{"hayır", 2, emek{}},
	} {
		a.kabul, a.aciklama = d.kabul, d.sayi
		s, err := teslimRaporu(a, hafiza, yol)
		if d.beklenen.Toplam == 0 {
			if err == nil {
				t.Errorf("Çelişkili kayıt kabul edildi • %v", d)
			}
			continue
		}
		var rapor struct {
			Emek emek
			Kod  string `json:"son_is"`
		}
		if err != nil || json.Unmarshal([]byte(s), &rapor) != nil || rapor.Kod != a.teslim || rapor.Emek != d.beklenen {
			t.Fatalf("Teslim • %s, %v", s, err)
		}
	}
	m, err := oku(yol)
	if err != nil || strings.Contains(m, "Gizli") || strings.Count(m, "- [İş/") != 2 {
		t.Fatalf("Yalnız iki teslim satırı saklanmalı • %q, %v", m, err)
	}
	if e, err := emekOku(m + "- [İş/1111111111111111] ilk kabul evet, yeniden açıklama 0."); err != nil || e != (emek{2, 1, 0, 1, 2}) {
		t.Fatalf("İlk kabul • %+v, %v", e, err)
	}
	if _, err := emekOku(m + fmt.Sprintf("- [İş/2222222222222222] ilk kabul hayır, yeniden açıklama %d.", math.MaxInt)); err == nil {
		t.Error("Açıklama toplamı taşmamalı")
	}
}

func TestOlcumEszamanli(t *testing.T) {
	yol := olcumDosyasi(t)
	basla, sonuc := make(chan struct{}), make(chan error, 3)
	for _, ders := range []string{"D-003", "D-003", "D-004"} {
		go func() {
			<-basla
			_, err := ekle(yol, "- ["+ders+"/1] ihlal yok, yeniden uyarı yok, ajan farklı.", gozlemleriSay)
			sonuc <- err
		}()
	}
	close(basla)
	basari := 0
	for range 3 {
		if <-sonuc == nil {
			basari++
		}
	}
	m, err := oku(yol)
	if err != nil {
		t.Fatal(err)
	}
	grup, err := olcumOku(m)
	if err != nil || basari != 2 || grup["D-003"].Toplam != 1 || grup["D-004"].Toplam != 1 {
		t.Fatalf("Her ders bir kez kaydolmalı • %d başarılı, %s, %v", basari, m, err)
	}
}

func TestSonucTekIs(t *testing.T) {
	geciciDefter(t)
	const satir = "- 2026-01-01 | Ajan | Gizli D-006 | Devret."
	kod := iz(satir)
	if err := os.WriteFile(hafizaYolu, []byte("## Günlük\n"+satir), 0600); err != nil {
		t.Fatal(err)
	}
	ilk := fmt.Sprintf("- [İş/%s] ilk kabul bilinmiyor, yeniden açıklama 0.", kod)
	if err := os.WriteFile(olcumYolu, []byte(ilk), 0600); err != nil {
		t.Fatal(err)
	}
	girdi := fmt.Sprintf(`{"is":"%s","kabul":"bilinmiyor","aciklama":0,"ajan":"farklı","satir":5,"sinir":4,"uyari":"yok"}`, kod)
	if v, err := sonucKaydet(strings.NewReader(girdi)); err != nil || v["is"] != kod || v["kaydedildi"] != true {
		t.Fatal(v, err)
	}
	if _, err := sonucKaydet(strings.NewReader(girdi)); err == nil || !strings.Contains(err.Error(), "değişiklik yok") {
		t.Fatal("Aynı sonuç tekrarı net mesajla reddedilmedi.", err)
	}
	if _, err := sonucKaydet(strings.NewReader(fmt.Sprintf(`{"is":"%s","kabul":"hayır","aciklama":1,"ajan":"farklı"}`, kod))); err != nil {
		t.Fatal(err)
	}
	m, err := oku(olcumYolu)
	if err != nil || strings.Contains(m, "Gizli") || strings.Count(m, "[Sonuç/") != 1 {
		t.Fatal(m, err)
	}
	if e, err := emekOku(m); err != nil || e != (emek{1, 0, 0, 1, 1}) {
		t.Fatal(e, err)
	}
	if g, err := olcumOku(m); err != nil || g["D-006"].Farkli != (sayac{1, 1, 0}) {
		t.Fatal(g, err)
	}
	if b, err := sonucBaglari(m); err != nil || b[kod]["satir"] != 5 || b[kod]["uyari"] != "yok" || b[kod]["sira"] != 1 {
		t.Fatal(b, err)
	}
	if _, err := sonucBaglari(strings.Replace(m, "ajan farklı,", "ajan aynı,", 1)); err == nil {
		t.Fatal("Yanlış ajanla bağlantı kuruldu.")
	}
}

func TestSonucGirdi(t *testing.T) {
	geciciDefter(t)
	const satir = "- 2026-01-01 | Ajan | ÖD-006 | Son iş."
	if err := os.WriteFile(hafizaYolu, []byte("## Günlük\n"+satir), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(olcumYolu, nil, 0600); err != nil {
		t.Fatal(err)
	}
	bas := fmt.Sprintf(`{"is":"%s","kabul":"evet","ajan":"aynı"`, iz(satir))
	for _, son := range []string{`}`, `,"aciklama":null}`, `,"aciklama":0,"ajan":"farklı"}`, `,"aciklama":0,"metin":"Gizli"}`, `,"aciklama":0}{}`, `,"aciklama":0,"satir":1}`, `,"aciklama":0,"satir":1,"sinir":6,"uyari":"var"}`, strings.Repeat(" ", 4096) + `,"aciklama":0}`} {
		if _, err := sonucKaydet(strings.NewReader(bas + son)); err == nil || strings.Contains(err.Error(), "Gizli") {
			t.Fatalf("Hatalı giriş kabul edildi veya açıklandı • %v", err)
		}
	}
	if m, err := oku(olcumYolu); err != nil || m != "" {
		t.Fatal("Geçersiz kayıt defteri değiştirdi.")
	}
	if _, err := sonucKaydet(strings.NewReader(bas + `,"aciklama":0}`)); err != nil {
		t.Fatal(err)
	}
	if m, err := oku(olcumYolu); err != nil || strings.Contains(m, "[D-006/") || !strings.Contains(m, "D-006/yok.") {
		t.Fatal(m, err)
	}
}

func TestPanoOnizleme(t *testing.T) {
	geciciDefter(t)
	const satir = "- 2026-01-01 | Ajan | Teslim | Devret."
	if err := os.WriteFile(hafizaYolu, []byte("## Günlük\n"+satir), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(olcumYolu, nil, 0600); err != nil {
		t.Fatal(err)
	}
	const host, oturum = "127.0.0.1:43210", "oturum"
	const adres = "http://" + host
	pano := panoIsleyici(host, oturum, false)
	veri := fmt.Sprintf(`{"is":"%s","kabul":"evet","ajan":"aynı","aciklama":0}`, iz(satir))
	gonder := func(yol, kaynak, anahtar, govde string, beklenen int) {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, adres+yol, strings.NewReader(govde))
		r.Header.Set("Origin", kaynak)
		r.Header.Set("X-Mnemosyne", anahtar)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		pano.ServeHTTP(w, r)
		if w.Code != beklenen || strings.Contains(w.Body.String(), "gizli") {
			t.Fatalf("%s için durum %d • %s", yol, w.Code, w.Body)
		}
	}
	gonder("/sonuc", "http://example.org", oturum, veri, 403)
	gonder("/sonuc", adres, "", veri, 403)
	gonder("/onizle", adres, oturum, `{"metin":"gizli"}`, 400)
	gonder("/sonuc", adres, oturum, strings.Repeat(" ", 4097), 413)
	gonder("/onizle", adres, oturum, veri, 200)
	if m, err := oku(olcumYolu); err != nil || m != "" {
		t.Fatal("Kayıt onaylanmadan defter değişti.")
	}
	gonder("/sonuc", adres, oturum, veri, 200)
	gonder("/sonuc", adres, oturum, veri, 400)
	if m, err := oku(olcumYolu); err != nil || strings.Count(m, "[Sonuç/") != 1 {
		t.Fatal("Sonuç bir kez kaydedilmeli.")
	}
}
