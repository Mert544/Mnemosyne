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
