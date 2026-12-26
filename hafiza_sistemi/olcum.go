package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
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

func teslimleriSay(m, yeni string) (emek, error) {
	type kayit struct {
		kabul string
		adet  int
	}
	isler := map[string]kayit{}
	var e emek
	satirlar := olcumSatirlari(m, yeni)
	for i, s := range satirlar {
		aday := yeni != "" && i == len(satirlar)-1
		if !aday && !teslimBaslangici.MatchString(s) {
			continue
		}
		a := teslimSatiri.FindStringSubmatch(s)
		if a == nil {
			return e, fmt.Errorf("OLCUM.md satır %d teslim kaydı bozuk.", i+1)
		}
		n, err := dogal(a[3])
		if err != nil {
			return e, err
		}
		if a[2] == "evet" && n > 0 {
			return e, errors.New("Yeniden açıklanan iş ilk teslimde kabul edilmiş sayılamaz.")
		}
		if eski, ok := isler[a[1]]; ok && (eski.kabul != "bilinmiyor" || a[2] == "bilinmiyor" || eski.adet > n) {
			return e, fmt.Errorf("OLCUM.md satır %d aynı işi tekrar veya çelişkili kaydediyor.", i+1)
		}
		isler[a[1]] = kayit{a[2], n}
	}
	for _, s := range isler {
		e.Toplam++
		if s.kabul == "evet" {
			e.Kabul++
		}
		if s.kabul == "bilinmiyor" {
			e.Belirsiz++
		}
		if s.adet > 0 {
			e.Tekrar++
		}
		if s.adet > math.MaxInt-e.Aciklama {
			return emek{}, errors.New("Yeniden açıklama toplamı çok büyük.")
		}
		e.Aciklama += s.adet
	}
	return e, nil
}

// Sıra denetimi ve ekleme aynı kilitte. Geçersiz kayıt dosyaya yazılmaz.
func ekle[T any](yol, satir string, say func(string, string) (T, error)) (T, error) {
	var bos T
	if satir == "" || strings.ContainsAny(satir, "\r\n") {
		return bos, errors.New("Tek satır gerekli.")
	}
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
	sonuc, err := say(m, satir)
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
// Yanıtın tamamını tutmadan boş olmayan satırları say.
func doluSatirSay(in io.Reader) (int, error) {
	okur := bufio.NewReader(in)
	adet, dolu := 0, false
	for {
		r, boy, err := okur.ReadRune()
		if err == io.EOF {
			if adet == 0 {
				return 0, errors.New("Yanıt boş. Ölçüm yapılmadı.")
			}
			return adet, nil
		}
		if err != nil {
			return 0, err
		}
		if r == utf8.RuneError && boy == 1 {
			return 0, errors.New("Geçersiz UTF-8 metni.")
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
		adet, err := doluSatirSay(in)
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
		if a.buKez != 0 && a.buKez != limit {
			mesaj = fmt.Sprintf("Bu yanıtta sınır %d satır. Kayıtlı sınır %d olarak kalır.\n", a.buKez, limit)
			limit = a.buKez
		}
		if a.yanit {
			mesaj += fmt.Sprintf("D-006 • %d dolu satır. ", adet)
			if adet > limit {
				return mesaj + fmt.Sprintf("En az %d satır kısalt.", adet-limit), 1, nil
			}
			return mesaj + "Satır sınırına uygun.", 0, nil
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
			if iz(s) == a.teslim {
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
		return jsonMetni(veri{"emek": e, "son_is": iz(son)})
	}
	return fmt.Sprintf("Son iş %s • %d iş, %d ilk kabul, %d belirsiz. %d işte %d yeniden açıklama.", iz(son), e.Toplam, e.Kabul, e.Belirsiz, e.Tekrar, e.Aciklama), nil
}
