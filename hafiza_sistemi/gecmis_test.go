package main

import (
	"strings"
	"testing"
)

func TestGecmisAra(t *testing.T) {
	p := bolParcalar("OLCUM.md", "## Kısa liste\n\nKüçük sınavda ajan listeden ders açmadı; her nota bütün dersler giriyor.\n\n## Hız\n\n- Program hızlı açılsın diye Go seçildi.\n", "Günlük")
	s := gecmisAra(p, "kısa liste neden bırakıldı")
	if len(s) == 0 || s[0].Kaynak != "OLCUM.md:3" {
		t.Fatalf("beklenen kayıt gelmedi: %+v", s)
	}
	if s := gecmisAra(p, "Kubernetes dağıtımı nasıl yapılıyor"); len(s) != 0 {
		t.Fatalf("olmayan kayıt uyduruldu: %+v", s)
	}
	if y := yakinBasliklar(p, "Go sürümü"); len(y) != 1 || !strings.HasPrefix(y[0], "[OLCUM.md:7]") {
		t.Fatalf("yakın başlık yanlış: %q", y)
	}
	j := bolParcalar("OLCUM.md", "価格表を追加した。テストは未実行。\n")
	if r := gecmisAra(j, "価格表"); len(r) != 1 {
		t.Fatalf("Japonca kayıt bulunmadı: %+v", r)
	}
	if r := gecmisAra(j, "支払い画面"); len(r) != 0 {
		t.Fatalf("olmayan Japonca kayıt geldi: %+v", r)
	}
	if k := kisalt(strings.Repeat("dolgu ", 80)+"aranan söz", []string{"arana"}); !strings.Contains(k, "aranan") {
		t.Fatalf("ilgili yer kesildi: %s", k)
	}
}
