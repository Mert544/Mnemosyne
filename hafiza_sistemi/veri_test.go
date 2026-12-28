package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func TestVeriSecenekleri(t *testing.T) {
	for _, s := range []string{
		"--veri", "--modul gelistirme --veri", "--modul performans --veri --alt boyut",
	} {
		if _, err := secenekler(strings.Fields(s), io.Discard); err == nil {
			t.Errorf("Geçersiz seçenekler kabul edildi • %s", s)
		}
	}
	if _, err := secenekler(strings.Fields("--modul performans --veri --guncelle --json"), io.Discard); err != nil {
		t.Errorf("Geçerli seçenekler reddedildi • %v", err)
	}
}

func TestVeriEkleVeOzet(t *testing.T) {
	geciciDefter(t)
	if _, _, err := veriOzet(false); err == nil {
		t.Error("Veri seti yokken özet hata vermedi.")
	}
	o1 := veri{
		"birim":  "token",
		"boyut":  veri{"normal": 900, "kisa": 400},
		"devral": veri{"once": 500, "simdi": 430},
		"hiz":    veri{"normal_ms": 7.0, "akista_ms": 0.2},
	}
	o2 := veri{
		"birim":  "token",
		"boyut":  veri{"normal": 1000, "kisa": 500},
		"devral": veri{"once": 540, "simdi": 450},
		"hiz":    veri{"normal_ms": 6.0, "akista_ms": 0.1},
	}
	if err := veriEkle(o1); err != nil {
		t.Fatal(err)
	}
	if err := veriEkle(o2); err != nil {
		t.Fatal(err)
	}
	m, err := oku(veriYolu)
	if err != nil || strings.Count(strings.TrimSpace(m), "\n") != 1 {
		t.Fatalf("İki kayıt bekleniyordu • %q %v", m, err)
	}
	for _, s := range strings.Split(strings.TrimSpace(m), "\n") {
		var k veriKaydi
		if err := json.Unmarshal([]byte(s), &k); err != nil || k.Kaynak != "ic-deneme" || k.Surum != programSurumu || k.Platform == "" {
			t.Errorf("Kayıt alanları eksik • %s", s)
		}
	}
	s, rc, err := veriOzet(false)
	if err != nil || rc != 0 || !strings.Contains(s, "2 kayıt") || !strings.Contains(s, "iç deneme") {
		t.Fatalf("Özet metni hatalı • %s %v", s, err)
	}
	j, _, err := veriOzet(true)
	if err != nil {
		t.Fatal(err)
	}
	var ozet struct {
		Kayit    int `json:"kayit"`
		Birimler map[string]struct {
			Kayit    int                `json:"kayit"`
			Medyan   map[string]float64 `json:"medyan"`
			KisaOran float64            `json:"kisaOran"`
		} `json:"birimler"`
	}
	if err := json.Unmarshal([]byte(j), &ozet); err != nil {
		t.Fatal(err)
	}
	g := ozet.Birimler["token"]
	if ozet.Kayit != 2 || g.Kayit != 2 || g.Medyan["boyut.normal"] != 950 || g.Medyan["boyut.kisa"] != 450 || g.Medyan["devral.simdi"] != 440 {
		t.Errorf("Medyanlar hatalı • %s", j)
	}
	if g.KisaOran != 0.474 {
		t.Errorf("Kısa not oranı hatalı • %s", j)
	}
}

func TestVeriBozukSatir(t *testing.T) {
	geciciDefter(t)
	if err := veriEkle(veri{"birim": "karakter"}); err != nil {
		t.Fatal(err)
	}
	f, err := kilitliAc(veriYolu)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("{bozuk\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if _, _, err := veriOzet(false); err == nil {
		t.Error("Bozuk satır reddedilmedi.")
	}
}

func TestVeriGecersizTarih(t *testing.T) {
	geciciDefter(t)
	if err := os.WriteFile(veriYolu, []byte(`{"tarih":"x","surum":"v","platform":"p","kaynak":"ic-deneme","olcum":{"birim":"token"}}`+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := veriOzet(false); err == nil {
		t.Error("Kısa/geçersiz tarih reddedilmedi (özet [:10] diliminde panic riski).")
	}
}

func TestVeriEksikAlan(t *testing.T) {
	geciciDefter(t)
	if err := veriEkle(veri{"birim": "karakter"}); err != nil {
		t.Fatal(err)
	}
	s, rc, err := veriOzet(false)
	if err != nil || rc != 0 {
		t.Fatalf("Yalnız birim içeren geçerli kayıt özetlenemedi • %v", err)
	}
	if strings.Contains(s, "%!") {
		t.Errorf("Eksik median biçim hatası verdi • %s", s)
	}
	if !strings.Contains(s, "—") {
		t.Errorf("Eksik median — ile gösterilmedi • %s", s)
	}
}
