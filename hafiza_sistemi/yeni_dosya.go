package main

// D-007 için kilit: kayıt anında bu işte açılan dosyalar kendiliğinden sayılır.

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// yeniDosyalar, son günlük kaydından (sonra) beri açılan dosyaları söyler; git
// yoksa ya da yeni dosya yoksa boş döner. Kaydı engellemez.
func yeniDosyalar(dizin string, sonra time.Time) string {
	b, err := git(dizin, "rev-parse", "--show-toplevel")
	if err != nil {
		return ""
	}
	kok := filepath.FromSlash(strings.TrimSpace(string(b)))
	// Gönderilmiş işlemeler başkasından gelmiş olabilir; yalnız yereldekilere bak.
	aralik := "HEAD"
	if _, err := git(kok, "rev-parse", "--verify", "-q", "@{upstream}"); err == nil {
		aralik = "@{upstream}..HEAD"
	}
	var adlar []string
	for _, arg := range [][]string{
		{"ls-files", "-z", "--others", "--exclude-standard"},
		{"diff", "-z", "--cached", "--name-only", "--diff-filter=A"},
		{"log", "-z", "--name-only", "--diff-filter=A", "--format=", "--since=" + sonra.Format(time.RFC3339), aralik},
	} {
		b, err := git(kok, arg...)
		if err != nil {
			continue
		}
		for _, ad := range strings.Split(string(b), "\x00") {
			ad = strings.TrimLeft(ad, "\n")
			// Mnemosyne'nin --bagla ile kendi koyduğu beceri dosyası ajanın işi değildir.
			if ad == "" || ad == hafizaYolu || strings.HasSuffix(ad, ".agents/skills/mnemosyne/SKILL.md") || slices.Contains(adlar, ad) {
				continue
			}
			// Kullanıcının eskiden bıraktığı dosya sorulmaz.
			if bilgi, err := os.Lstat(filepath.Join(kok, filepath.FromSlash(ad))); err == nil && bilgi.ModTime().After(sonra) {
				adlar = append(adlar, ad)
			}
		}
	}
	if len(adlar) == 0 {
		return ""
	}
	slices.Sort(adlar)
	liste := strings.Join(adlar[:min(len(adlar), 5)], ", ")
	if len(adlar) > 5 {
		liste += ", …"
	}
	return fmt.Sprintf("Uyarı (D-007): bu işte %d yeni dosya açıldı: %s. İstenmediyse birleştir ya da silmeyi sor; gerekliyse nedenini söyle.", len(adlar), liste)
}
