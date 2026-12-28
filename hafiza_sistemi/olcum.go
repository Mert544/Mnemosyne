package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type sayac struct {
	Toplam int `json:"toplam"`
	Ihlal  int `json:"ihlal"`
	Uyari  int `json:"uyari"`
}

func (s *sayac) ekle(ihlal, uyari bool) {
	s.Toplam++
	if ihlal {
		s.Ihlal++
	}
	if uyari {
		s.Uyari++
	}
}

type ozet struct {
	sayac
	Farkli sayac `json:"farkli_ajan"`
	incele bool
}
type olcumler map[string]ozet

var (
	gozlemBaslangici = regexp.MustCompile(`^\s*-\s*\[D-[0-9]+/`)
	gozlem           = regexp.MustCompile(`^- \[(D-[0-9]{3})/([1-9][0-9]*)\] (?:([1-9][0-9]*) dolu satır, sınır ([1-9][0-9]*)|ihlal (var|yok)), yeniden uyarı (var|yok)(?:, ajan (aynı|farklı|bilinmiyor))?\.$`)
	teslimBaslangici = regexp.MustCompile(`^\s*-\s*\[İş/`)
	teslimSatiri     = regexp.MustCompile(`^- \[İş/([0-9a-f]{16})\] ilk kabul (evet|hayır|bilinmiyor), yeniden açıklama (0|[1-9][0-9]*)\.$`)
	bagBaslangici    = regexp.MustCompile(`^\s*-\s*\[Sonuç/`)
	bagSatiri        = regexp.MustCompile(`^- \[Sonuç/([0-9a-f]{16})\] ajan (aynı|farklı|bilinmiyor), D-006/(yok|[1-9][0-9]*)\.$`)
)

// Önerilen kaydı eski satırlarla birlikte doğrula, dosyayı değiştirme.
func olcumSatirlari(m, yeni string) []string {
	satirlar := strings.Split(m, "\n")
	if yeni != "" {
		satirlar = append(satirlar, yeni)
	}
	return satirlar
}

func olcumOku(m string) (olcumler, error) {
	return gozlemleriSay(m, "")
}

func gozlemleriSay(m, yeni string) (olcumler, error) {
	grup := olcumler{}
	satirlar := olcumSatirlari(m, yeni)
	for i, s := range satirlar {
		aday := yeni != "" && i == len(satirlar)-1
		if !aday && !gozlemBaslangici.MatchString(s) {
			continue
		}
		a := gozlem.FindStringSubmatch(s)
		if a == nil {
			return nil, fmt.Errorf("OLCUM.md satır %d bozuk. Numaralı kaydı kontrol et.", i+1)
		}
		if (a[1] == "D-006") != (a[3] != "") {
			return nil, fmt.Errorf("OLCUM.md satır %d için yanlış ölçüm türü.", i+1)
		}
		kayit := grup[a[1]]
		if n, err := dogal(a[2]); err != nil || n != kayit.Toplam+1 {
			if aday {
				return nil, fmt.Errorf("Kayıt eklenmedi. Sıradaki %s numarası %d.", a[1], kayit.Toplam+1)
			}
			return nil, fmt.Errorf("OLCUM.md satır %d için beklenen sıra %d.", i+1, kayit.Toplam+1)
		}
		ihlal, uyari := a[5] == "var", a[6] == "var"
		if a[3] != "" {
			n, err := dogal(a[3])
			if err != nil {
				return nil, err
			}
			sinir, err := dogal(a[4])
			if err != nil {
				return nil, err
			}
			ihlal = n > sinir
		}
		kayit.ekle(ihlal, uyari)
		if a[7] == "farklı" {
			kayit.Farkli.ekle(ihlal, uyari)
			kayit.incele = ihlal || uyari
		}
		grup[a[1]] = kayit
	}
	return grup, nil
}

func (o ozet) metin(no string) string {
	birim, tur := "iş", "ihlal"
	if no == "D-006" {
		birim, tur = "yanıt", "sınır aşımı"
	}
	diger := "Farklı ajan kaydı yok."
	if f := o.Farkli; f.Toplam > 0 {
		diger = fmt.Sprintf("Farklı ajanla %d işte %d ihlal, %d uyarı.", f.Toplam, f.Ihlal, f.Uyari)
	}
	return fmt.Sprintf("%s • %d %s, %d %s, %d yeniden uyarı. %s Sıradaki kayıt %d.", no, o.Toplam, birim, o.Ihlal, tur, o.Uyari, diger, o.Toplam+1)
}

func (o ozet) kisa() string {
	if o.Toplam == 0 {
		return "İlk kayıt 1."
	}
	metin := fmt.Sprintf("%d gözlem, %d ihlal, %d uyarı. Sıradaki %d.", o.Toplam, o.Ihlal, o.Uyari, o.Toplam+1)
	if f := o.Farkli; f.Toplam > 0 {
		metin += fmt.Sprintf("\nFarklı ajanla %d gözlem, %d ihlal, %d uyarı.", f.Toplam, f.Ihlal, f.Uyari)
	}
	return metin
}

type emek struct {
	Toplam   int `json:"toplam"`
	Kabul    int `json:"ilk_kabul"`
	Belirsiz int `json:"belirsiz"`
	Tekrar   int `json:"tekrarli_is"`
	Aciklama int `json:"aciklama"`
}

func emekOku(m string) (emek, error) {
	return teslimleriSay(m, "")
}

type teslimKaydi struct {
	Kod      string
	Kabul    string
	Aciklama int
}

// Sonuç güncellemeleri aynı işin son durumunu taşır. Liste ilk görülme sırasındadır.
func teslimKayitlari(m, yeni string) ([]teslimKaydi, error) {
	type kayit struct {
		kabul string
		adet  int
	}
	isler := map[string]kayit{}
	var sira []string
	satirlar := olcumSatirlari(m, yeni)
	for i, s := range satirlar {
		aday := yeni != "" && i == len(satirlar)-1
		if !aday && !teslimBaslangici.MatchString(s) {
			continue
		}
		a := teslimSatiri.FindStringSubmatch(s)
		if a == nil {
			return nil, fmt.Errorf("OLCUM.md satır %d teslim kaydı bozuk.", i+1)
		}
		n, err := dogal(a[3])
		if err != nil {
			return nil, err
		}
		if a[2] == "evet" && n > 0 {
			return nil, errors.New("Yeniden açıklanan iş ilk teslimde kabul edilmiş sayılamaz.")
		}
		if eski, ok := isler[a[1]]; ok {
			if eski.kabul != "bilinmiyor" || a[2] == "bilinmiyor" || eski.adet > n {
				return nil, fmt.Errorf("OLCUM.md satır %d aynı işi tekrar veya çelişkili kaydediyor.", i+1)
			}
		} else {
			sira = append(sira, a[1])
		}
		isler[a[1]] = kayit{a[2], n}
	}
	liste := make([]teslimKaydi, 0, len(sira))
	for _, kod := range sira {
		r := isler[kod]
		liste = append(liste, teslimKaydi{Kod: kod, Kabul: r.kabul, Aciklama: r.adet})
	}
	return liste, nil
}

func teslimleriSay(m, yeni string) (emek, error) {
	liste, err := teslimKayitlari(m, yeni)
	if err != nil {
		return emek{}, err
	}
	var e emek
	for _, s := range liste {
		e.Toplam++
		if s.Kabul == "evet" {
			e.Kabul++
		}
		if s.Kabul == "bilinmiyor" {
			e.Belirsiz++
		}
		if s.Aciklama > 0 {
			e.Tekrar++
		}
		if s.Aciklama > math.MaxInt-e.Aciklama {
			return emek{}, errors.New("Yeniden açıklama toplamı çok büyük.")
		}
		e.Aciklama += s.Aciklama
	}
	return e, nil
}

// Sıra denetimi ve ekleme aynı kilitte. Geçersiz kayıt dosyaya yazılmaz.
func ekle[T any](yol, satir string, say func(string, string) (T, error)) (T, error) {
	var bos T
	if satir == "" || strings.ContainsAny(satir, "\r\n") {
		return bos, errors.New("Tek satır gerekli.")
	}
	return kilitliEkle(yol, func(m string) (string, T, error) {
		sonuc, err := say(m, satir)
		return satir, sonuc, err
	})
}

// İlgili satırları aynı güncel defterden üretip tek yazmada ekle.
func kilitliEkle[T any](yol string, hazirla func(string) (string, T, error)) (T, error) {
	var bos T
	f, err := kilitliAc(yol)
	if err != nil {
		return bos, err
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		return bos, err
	}
	m, err := temiz(b)
	if err != nil {
		return bos, err
	}
	satir, sonuc, err := hazirla(m)
	if err != nil {
		return bos, err
	}
	if m != "" && !strings.HasSuffix(m, "\n") {
		satir = "\n" + satir
	}
	if _, err = f.WriteString(satir + "\n"); err != nil {
		return bos, err
	}
	if err = f.Sync(); err != nil {
		return bos, err
	}
	return sonuc, nil
}

// Python'un standart girdisi gibi yalnız LF'de yeni satıra geç.
// Yanıtın tamamını tutmadan boş olmayan satırları ve harfleri say.
// Baştaki ve sondaki boşluk harf sayılmaz.
func doluSatirSay(in io.Reader) (int, int, error) {
	sira, ilk, son := 0, 0, 0
	okur := bufio.NewReader(in)
	adet, dolu := 0, false
	for {
		r, boy, err := okur.ReadRune()
		if err == io.EOF {
			if adet == 0 {
				return 0, 0, errors.New("Yanıt boş. Ölçüm yapılmadı.")
			}
			return adet, son - ilk + 1, nil
		}
		if err != nil {
			return 0, 0, err
		}
		if r == utf8.RuneError && boy == 1 {
			return 0, 0, errors.New("Geçersiz UTF-8 metni.")
		}
		sira++
		if !unicode.IsSpace(r) && !(r >= 0x1c && r <= 0x1f) {
			if ilk == 0 {
				ilk = sira
			}
			son = sira
		}
		if r == '\n' {
			dolu = false
		} else if !dolu && !unicode.IsSpace(r) && !(r >= 0x1c && r <= 0x1f) {
			adet++
			dolu = true
		}
	}
}

func yanit(a ayar, in io.Reader) (string, int, error) {
	f, err := defterOku()
	if err != nil {
		return "", 2, err
	}
	return f.yanit(a, in, olcumYolu)
}

func (f defter) yanit(a ayar, in io.Reader, yol string) (string, int, error) {
	d, varMi := f.indeks[a.ders]
	if !varMi {
		return "", 2, errors.New("Bu kodla etkin ders bulunamadı.")
	}
	mesaj := ""
	sonuc := "ihlal " + a.ihlal
	if a.ders == "D-006" {
		adet, harf, err := doluSatirSay(in)
		if err != nil {
			return "", 2, err
		}
		if a.ayrinti {
			return "Ayrıntı veya tam liste istendi. Bu yanıt ölçüm dışında.", 0, nil
		}
		limit, err := sinir(d.Kontrol)
		if err != nil {
			return "", 2, err
		}
		harfSiniri := 0
		if es := harfKurali.FindStringSubmatch(d.Kontrol); es != nil {
			if harfSiniri, err = dogal(es[1]); err != nil {
				return "", 2, err
			}
		}
		if a.buKez > limit {
			harfSiniri = 0 // daha uzun yanıt istendi
		}
		if a.buKez != 0 && a.buKez != limit {
			mesaj = fmt.Sprintf("Bu yanıtta sınır %d satır. Kayıtlı sınır %d olarak kalır.\n", a.buKez, limit)
			limit = a.buKez
		}
		if a.yanit {
			olculen := fmt.Sprintf("%d dolu satır", adet)
			uygun := "Satır sınırına uygun."
			if harfSiniri > 0 {
				olculen += fmt.Sprintf(", %d harf", harf)
				uygun = "Satır ve harf sınırına uygun."
			}
			mesaj += "D-006 • " + olculen + ". "
			var fazla []string
			if adet > limit {
				fazla = append(fazla, fmt.Sprintf("En az %d satır kısalt.", adet-limit))
			}
			if harfSiniri > 0 && harf > harfSiniri {
				fazla = append(fazla, fmt.Sprintf("En az %d harf kısalt.", harf-harfSiniri))
			}
			if len(fazla) > 0 {
				return mesaj + strings.Join(fazla, " "), 1, nil
			}
			return mesaj + uygun, 0, nil
		}
		sonuc = fmt.Sprintf("%d dolu satır, sınır %d", adet, limit)
	}
	satir := fmt.Sprintf("- [%s/%d] %s, yeniden uyarı %s, ajan %s.", d.No, a.kaydet, sonuc, a.uyari, a.ajan)
	grup, err := ekle(yol, satir, gozlemleriSay)
	if err != nil {
		return "", 2, err
	}
	return mesaj + grup[d.No].metin(d.No), 0, nil
}

func teslim(a ayar) (string, error) {
	m, err := oku(hafizaYolu)
	if err != nil {
		return "", err
	}
	return teslimRaporu(a, m, olcumYolu)
}

func teslimRaporu(a ayar, m, yol string) (string, error) {
	satirlar, err := gunluk(m)
	if err != nil {
		return "", err
	}
	son := satirlar[len(satirlar)-1]
	if _, err = isiAyir(son); err != nil {
		return "", err
	}
	var e emek
	if a.emek {
		veri, err := oku(yol)
		if err != nil {
			return "", err
		}
		e, err = emekOku(veri)
		if err != nil {
			return "", err
		}
	} else {
		adet := 0
		for _, s := range satirlar {
			if isKodu(s) == a.teslim {
				if _, err = isiAyir(s); err != nil {
					return "", err
				}
				adet++
			}
		}
		if adet != 1 {
			return "", errors.New("Teslim kodu tam bir günlük kaydıyla eşleşmeli.")
		}
		satir := fmt.Sprintf("- [İş/%s] ilk kabul %s, yeniden açıklama %d.", a.teslim, a.kabul, a.aciklama)
		e, err = ekle(yol, satir, teslimleriSay)
		if err != nil {
			return "", err
		}
	}
	if a.json {
		return jsonMetni(veri{"emek": e, "son_is": isKodu(son)})
	}
	return fmt.Sprintf("Son iş %s • %d iş, %d ilk kabul, %d belirsiz. %d işte %d yeniden açıklama.", isKodu(son), e.Toplam, e.Kabul, e.Belirsiz, e.Tekrar, e.Aciklama), nil
}

// Serbest metin, kimlik veya yanıt gövdesi kabul edilmez.
type sonucGirdisi struct {
	is, kabul, ajan, uyari string
	aciklama, satir, sinir int
}

func sonucOku(in io.Reader) (sonucGirdisi, error) {
	var s sonucGirdisi
	const enCok = 4096
	b, err := io.ReadAll(io.LimitReader(in, enCok+1))
	if err != nil || len(b) > enCok || !utf8.Valid(b) {
		return s, errors.New("Sonuç en çok 4096 baytlık UTF-8 metni olmalı.")
	}
	bozuk := errors.New("Tek JSON nesnesinde is, kabul, aciklama ve ajan gerekli. Ek veya yinelenen alan kullanma.")
	d := json.NewDecoder(bytes.NewReader(b))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return s, bozuk
	}
	alan := map[string]any{
		"is": &s.is, "kabul": &s.kabul, "aciklama": &s.aciklama, "ajan": &s.ajan,
		"satir": &s.satir, "sinir": &s.sinir, "uyari": &s.uyari,
	}
	for d.More() {
		k, err := d.Token()
		ad, ok := k.(string)
		var v json.RawMessage
		if err != nil || !ok || alan[ad] == nil || d.Decode(&v) != nil || string(v) == "null" || json.Unmarshal(v, alan[ad]) != nil {
			return s, bozuk
		}
		delete(alan, ad)
	}
	if t, err := d.Token(); err != nil || t != json.Delim('}') || d.Decode(new(any)) != io.EOF ||
		alan["aciklama"] != nil || !surumKodu.MatchString(s.is) || s.aciklama < 0 ||
		!slices.Contains([]string{"evet", "hayır", "bilinmiyor"}, s.kabul) ||
		!slices.Contains([]string{"aynı", "farklı", "bilinmiyor"}, s.ajan) {
		return s, bozuk
	}
	if len(alan) != 3 && (s.satir <= 0 || s.sinir <= 0 || s.uyari != "var" && s.uyari != "yok") {
		return s, errors.New("D-006 için pozitif satir ve sinir sayılarıyla uyari (var veya yok) birlikte gerekli.")
	}
	return s, nil
}

// Her sonuç önceden yazılmış tek bir teslimi ve varsa hemen önündeki
// D-006 gözlemini işaretler. Eski, bağsız kayıtlar olduğu gibi kalır.
func sonucBaglari(m string) (map[string]veri, error) {
	baglar := map[string]veri{}
	teslimler := map[string]bool{}
	satirlar := strings.Split(m, "\n")
	for i, satir := range satirlar {
		if a := teslimSatiri.FindStringSubmatch(satir); a != nil {
			teslimler[a[1]] = true
		}
		if !bagBaslangici.MatchString(satir) {
			continue
		}
		bag := bagSatiri.FindStringSubmatch(satir)
		if bag == nil || !teslimler[bag[1]] || baglar[bag[1]] != nil {
			return nil, fmt.Errorf("OLCUM.md satır %d için sonuç yinelenmiş veya teslimle eşleşmiyor.", i+1)
		}
		v := veri{"ajan": bag[2]}
		if bag[3] != "yok" {
			g := gozlem.FindStringSubmatch(satirlar[i-1])
			if g == nil || g[1] != "D-006" || g[2] != bag[3] || g[7] != bag[2] || g[3] == "" {
				return nil, fmt.Errorf("OLCUM.md satır %d ile D-006 gözlemi eşleşmiyor.", i+1)
			}
			for ad, sayi := range map[string]string{"sira": g[2], "satir": g[3], "sinir": g[4]} {
				n, err := dogal(sayi)
				if err != nil {
					return nil, errors.New("D-006 gözlemindeki sayı geçersiz.")
				}
				v[ad] = n
			}
			v["uyari"] = g[6]
		}
		baglar[bag[1]] = v
	}
	return baglar, nil
}

func sonucKaydet(in io.Reader) (veri, error) {
	s, err := sonucOku(in)
	if err != nil {
		return nil, err
	}
	return kilitliEkle(olcumYolu, s.hazirla)
}

func (s sonucGirdisi) hazirla(m string) (string, veri, error) {
	h, err := oku(hafizaYolu)
	if err != nil {
		return "", nil, err
	}
	satirlar, err := gunluk(h)
	if err != nil {
		return "", nil, err
	}
	var isSatiri string
	for _, satir := range satirlar {
		if isKodu(satir) != s.is {
			continue
		}
		if isSatiri != "" {
			return "", nil, errors.New("Günlükte aynı iş iki kez yazılmış.")
		}
		isSatiri = satir
	}
	p, err := isiAyir(isSatiri)
	if err != nil {
		return "", nil, errors.New("İş kodu tam bir Günlük satırıyla eşleşmiyor.")
	}
	if s.satir > 0 {
		metin := p.Yapilan + " " + p.Kalan
		if !slices.ContainsFunc(tamEslesmeler(kod, metin), func(e []int) bool { return metin[e[0]:e[1]] == "D-006" }) {
			return "", nil, errors.New("Bu işin notuyla D-006 devredilmemiş.")
		}
	}
	baglar, err := sonucBaglari(m)
	if err != nil {
		return "", nil, err
	}
	grup, err := olcumOku(m)
	if err != nil {
		return "", nil, err
	}
	var eski string
	for _, satir := range strings.Split(m, "\n") {
		if a := teslimSatiri.FindStringSubmatch(satir); a != nil && a[1] == s.is {
			eski = satir
		}
	}
	teslim := fmt.Sprintf("- [İş/%s] ilk kabul %s, yeniden açıklama %d.", s.is, s.kabul, s.aciklama)
	if teslim == eski {
		teslim = ""
	}
	if _, err := teslimleriSay(m, teslim); err != nil {
		return "", nil, err
	}
	var satir []string
	if teslim != "" {
		satir = append(satir, teslim)
	}
	if bag := baglar[s.is]; bag != nil {
		ayni := bag["ajan"] == s.ajan && (s.satir == 0 || bag["satir"] == s.satir && bag["sinir"] == s.sinir && bag["uyari"] == s.uyari)
		if teslim == "" && ayni {
			return "", nil, errors.New("Aynı sonuç zaten kayıtlı; değişiklik yok.")
		}
		if teslim == "" || !ayni {
			return "", nil, errors.New("Bu işin sonucu zaten kayıtlı. Yalnız belirsiz kabul netleştirilebilir.")
		}
	} else {
		sira := "yok"
		if s.satir > 0 {
			sira = strconv.Itoa(grup["D-006"].Toplam + 1)
			satir = append(satir, fmt.Sprintf("- [D-006/%s] %d dolu satır, sınır %d, yeniden uyarı %s, ajan %s.", sira, s.satir, s.sinir, s.uyari, s.ajan))
		}
		satir = append(satir, fmt.Sprintf("- [Sonuç/%s] ajan %s, D-006/%s.", s.is, s.ajan, sira))
	}
	return strings.Join(satir, "\n"), veri{"is": s.is, "kaydedildi": true}, nil
}
