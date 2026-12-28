package main

// Deftere ve dışarı verilen sayfaya şifre, anahtar ya da e-posta girmesin.
// Yalnız belirgin kalıplar yakalanır; temiz çıkması "gizli bilgi yok" demek değildir.

import "regexp"

var (
	sirIzi   = regexp.MustCompile(`sk-[A-Za-z0-9_-]{20,}|gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,}|AKIA[0-9A-Z]{16}|AIza[0-9A-Za-z_-]{30,}|-----BEGIN [A-Z ]*PRIVATE KEY-----|(?i:parola|şifre|sifre|password|passwd|secret|api[_ -]?key|token)\s*[:=]\s*[^\s\[\]"'“”]{8,}`)
	postaIzi = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
)

// gizle eşleşen yerleri kapatır ve kaç yer kapattığını söyler.
func gizle(m string) (string, int) {
	n := len(sirIzi.FindAllString(m, -1)) + len(postaIzi.FindAllString(m, -1))
	return postaIzi.ReplaceAllString(sirIzi.ReplaceAllString(m, "[gizlendi]"), "[gizlendi]"), n
}
