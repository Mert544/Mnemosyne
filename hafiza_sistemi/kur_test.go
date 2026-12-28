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
