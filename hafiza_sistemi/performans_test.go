package main

import (
	"slices"
	"testing"
)

func TestBoyutlarKarakter(t *testing.T) {
	for _, paket := range []string{"", "./node_modules/js-tiktoken", t.TempDir() + "/js-tiktoken"} {
		t.Setenv("MNEMOSYNE_TOKENIZER", paket)
		birim, n := boyutlar("İş\n", "🧠", "Değişmedi.\n", "")
		if birim != "karakter" || !slices.Equal(n, []int{3, 1, 11, 0}) {
			t.Fatalf("Hatalı sayım: %s %v", birim, n)
		}
	}
}

func TestTekrarSurumu(t *testing.T) {
	r := rapor{devir: is{Kalan: "Bir", Dersler: []ders{{No: "D-006", Kural: "Kısa yaz."}}}, olcum: olcumler{}}
	kisa := r.kisaNot("")
	surum, err := tekrarSurumu(r, kisa)
	if err != nil || r.kisaNot(surum) != "Değişmedi." || r.kisaNot("") != kisa {
		t.Fatalf("Aynı not yanlış değerlendirildi: %s %v", surum, err)
	}
	if _, err := tekrarSurumu(r, kisa+"0"); err == nil {
		t.Fatal("Bozuk sürüm kabul edildi.")
	}
	for _, degisim := range []string{"iş", "ölçüm"} {
		yeni := r
		if degisim == "iş" {
			yeni.devir.Kalan = "Son" // Aynı uzunlukta farklı metin.
		} else {
			yeni.olcum = olcumler{"D-006": {sayac: sayac{Toplam: 1}}}
		}
		if _, err := tekrarSurumu(yeni, kisa); err == nil || yeni.kisaNot(surum) != yeni.kisaNot("") {
			t.Errorf("Değişen %s atlandı.", degisim)
		}
	}
}

func TestHizSirasiVeCikti(t *testing.T) {
	var sira string
	var yollar [3]hizDenemesi
	for i, ad := range []string{"A", "B", "C"} {
		yollar[i] = hizDenemesi{ad, ad, func() (string, error) { sira += ad; return ad, nil }}
	}
	hiz, err := hizOlc(yollar)
	if err != nil || hiz["tur"] != 3 || hiz["motor"] != "Go" || sira != "ABCBCACAB" {
		t.Fatalf("Sıra veya süreler yanlış: %s %v %v", sira, hiz, err)
	}
	yollar[1].beklenen += "\n"
	if _, err := hizOlc(yollar); err == nil {
		t.Fatal("Farklı çıktılarla süre hesaplandı.")
	}
}
