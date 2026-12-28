package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestYeniDosyaUyarisi(t *testing.T) {
	d := t.TempDir()
	g := func(arg ...string) {
		c := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, arg...)...)
		c.Dir = d
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", arg, b)
		}
	}
	yaz := func(ad, s string) {
		yol := filepath.Join(d, ad)
		if err := os.MkdirAll(filepath.Dir(yol), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(yol, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	eskit := func(ad string) {
		an := time.Now().Add(-time.Hour)
		if err := os.Chtimes(filepath.Join(d, ad), an, an); err != nil {
			t.Fatal(err)
		}
	}
	if s := yeniDosyalar(d, time.Now()); s != "" {
		t.Error("git olmayan klasör:", s)
	}
	yaz(".agents/skills/mnemosyne/SKILL.md", "1")
	yaz("eski.txt", "1")
	yaz("HAFIZA.md", "1")
	yaz(".gitignore", "yoksay/\n")
	g("init", "-q")
	g("add", ".")
	t.Setenv("GIT_COMMITTER_DATE", time.Now().Add(-time.Hour).Format(time.RFC3339))
	g("commit", "-qm", "ilk")
	os.Unsetenv("GIT_COMMITTER_DATE")
	yaz("kullanicinin_notu.txt", "benim")
	eskit("kullanicinin_notu.txt")
	once := time.Now().Add(-time.Minute) // son kayıt anı
	if s := yeniDosyalar(d, once); strings.Contains(s, "kullanicinin") || strings.Contains(s, "eski.txt") {
		t.Error("eski dosya yeni sayıldı:", s)
	}
	yaz("eski.txt", "değişti")
	yaz("HAFIZA.md", "2")
	yaz("yoksay/x.txt", "x")
	if s := yeniDosyalar(d, once); s != "" {
		t.Error("yeni dosya yokken uyardı:", s)
	}
	yaz("rapor taslağı.md", "x")
	if s := yeniDosyalar(d, once); !strings.Contains(s, "1 yeni dosya") || !strings.Contains(s, "rapor taslağı.md") || !strings.Contains(s, "D-007") {
		t.Error("izlenmeyen yeni dosya:", s)
	}
	g("add", "rapor taslağı.md")
	if s := yeniDosyalar(d, once); !strings.Contains(s, "rapor taslağı.md") {
		t.Error("eklenmiş dosya:", s)
	}
	g("commit", "-qm", "iş")
	if s := yeniDosyalar(d, once); !strings.Contains(s, "rapor taslağı.md") {
		t.Error("kayıttan önce işlenen dosya:", s)
	}
	if s := yeniDosyalar(d, time.Now().Add(time.Minute)); s != "" {
		t.Error("kayıttan önceki dosya yeniden sorulmaz:", s)
	}
	for _, ad := range []string{"a/1", "a/2", "a/3", "a/4", "a/5", "a/6"} {
		yaz(ad, "x")
	}
	alt := filepath.Join(d, "a") // alt klasörden de aynı sonuç
	if s := yeniDosyalar(alt, once); !strings.Contains(s, "7 yeni dosya") || !strings.Contains(s, "…") {
		t.Error("çok dosya:", s)
	}
	// Uzak dala gönderilmiş, başkasından gelmiş dosyalar sayılmaz.
	uzak := t.TempDir()
	g("init", "-q", "--bare", uzak)
	g("add", "a")
	g("commit", "-qm", "a")
	g("remote", "add", "o", uzak)
	g("push", "-q", "-u", "o", "HEAD")
	if s := yeniDosyalar(d, once); s != "" {
		t.Error("gönderilmiş dosya sayıldı:", s)
	}
}
