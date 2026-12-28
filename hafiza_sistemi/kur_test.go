package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// kurulum/kur.sh: var olanı ezmez, iki kez kurulunca çoğalmaz, sökünce defter kalır.
func TestDuzDosyaKurulumu(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh yok")
	}
	kur, err := filepath.Abs("../kurulum/kur.sh")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	eski := "# Benim kurallarım"
	if err := os.WriteFile(filepath.Join(d, "AGENTS.md"), []byte(eski), 0o644); err != nil {
		t.Fatal(err)
	}
	calistir := func(args ...string) {
		if c, err := exec.Command("sh", append([]string{kur, d}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, c)
		}
	}
	oku := func(ad string) string {
		b, _ := os.ReadFile(filepath.Join(d, ad))
		return string(b)
	}
	calistir()
	if oku("CLAUDE.md") != "" {
		t.Fatal("gösterme kipi dosya yazdı")
	}
	calistir("--kur")
	calistir("--kur")
	if strings.Count(oku("AGENTS.md"), "mnemosyne:basla") != 1 || !strings.Contains(oku("CLAUDE.md"), "@AGENTS.md") {
		t.Fatal("kurulum yanlış")
	}
	calistir("--sok")
	if oku("AGENTS.md") != eski || oku("CLAUDE.md") != "" || !strings.Contains(oku(".mnemosyne/HAFIZA.md"), "## Günlük") {
		t.Fatal("sökme yanlış")
	}
}

// Windows'ta python3 çoğu kez yalnız mağaza kısayoludur. Kanca yine de takılmalı,
// gerçekten çalışmalı; sökünce CRLF dosyalar bayt bayt geri gelmeli.
func TestKurulumPythonTuzagiVeKanca(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh yok")
	}
	kur, err := filepath.Abs("../kurulum/kur.sh")
	if err != nil {
		t.Fatal(err)
	}
	tuzak := t.TempDir()
	for _, ad := range []string{"python3", "python"} {
		if err := os.WriteFile(filepath.Join(tuzak, ad), []byte("#!/bin/sh\necho Python was not found >&2\nexit 49\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	yol := tuzak + string(os.PathListSeparator) + os.Getenv("PATH")
	for _, ayarVar := range []bool{false, true} {
		d := t.TempDir()
		eski := map[string]string{"CLAUDE.md": "# Kural\r\n"}
		if ayarVar {
			eski[".claude/settings.local.json"] = "{\r\n  \"model\": \"x\"\r\n}\r\n"
		}
		for ad, m := range eski {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(d, ad)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(d, ad), []byte(m), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		calistir := func(args ...string) string {
			c := exec.Command("sh", append([]string{kur, d}, args...)...)
			c.Env = append(os.Environ(), "PATH="+yol)
			b, err := c.CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, b)
			}
			return string(b)
		}
		cikti := calistir("--kur")
		calistir("--kur")
		ayar, _ := os.ReadFile(filepath.Join(d, ".claude/settings.local.json"))
		if ayarVar {
			// Var olan dosya Python olmadan değiştirilemez; bunu açıkça söylemeli.
			if !strings.Contains(cikti, "KISMEN kuruldu") || string(ayar) != eski[".claude/settings.local.json"] {
				t.Fatalf("eksik kanca söylenmedi: %s", cikti)
			}
		} else {
			var a struct {
				Hooks map[string][]struct{ Hooks []struct{ Command string } }
			}
			if err := json.Unmarshal(ayar, &a); err != nil || len(a.Hooks["Stop"]) != 1 {
				t.Fatalf("kanca takılmadı: %v %s %s", err, ayar, cikti)
			}
			gecmis := time.Now().Add(-time.Hour)
			if err := os.Chtimes(filepath.Join(d, ".mnemosyne/HAFIZA.md"), gecmis, gecmis); err != nil {
				t.Fatal(err)
			}
			k := exec.Command("sh", "-c", a.Hooks["Stop"][0].Hooks[0].Command)
			k.Env = append(os.Environ(), "CLAUDE_PROJECT_DIR="+filepath.ToSlash(d))
			k.Stdin = strings.NewReader("{}")
			b, _ := k.CombinedOutput()
			if k.ProcessState.ExitCode() != 2 || !strings.Contains(string(b), "güncellenmedi") {
				t.Fatalf("kanca geri çevirmedi: %d %s", k.ProcessState.ExitCode(), b)
			}
		}
		calistir("--sok")
		for ad, m := range eski {
			if b, _ := os.ReadFile(filepath.Join(d, ad)); string(b) != m {
				t.Fatalf("%s geri gelmedi: %q", ad, b)
			}
		}
		if _, err := os.Stat(filepath.Join(d, ".codex/hooks.json")); !os.IsNotExist(err) {
			t.Fatal("kurulumun açtığı ayar dosyası kaldı")
		}
	}
}

// Değişen kararda yalnız yenisi geçerli; eski kararlar çok kayıt sonra da özette kalır.
func TestKurulumKararOzeti(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh yok")
	}
	kur, err := filepath.Abs("../kurulum/kur.sh")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	calistir := func(args ...string) {
		if c, err := exec.Command("sh", args...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, c)
		}
	}
	if err := os.WriteFile(filepath.Join(d, "AGENTS.md"), []byte("# Benim\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	calistir(kur, d, "--kur")
	// Eski sürümün bölümü yenisiyle değişirken AGENTS.md içeri alınmaya devam eder.
	claude := filepath.Join(d, "CLAUDE.md")
	if err := os.WriteFile(claude, []byte("<!-- mnemosyne:basla -->\neski\n<!-- mnemosyne:bitir -->\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	calistir(kur, d, "--kur")
	if c, _ := os.ReadFile(claude); !strings.Contains(string(c), "@AGENTS.md") || !strings.Contains(string(c), "OZET.md") || strings.Contains(string(c), "eski") {
		t.Fatalf("yükseltme yanlış: %s", c)
	}
	kanca := filepath.ToSlash(filepath.Join(d, ".mnemosyne/kanca.sh"))
	calistir(kanca, "karar", "Esik 750 TL olsun", "ilk istek", "--soz", "esik 750 olsun")
	calistir(kanca, "karar", "Desi boleni 3000", "yeni kargo firmasi", "--soz", "3000e boluyorlar")
	h := filepath.Join(d, ".mnemosyne/HAFIZA.md")
	m, err := os.ReadFile(h)
	if err != nil {
		t.Fatal(err)
	}
	m = append(m, strings.Repeat("- 2026-01-02 | a | Ara is. | Devam.\n", 30)...)
	if err := os.WriteFile(h, m, 0o644); err != nil {
		t.Fatal(err)
	}
	calistir(kanca, "karar", "Esik 1500 TL olsun", "muhasebe", "--soz", "1.500 yaptık", "--yerine", "750")
	reddet := func(parca string, args ...string) {
		c, err := exec.Command("sh", append([]string{kanca, "karar"}, args...)...).CombinedOutput()
		if err == nil || !strings.Contains(string(c), parca) {
			t.Errorf("reddedilmedi (%q): %s", parca, c)
		}
	}
	reddet("--soz eksik", "Logo mavi", "istek")
	// Sözde olmayan gün yazılmaz; ısrar edilirse özette işaretlenir.
	reddet("cumartesi", "Açık günler salı ile cumartesi", "istek", "--soz", "Pazartesi açmıyoruz")
	calistir(kanca, "karar", "Açık günler salı ile cumartesi", "istek", "--soz", "Pazartesi açmıyoruz", "--yine")
	// Aynı konuda ikinci karar, eskisinin yeri söylenmeden yazılmaz.
	reddet("Aynı konuda", "Desi boleni artik 4000", "istek", "--soz", "4000 olsun")
	calistir(kanca, "bitti", "Kargo yazildi", "Testler", "unittest")
	ozet, _ := os.ReadFile(filepath.Join(d, ".mnemosyne/OZET.md"))
	for metin, olmali := range map[string]bool{"1500": true, "3000": true, "750": false, "Ara is": false, "DOĞRULA: kullanıcının sözünde yok: cumartesi salı": true, "## Sırada\nTestler": true} {
		if strings.Contains(string(ozet), metin) != olmali {
			t.Errorf("özette %q yanlış:\n%s", metin, ozet)
		}
	}
	// Go'nun taşınabilir sayfası da aynı kararları geçerli sayar.
	eski, _ := os.Getwd()
	if err := os.Chdir(filepath.Join(d, ".mnemosyne")); err != nil {
		t.Fatal(err)
	}
	sayfa, err := tasimaMetni()
	if e := os.Chdir(eski); e != nil {
		t.Fatal(e)
	}
	if err != nil {
		t.Fatal(err)
	}
	sayfa, _, _ = strings.Cut(sayfa, "## İşi bırakırken")
	if !strings.Contains(sayfa, "1500") || !strings.Contains(sayfa, "3000") || strings.Contains(sayfa, "750") {
		t.Errorf("sayfada kararlar yanlış:\n%s", sayfa)
	}
	if web := webCalistir(t, `process.stdout.write(tasimaMetni(G.m).metin.split("## İşi bırakırken")[0])`,
		map[string]string{"m": strings.ReplaceAll(func() string { b, _ := os.ReadFile(h); return string(b) }(), "\r\n", "\n")}); !strings.Contains(web, "1500") || !strings.Contains(web, "3000") || strings.Contains(web, "750") {
		t.Errorf("web sayfasında kararlar yanlış:\n%s", web)
	}
}
