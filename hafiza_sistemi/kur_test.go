package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
