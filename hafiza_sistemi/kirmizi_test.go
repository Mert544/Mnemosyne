package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestKirmiziKanit(t *testing.T) {
	d := t.TempDir()
	onbellek := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", onbellek)
	t.Setenv("HOME", onbellek)
	t.Setenv("LocalAppData", onbellek)
	yol := filepath.Join(d, "h.txt")
	yaz := func(s string) {
		if err := os.WriteFile(yol, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	yaz("bozuk deger\n")
	for _, arg := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "ilk"}} {
		c := exec.Command("git", arg...)
		c.Dir = d
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git: %s", b)
		}
	}
	yaz("dogru iki deger\n")
	ara := "grep -q "
	if runtime.GOOS == "windows" {
		ara = "findstr "
	}
	for komut, beklenen := range map[string]string{
		ara + "iki h.txt":   "KANITLANDI",
		ara + "deger h.txt": "BOŞ TEST",
		ara + "yok h.txt":   "KANIT YOK",
	} {
		s, tamam, err := kirmiziKanit(d, komut, "h.txt")
		if err != nil || !strings.HasPrefix(s, beklenen) || tamam != (beklenen == "KANITLANDI") {
			t.Errorf("%s: %q %v %v", komut, s, tamam, err)
		}
	}
	if b, _ := os.ReadFile(yol); string(b) != "dogru iki deger\n" {
		t.Error("asıl dosya değişti")
	}
	// Test koşamadan kalıyorsa bu kanıt değildir.
	yuklenemez := ara + "iki h.txt || (echo FAIL x [build failed] && exit 1)"
	if s, tamam, err := kirmiziKanit(d, yuklenemez, "h.txt"); err != nil || tamam || !strings.HasPrefix(s, "KANIT SAYILMAZ") || strings.Contains(s, "KANITLANDI") {
		t.Errorf("koşamayan test: %q %v %v", s, tamam, err)
	}
	if s, _, _ := kirmiziKanit(d, ara+"iki h.txt", "h.txt"); !strings.Contains(s, "Önceki kanıt") {
		t.Errorf("önbellek kullanılmadı: %q", s)
	}
	eski := kirmiziSuresi
	defer func() { kirmiziSuresi = eski }()
	kirmiziSuresi = 0
	if s, tamam, err := kirmiziKanit(d, ara+"dogru h.txt", "h.txt"); err != nil || !tamam || !strings.HasPrefix(s, "SINANMADI") {
		t.Errorf("süre aşımı: %q %v %v", s, tamam, err)
	}
	for _, kotu := range []string{"", "../x", "yok.txt"} {
		if _, _, err := kirmiziKanit(d, ara+"iki h.txt", kotu); err == nil {
			t.Errorf("%q kabul edildi", kotu)
		}
	}
}

func TestKirmiziEskiPythonDerlemesi(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 yok")
	}
	d, onbellek := t.TempDir(), t.TempDir()
	t.Setenv("XDG_CACHE_HOME", onbellek)
	t.Setenv("HOME", onbellek)
	yaz := func(ad, s string) {
		if err := os.WriteFile(filepath.Join(d, ad), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	yaz("s.py", "def f(): return 1\n")
	yaz("t.py", "from s import f\nassert f() == 2\n")
	for _, arg := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "ilk"}} {
		c := exec.Command("git", arg...)
		c.Dir = d
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git: %s", b)
		}
	}
	yaz("s.py", "def f(): return 2\n") // aynı boy
	if s, _, err := kirmiziKanit(d, "python3 t.py", "s.py"); err != nil || !strings.HasPrefix(s, "KANITLANDI") {
		t.Errorf("%q %v", s, err)
	}
}

// Düzenlenebilir kurulu projede kopyanın kodu öne konmalı.
func TestPythonYollari(t *testing.T) {
	d := t.TempDir()
	if y := pythonYollari(d, d); len(y) != 0 {
		t.Error("Python olmayan proje:", y)
	}
	if err := os.WriteFile(filepath.Join(d, "pyproject.toml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(d, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if y := pythonYollari(d); len(y) != 2 || y[0] != filepath.Join(d, "src") || y[1] != d {
		t.Error("src önce gelmeli:", y)
	}
}
