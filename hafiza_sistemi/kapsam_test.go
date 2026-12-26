package main

import "testing"

// Bir konu için söylenen ders başka konuya önerilmemeli.
func TestYalnizKapsami(t *testing.T) {
	mavi := ders{No: "D-099", etiketler: []string{"renk"}, yalniz: []string{"menu"}}
	f := defter{liste: []ders{mavi}, indeks: map[string]ders{"D-099": mavi}}
	for gorev, beklenen := range map[string]int{"Ana menü renk seçimi": 1, "Harita renk seçimi": 0, "D-099 uygula": 1} {
		s, err := f.oner(gorev)
		if err != nil || len(s) != beklenen {
			t.Fatalf("%q: %d ders, beklenen %d, hata %v", gorev, len(s), beklenen, err)
		}
	}
}
