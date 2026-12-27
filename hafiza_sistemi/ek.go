package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

const (
	karneNotu = "Az sayıda gözlemden genelleme çıkarılmaz; bu iç ölçümdür, bağımsız doğrulama değildir."
	kartNotu  = "Yalnız işi gerçekten farklı bir ajan devraldıysa geçerlidir; kart dosyaları ve sayaçları değiştirmez."
)

type bekleyenKaydi struct {
	Kod      string   `json:"kod"`
	Tarih    string   `json:"tarih"`
	Dersler  []string `json:"dersler"`
	Aciklama int      `json:"aciklama"`
}

type bekleyenBilgi struct {
	SonIs    string          `json:"son_is"`
	Toplam   int             `json:"toplam"`
	Bekleyen []bekleyenKaydi `json:"bekleyen"`
}

// Sonucu belirsiz teslimleri yalnız kod, tarih ve etkin ders kodlarıyla göster.
func bekleyenKomutu(a ayar) (string, error) {
	f, err := defterOku()
	if err != nil {
		return "", err
	}
	hafiza, err := oku(hafizaYolu)
	if err != nil {
		return "", err
	}
	olcumMetni, err := oku(olcumYolu)
	if err != nil {
		return "", errors.New("Ölçüm defteri OLCUM.md okunamadı.")
	}
	return bekleyenRaporu(f, hafiza, olcumMetni, a.json)
}

func bekleyenRaporu(f defter, hafiza, olcumMetni string, makine bool) (string, error) {
	satirlar, err := gunluk(hafiza)
	if err != nil {
		return "", err
	}
	son := satirlar[len(satirlar)-1]
	if _, err := isiAyir(son); err != nil {
		return "", err
	}
	sonIs := isKodu(son)
	teslimler, err := teslimKayitlari(olcumMetni, "")
	if err != nil {
		return "", err
	}
	bekleyenler := map[string]teslimKaydi{}
	for _, t := range teslimler {
		if t.Kabul == "bilinmiyor" {
			bekleyenler[t.Kod] = t
		}
	}
	liste := make([]bekleyenKaydi, 0, len(bekleyenler))
	gorulen := map[string]bool{}
	for i := len(satirlar) - 1; i >= 0; i-- {
		k := isKodu(satirlar[i])
		t, bekliyor := bekleyenler[k]
		if !bekliyor {
			continue
		}
		if gorulen[k] {
			return "", errors.New("Günlükte aynı iş kodu iki kez var.")
		}
		p, err := isiAyir(satirlar[i])
		if err != nil {
			return "", err
		}
		gorulen[k] = true
		metin := p.Yapilan + " " + p.Kalan
		dersler := []string{}
		for _, es := range tamEslesmeler(kod, metin) {
			no := metin[es[0]:es[1]]
			if _, etkin := f.indeks[no]; etkin && !slices.Contains(dersler, no) {
				dersler = append(dersler, no)
			}
		}
		liste = append(liste, bekleyenKaydi{Kod: k, Tarih: p.Tarih, Dersler: dersler, Aciklama: t.Aciklama})
	}
	if len(gorulen) != len(bekleyenler) {
		return "", errors.New("Teslim kaydı günlükteki bir işle eşleşmiyor.")
	}
	bilgi := bekleyenBilgi{SonIs: sonIs, Toplam: len(liste), Bekleyen: liste}
	if makine {
		return jsonMetni(bilgi)
	}
	var b strings.Builder
	if len(liste) == 0 {
		fmt.Fprintf(&b, "Son iş %s • Bekleyen teslim yok.", sonIs)
		return b.String(), nil
	}
	fmt.Fprintf(&b, "Son iş %s • %d bekleyen teslim", sonIs, len(liste))
	for _, k := range liste {
		fmt.Fprintf(&b, "\n%s • %s", k.Kod, k.Tarih)
		if len(k.Dersler) > 0 {
			fmt.Fprintf(&b, " • %s", strings.Join(k.Dersler, ", "))
		}
		if k.Aciklama > 0 {
			fmt.Fprintf(&b, " • %d yeniden açıklama", k.Aciklama)
		}
	}
	b.WriteString("\nKaydetmek için: ./mnemosyne --teslim KOD --ilk-kabul evet --aciklama N (ret için evet yerine hayır; N en az kayıttaki sayı)")
	return b.String(), nil
}

type karneDersi struct {
	No         string `json:"no"`
	Gozlem     int    `json:"gozlem"`
	Ihlal      int    `json:"ihlal"`
	Uyari      int    `json:"uyari"`
	FarkliAjan sayac  `json:"farkli_ajan"`
	Durum      string `json:"durum"`
}

type karneToplam struct {
	Ders       int   `json:"ders"`
	Gozlem     int   `json:"gozlem"`
	Ihlal      int   `json:"ihlal"`
	Uyari      int   `json:"uyari"`
	FarkliAjan sayac `json:"farkli_ajan"`
	Gozlemsiz  int   `json:"gozlemsiz"`
}

type karneBilgi struct {
	Toplam  karneToplam  `json:"toplam"`
	Dersler []karneDersi `json:"dersler"`
	Not     string       `json:"not"`
}

func karneKomutu(a ayar) (string, error) {
	f, err := defterOku()
	if err != nil {
		return "", err
	}
	olcumMetni, err := oku(olcumYolu)
	if err != nil {
		return "", errors.New("Ölçüm defteri OLCUM.md okunamadı.")
	}
	return karneRaporu(f, olcumMetni, a.json)
}

func karneDurumu(o ozet) string {
	switch {
	case o.Toplam == 0:
		return "gozlem-yok"
	case o.Ihlal > 0 && o.Uyari > 0:
		return "ihlal-ve-uyari-var"
	case o.Ihlal > 0:
		return "ihlal-var"
	case o.Uyari > 0:
		return "uyari-var"
	default:
		return "temiz"
	}
}

func karneYorumu(durum string) string {
	switch durum {
	case "temiz":
		return "Temiz; gözlenen işlerde kural tutmuş."
	case "ihlal-var":
		return "İhlal var; gözlenen işlerde kural aşılmış."
	case "uyari-var":
		return "Yeniden uyarı var; kullanıcı aynı konuyu yeniden söylemiş."
	case "ihlal-ve-uyari-var":
		return "İhlal ve yeniden uyarı var; kural aşılmış, kullanıcı yeniden söylemiş."
	default:
		return "Gözlem yok."
	}
}

func karneRaporu(f defter, olcumMetni string, makine bool) (string, error) {
	gruplar, err := olcumOku(olcumMetni)
	if err != nil {
		return "", err
	}
	bilgi := karneBilgi{Dersler: make([]karneDersi, 0, len(f.liste)), Not: karneNotu}
	bilgi.Toplam.Ders = len(f.liste)
	var gozlemsiz []string
	for _, d := range f.liste {
		o := gruplar[d.No]
		durum := karneDurumu(o)
		bilgi.Dersler = append(bilgi.Dersler, karneDersi{
			No: d.No, Gozlem: o.Toplam, Ihlal: o.Ihlal, Uyari: o.Uyari, FarkliAjan: o.Farkli, Durum: durum,
		})
		bilgi.Toplam.Gozlem += o.Toplam
		bilgi.Toplam.Ihlal += o.Ihlal
		bilgi.Toplam.Uyari += o.Uyari
		bilgi.Toplam.FarkliAjan.Toplam += o.Farkli.Toplam
		bilgi.Toplam.FarkliAjan.Ihlal += o.Farkli.Ihlal
		bilgi.Toplam.FarkliAjan.Uyari += o.Farkli.Uyari
		if o.Toplam == 0 {
			bilgi.Toplam.Gozlemsiz++
			gozlemsiz = append(gozlemsiz, d.No)
		}
	}
	if makine {
		return jsonMetni(bilgi)
	}
	var b strings.Builder
	t := bilgi.Toplam
	fmt.Fprintf(&b, "Ders karnesi • %d etkin ders: %d gözlem, %d ihlal, %d yeniden uyarı, farklı ajan %d (%d ihlal, %d uyarı).",
		t.Ders, t.Gozlem, t.Ihlal, t.Uyari, t.FarkliAjan.Toplam, t.FarkliAjan.Ihlal, t.FarkliAjan.Uyari)
	for _, k := range bilgi.Dersler {
		if k.Gozlem == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n%s • %d gözlem, %d ihlal, %d yeniden uyarı, farklı ajan %d (%d ihlal, %d uyarı) • %s",
			k.No, k.Gozlem, k.Ihlal, k.Uyari, k.FarkliAjan.Toplam, k.FarkliAjan.Ihlal, k.FarkliAjan.Uyari, karneYorumu(k.Durum))
	}
	if len(gozlemsiz) > 0 {
		fmt.Fprintf(&b, "\nGözlem yok (%d): %s", len(gozlemsiz), strings.Join(gozlemsiz, ", "))
	}
	b.WriteString("\nNot: " + karneNotu)
	return b.String(), nil
}

type kartDersi struct {
	No      string `json:"no"`
	Sonraki int    `json:"sonraki"`
	Komut   string `json:"komut"`
	Incele  bool   `json:"incele,omitempty"`
}

type devirKartiBilgi struct {
	Is      string      `json:"is"`
	Kalan   string      `json:"kalan"`
	Ajan    string      `json:"ajan"`
	Dersler []kartDersi `json:"dersler"`
	Sonuc   string      `json:"sonuc"`
	Not     string      `json:"not"`
}

// Kart yalnız okur; sayaçlara ve dosyalara yazmaz.
func devirKartiKomutu(a ayar) (string, error) {
	r, err := raporHazirla(ayar{devir: true, olcum: true})
	if err != nil {
		return "", err
	}
	r.devir.Dersler, err = r.devirDersleri()
	if err != nil {
		return "", err
	}
	kart := devirKartiBilgi{
		Is: r.sonIs, Kalan: r.devir.Kalan, Ajan: "farklı",
		Dersler: make([]kartDersi, 0, len(r.devir.Dersler)),
		Sonuc:   "./mnemosyne --sonuc - --json", Not: kartNotu,
	}
	for _, d := range r.devir.Dersler {
		sonraki := r.olcum[d.No].Toplam + 1
		kart.Dersler = append(kart.Dersler, kartDersi{
			No: d.No, Sonraki: sonraki, Komut: kartKayitKomutu(d.No, sonraki), Incele: r.olcum[d.No].incele,
		})
	}
	if a.json {
		return jsonMetni(kart)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Farklı ajan devir kartı • İş %s\nSırada → %s", kart.Is, kart.Kalan)
	if len(kart.Dersler) == 0 {
		b.WriteString("\nDers seçilmedi; bu iş için ölçüm komutu yok.")
	} else {
		for _, d := range kart.Dersler {
			fmt.Fprintf(&b, "\n%s • Sıradaki gözlem %d: %s", d.No, d.Sonraki, d.Komut)
			if d.Incele {
				b.WriteString(" • Son devirde ihlal veya uyarı vardı. Önce bu dersi kontrol et.")
			}
		}
		b.WriteString("\nVar yaz: D-006 dışındaki derslerde kural aşıldıysa --ihlal var, kullanıcı aynı konuyu yeniden uyardıysa --uyari var. D-006'da yanıtı standart girdiden ver; satır sınırı aşımını komut sayar.")
	}
	b.WriteString("\nTeslim sonucu: ./mnemosyne --sonuc - --json komutunda \"ajan\":\"farklı\" yaz (kabul evet, hayır veya bilinmiyor).\n" + kartNotu)
	return b.String(), nil
}

func kartKayitKomutu(no string, sonraki int) string {
	if no == "D-006" {
		return fmt.Sprintf("./mnemosyne --kaydet %d --uyari yok --ajan farklı", sonraki)
	}
	return fmt.Sprintf("./mnemosyne --ders %s --kaydet %d --ihlal yok --uyari yok --ajan farklı", no, sonraki)
}
