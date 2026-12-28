package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestDevamNotu(t *testing.T) {
	eski, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(eski) })
	g := func(arg ...string) {
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, arg...)...)
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", arg, b)
		}
	}
	yaz := func(ad, s string) {
		if err := os.WriteFile(ad, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir("hafiza_sistemi", 0o755); err != nil {
		t.Fatal(err)
	}
	if devamNotu() != "" {
		t.Fatal("not yokken satır çıktı")
	}
	yaz("a.go", "1\n2\n")
	yaz("b.go", "1\n")
	yaz("silinecek.go", "1\n")
	g("init", "-q")
	g("add", "-A")
	g("commit", "-qm", "1")
	yaz("kirli.go", "devirden önce de işlenmemiş\n")

	for _, kotu := range [][]string{{"a.go"}, {"../x: dışarı"}, {"yok.go: olmayan"}, {"a.go: "}} {
		if _, err := ozetleriAyir(kotu); err == nil {
			t.Error("kabul edildi:", kotu)
		}
	}
	ozetler, err := ozetleriAyir([]string{"a.go: toplama burada", "b.go: ayarlar", "silinecek.go: geçici"})
	if err != nil {
		t.Fatal(err)
	}
	if err := dosyaNotuYaz(ozetler); err != nil {
		t.Fatal(err)
	}
	m := devamNotu()
	if !strings.Contains(m, "a.go (2 satır): toplama burada") || strings.Contains(m, "SONRA değişti") || strings.Contains(m, "eskimiş") {
		t.Fatal(m)
	}

	// Oturum yarıda kalmış gibi: biri işlenmiş, biri işlenmemiş, biri yeni, biri silinmiş.
	yaz("b.go", "değişti\n")
	g("commit", "-qam", "2")
	yaz("kirli.go", "sonra da değişti\n")
	yaz("yeni.go", "x\n")
	if err := os.Remove("silinecek.go"); err != nil {
		t.Fatal(err)
	}
	m = devamNotu()
	for _, aranan := range []string{"a.go (2 satır)", "Özeti eskimiş, dosyadan oku: b.go, silinecek.go (artık yok)", "b.go, kirli.go, silinecek.go, yeni.go"} {
		if !strings.Contains(m, aranan) {
			t.Error("eksik:", aranan, "\n"+m)
		}
	}
	if strings.Contains(m, "DOSYA_NOTU") || strings.Contains(m, "b.go (") {
		t.Error("fazla:\n" + m)
	}
	// Yeni devir eski özetleri korur; değişen dosyanın özeti eski kalır.
	if err := dosyaNotuYaz(nil); err != nil {
		t.Fatal(err)
	}
	m = devamNotu()
	if !strings.Contains(m, "a.go (2 satır)") || !strings.Contains(m, "b.go") || strings.Contains(m, "SONRA değişti") {
		t.Fatal(m)
	}
}

func TestBirakAlanSinirlari(t *testing.T) {
	u := strings.Repeat("a", 230)
	s, err := birakSatiri(strings.NewReader(`{"ajan":"A","yapilan":"` + u + `","kalan":"b","yer":"ödeme","uygulanan":"yuvarlama sona","kanit":"test","belirti":"fiş bir kuruş tutmuyor"}`))
	if err != nil {
		t.Fatal(err)
	}
	p, err := isiAyir(s)
	if err != nil {
		t.Fatal(err)
	}
	d := strings.Join(durumSatirlari(p.Yapilan), "\n")
	if !strings.Contains(d, "Karar uygulandı → yuvarlama sona") || strings.Contains(d, "belirti") {
		t.Fatalf("durum yanlış: %s", d)
	}
	if d := strings.Join(durumSatirlari("x [karar, uygulandı: y]"), "\n"); !strings.Contains(d, "kanıtı yok → y") {
		t.Fatalf("kanıtsız karar yapılmış göründü: %s", d)
	}
	_, err = birakSatiri(strings.NewReader(`{"ajan":"A","yapilan":"` + u + u + `","kalan":"b","karar":"` + u + `"}`))
	if err == nil || !strings.Contains(err.Error(), "yapilan 460 harf") || !strings.Contains(err.Error(), "karar 230 harf (sınır 160") {
		t.Fatalf("taşan alanlar birlikte söylenmedi: %v", err)
	}
}

func TestYapistirilanBlok(t *testing.T) {
	yanit := "Bitti.\nÖrnek: ```json\n{}\n```\nKaydım:\n```json\n{\"ajan\":\"B\",\"yapilan\":\"x\",\"kalan\":\"y\",\"karar\":\"\",\"kod\":\"0123456789abcdef\"}\n```\n"
	s, err := birakSatiri(strings.NewReader(yanit))
	if err != nil || !strings.HasSuffix(s, "| B | x | y") {
		t.Fatalf("blok okunmadı: %q %v", s, err)
	}
	for _, kotu := range []string{"blok yok", "```json\n{\"ajan\":\"B\"}\n```", "```json\n{\"ajan\":"} {
		if _, err := birakSatiri(strings.NewReader(kotu)); err == nil {
			t.Fatalf("kabul edildi: %q", kotu)
		}
	}
}

func TestGizliBilgi(t *testing.T) {
	anahtar := "sk-" + strings.Repeat("a1", 12)
	if _, err := birakSatiri(strings.NewReader(`{"ajan":"A","yapilan":"x ` + anahtar + `","kalan":"y"}`)); err == nil || strings.Contains(err.Error(), anahtar) {
		t.Fatalf("anahtar kabul edildi ya da hatada gösterildi: %v", err)
	}
	s, n := gizle("yaz: ali" + "@" + "ornek.com, parola: Abc12345x ve normal token sayısı 300")
	if n != 2 || strings.Contains(s, "Abc12345x") || !strings.Contains(s, "token sayısı 300") {
		t.Fatalf("gizleme yanlış: %d %s", n, s)
	}
}
