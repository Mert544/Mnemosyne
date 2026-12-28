package main

import (
	"strings"
	"testing"
	"time"
)

func TestUcKucukParca(t *testing.T) {
	menu := ders{No: "D-001", Kural: "Mavi kullanma.", etiketler: []string{"renk"}, yalniz: []string{"menu"}}
	genel := ders{No: "D-002", Kural: "Gizli bilgiyi yazma.", etiketler: []string{"yayin"}, yalniz: []string{"her"}}
	f := defter{liste: []ders{menu, genel}, indeks: map[string]ders{"D-001": menu, "D-002": genel}}

	// Her yerde geçerli kural, konu sözcüğü geçmese de gelir.
	s, err := f.oner("dosyayı internete koy")
	if err != nil || len(s) != 1 || s[0].No != "D-002" {
		t.Fatalf("genel kural: %v %v", s, err)
	}
	// Yer bildirilmediyse gizleme: göster ve yerini yaz.
	b, _ := f.oner("renk seç")
	if len(b) != 2 || !strings.Contains(f.yerNotu("renk seç", "", b), "Yer belirsiz: D-001 (yalnız: menu)") {
		t.Errorf("belirsiz yer: %v", b)
	}
	// Başka yer bildirildiyse sakla ve yalnız kodla an.
	h, _ := f.oner("renk seç", "harita")
	if u := f.yerNotu("renk seç", "harita", h); len(h) != 1 || !strings.Contains(u, "başka yer için: D-001") || strings.Contains(u, "Mavi") {
		t.Errorf("başka yer: %v %q", h, u)
	}
	if m, _ := f.oner("renk seç", "ana menü"); len(m) != 2 || f.yerNotu("renk seç", "ana menü", m) != "" {
		t.Errorf("yerinde: %v", m)
	}

	if d, err := f.taslak(soz{Soz: "Yazılar büyük olsun", Yer: "belirsiz"}, "2026-01-02"); err != nil || !strings.Contains(d, "kural: [yer belirsiz] ") || strings.Contains(d, "yalniz:") {
		t.Error("yersiz söz kabul edildi")
	}
	d, err := f.taslak(soz{Soz: "Yazılar büyük olsun", Yer: "Ana menü", Durum: "Yeni düğme ekliyorsun."}, "2026-01-02")
	if err != nil || !strings.Contains(d, "## D-003 | aktif") || !strings.Contains(d, "yalniz: ana menu") || !strings.Contains(d, "kural: [yalnız Ana menü] Yazılar") || !strings.Contains(d, "TASLAK") {
		t.Errorf("taslak: %v\n%s", err, d)
	}
	if d, _ := f.taslak(soz{Soz: "Gizli bilgileri yazmasın", Yer: "her"}, "2026-01-02"); !strings.Contains(d, "Kelimesi benzeyen (emin değil): D-002") || !strings.Contains(d, "D-001 Mavi kullanma.") {
		t.Errorf("benzer ders: %s", d)
	}

	kayit := func(ajan, no string, gecti bool) asiSonucu {
		return asiSonucu{Ders: no, Kol: "notlu", Ajan: ajan, Gecti: gecti}
	}
	k := ajanKarnesi([]asiSonucu{
		kayit("B", "D-001", false), kayit("B", "D-001", false), kayit("B", "D-001", true),
		kayit("A", "D-001", true), {Ders: "D-001", Kol: "notsuz", Ajan: "C"},
	}, map[string]string{})
	if !strings.Contains(k, "A\n  yetersiz veri: D-001 1/1\nB\n  zayıf: D-001 1/3") || strings.Contains(k, "\nC") {
		t.Errorf("karne: %s", k)
	}
}

func TestBirdenCokYerdenBiriYeter(t *testing.T) {
	d, err := dersOku("D-001", map[string]string{"yalniz": "kum, kış", "kural": "Fırtına ekleme.", "kontrol": "Bak.", "kapsam": "x.", "kaynak": "kullanıcı, 2026-01-02", "tekrar": "0", "yakaladi": "0", "denk": "0", "son": "2026-01-02", "etiket": "hava"})
	if err != nil {
		t.Fatal(err)
	}
	for yer, beklenen := range map[string]bool{"kış haritası": true, "kum haritası": true, "orman haritası": false} {
		if d.yerinde(nil, kelimeler(yer)) != beklenen {
			t.Errorf("%s: %v", yer, d.yalniz)
		}
	}
}

func TestTazelikYalnizGosterir(t *testing.T) {
	bugun := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	eski := ders{No: "D-001", son: bugun.AddDate(0, 0, -30)}
	yeni := ders{No: "D-002", son: bugun}
	f := defter{liste: []ders{eski, yeni}}
	s := f.tazelik(bugun, []asi{{Ders: "D-002"}}, nil, map[string]string{"D-002": "x"})
	for _, beklenen := range []string{"D-001 (30 gün)", "yeniden sınanmadı: D-002", "Yeni ya da değişen ders"} {
		if !strings.Contains(s, beklenen) {
			t.Errorf("%q yok:\n%s", beklenen, s)
		}
	}
}

func TestTaslakYerBosGecilemez(t *testing.T) {
	f := defter{}
	if _, err := f.taslak(soz{Soz: "Mavi kullanma"}, "2026-01-02"); err == nil || !strings.Contains(err.Error(), "yer boş olamaz") {
		t.Fatal("boş yer kabul edildi:", err)
	}
	d, err := f.taslak(soz{Soz: "Mavi kullanma", Yer: "Her yerde"}, "2026-01-02")
	if err != nil || !strings.Contains(d, "yalniz: her\n") || strings.Contains(d, "[yalnız") {
		t.Fatal(err, d)
	}
}
