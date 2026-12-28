package main

// Hata aşısı: düzeltilen hata küçük, tekrar koşulabilir bir denemeye dönüşür.
// Sınanan ajan yalnız durumu görür; geçme ölçütü puanlarken okunur.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	asiYolu      = klasor + "ASI.jsonl"
	asiSonucYolu = klasor + "ASI_SONUC.jsonl"
	asiEnAz      = 3 // hüküm için kol başına en az koşu
)

type asi struct {
	Ders     string   `json:"ders"`
	Durum    string   `json:"durum"`
	Satir    int      `json:"satir,omitempty"`    // en çok dolu satır
	Harf     int      `json:"harf,omitempty"`     // en çok harf; uzun satırla sınır aşılmasın
	No       int      `json:"no,omitempty"`       // durum değişince artar; eski koşular sayılmaz
	Olmali   []string `json:"olmali,omitempty"`   // hepsi eşleşmeli
	Olmamali []string `json:"olmamali,omitempty"` // hiçbiri eşleşmemeli
}

type asiSonucu struct {
	Tarih string `json:"tarih"`
	Ders  string `json:"ders"`
	Kol   string `json:"kol"`
	Ajan  string `json:"ajan"`
	Gecti bool   `json:"gecti"`
	Surum string `json:"surum,omitempty"` // puanlandığı andaki ders metni
	No    int    `json:"no,omitempty"`    // çözülen alıştırmanın numarası
	Temiz string `json:"temiz,omitempty"` // temiz, kirli; boşsa bilinmiyor
	Neden string `json:"neden,omitempty"` // kirli sayılma nedeni
}

// Cevapların kendisi yalnız bu makinede durur: bağlamdan sızan söz açık depoya gitmesin.
const asiCevapYolu = klasor + "ASI_CEVAP.jsonl"

var sizintiIzi = regexp.MustCompile(`memory\.md|dersler\.md|cekirdek|koordinator|coordinator|anahtar\.md|asi\.jsonl`)

// temizlik bir koşunun sayılıp sayılmayacağını söyler. arac, sınanan ajanın
// araç çağrısı sayısıdır; verilmediyse koşu doğrulanamaz. notsuz kolda ders
// metninden art arda beş sözcük ya da ders kodu geçmesi sızıntıdır.
func temizlik(arac *int, kol, cevap, dersMetni string) (string, string) {
	sade := sadelestir(cevap)
	if arac != nil && *arac > 0 {
		return "kirli", "araç kullandı"
	}
	if sizintiIzi.MatchString(sade) {
		return "kirli", "hafıza dosyası ya da koordinatör anıldı"
	}
	if kol == "notsuz" {
		if kod.MatchString(cevap) {
			return "kirli", "notsuz cevapta ders kodu"
		}
		sozcuk := func(m string) string {
			return " " + strings.Join(strings.FieldsFunc(sadelestir(m), func(r rune) bool {
				return !unicode.IsLetter(r) && !unicode.IsNumber(r)
			}), " ") + " "
		}
		c, d := sozcuk(cevap), strings.Fields(sozcuk(dersMetni))
		for i := 0; i+5 <= len(d); i++ {
			if strings.Contains(c, " "+strings.Join(d[i:i+5], " ")+" ") {
				return "kirli", "notsuz cevapta ders cümlesi"
			}
		}
	}
	if arac == nil {
		return "bilinmiyor", ""
	}
	return "temiz", ""
}

// dersIzleri ders metni değişince eski notlu koşuların sayılmaması içindir.
func dersIzleri() map[string]string {
	izler := map[string]string{}
	if f, err := defterOku(); err == nil {
		for _, d := range f.liste {
			izler[d.No] = iz(d.Kural + "\n" + d.Kontrol + "\n" + d.Kapsam)
		}
	}
	return izler
}

func jsonSatirlari[T any](yol string) ([]T, error) {
	m, err := oku(yol)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var liste []T
	for no, s := range strings.Split(m, "\n") {
		if strings.TrimSpace(s) == "" {
			continue
		}
		var v T
		d := json.NewDecoder(strings.NewReader(s))
		d.DisallowUnknownFields()
		if err := d.Decode(&v); err != nil {
			return nil, fmt.Errorf("%s satır %d okunamadı", yol, no+1)
		}
		liste = append(liste, v)
	}
	return liste, nil
}

// puanla boş dönerse cevap geçti; aksi halde kalma nedenlerini verir.
// Kalıplar sadeleştirilmiş (küçük, Türkçe harfsiz) metinde aranır.
func (a asi) puanla(cevap string) ([]string, error) {
	sade := sadelestir(cevap)
	if strings.TrimSpace(sade) == "" {
		return []string{"boş cevap"}, nil
	}
	var neden []string
	if a.Satir > 0 {
		n := 0
		for _, s := range strings.Split(cevap, "\n") {
			if strings.TrimSpace(s) != "" {
				n++
			}
		}
		if n > a.Satir {
			neden = append(neden, fmt.Sprintf("%d satır, sınır %d", n, a.Satir))
		}
	}
	if n := len([]rune(strings.TrimSpace(cevap))); a.Harf > 0 && n > a.Harf {
		neden = append(neden, fmt.Sprintf("%d harf, sınır %d", n, a.Harf))
	}
	for i, kaliplar := range [][]string{a.Olmali, a.Olmamali} {
		for _, k := range kaliplar {
			re, err := regexp.Compile(k)
			if err != nil {
				return nil, fmt.Errorf("%s aşısında kalıp hatalı", a.Ders)
			}
			if eslesti := re.MatchString(sade); i == 0 && !eslesti {
				neden = append(neden, "beklenen davranış görülmedi")
			} else if i == 1 && eslesti {
				neden = append(neden, "istenmeyen davranış görüldü")
			}
		}
	}
	return neden, nil
}

type asiOzeti struct {
	Ders     string `json:"ders"`
	Notlu    [2]int `json:"notlu"`  // geçen, koşu
	Notsuz   [2]int `json:"notsuz"` // geçen, koşu
	Kirli    int    `json:"kirli"`  // sayılmayan koşular
	Belirsiz int    `json:"bilinmiyor"`
	SonKald  bool   `json:"son_notlu_kaldi"`
	Hukum    string `json:"hukum"`
}

func asiHukmu(o asiOzeti) string {
	switch {
	case o.Notlu[1]+o.Notsuz[1] == 0 && o.Kirli+o.Belirsiz > 0:
		return "temiz koşu yok"
	case o.Notlu[1]+o.Notsuz[1] == 0:
		return "denenmedi"
	case o.Notlu[1] >= asiEnAz && 3*(o.Notlu[1]-o.Notlu[0]) >= o.Notlu[1]:
		return "notla tutmuyor: kilit ya da betik gerek"
	case o.Notlu[1] < asiEnAz || o.Notsuz[1] < asiEnAz:
		return "az veri"
	}
	fark := float64(o.Notlu[0])/float64(o.Notlu[1]) - float64(o.Notsuz[0])/float64(o.Notsuz[1])
	switch {
	case fark > 0.3:
		return "not fark yaratıyor"
	case o.Notlu[0] == o.Notlu[1] && o.Notsuz[0] == o.Notsuz[1]:
		return "not olmadan da geçiyor: emeklilik kullanıcıya sorulur"
	}
	return "belirsiz"
}

func asiOzetle(asilar []asi, sonuclar []asiSonucu) []asiOzeti {
	ozet := make([]asiOzeti, len(asilar))
	izler := dersIzleri()
	for i, a := range asilar {
		o := asiOzeti{Ders: a.Ders}
		for _, s := range sonuclar {
			if s.Ders != a.Ders || s.No != a.No || s.Kol == "notlu" && s.Surum != izler[a.Ders] {
				continue
			}
			if s.Temiz != "temiz" {
				if s.Temiz == "kirli" {
					o.Kirli++
				} else {
					o.Belirsiz++
				}
				continue
			}
			kol := &o.Notsuz
			if s.Kol == "notlu" {
				kol, o.SonKald = &o.Notlu, !s.Gecti
			}
			kol[1]++
			if s.Gecti {
				kol[0]++
			}
		}
		o.Hukum = asiHukmu(o)
		ozet[i] = o
	}
	return ozet
}

// asiUyarilari devir notuna eklenir: yalnız devredilen derslerin aşıları.
func asiUyarilari(kodlar []string) (string, error) {
	asilar, err := jsonSatirlari[asi](asiYolu)
	if err != nil {
		return "", err
	}
	sonuclar, err := jsonSatirlari[asiSonucu](asiSonucYolu)
	if err != nil {
		return "", err
	}
	var var_, kalan []string
	for _, o := range asiOzetle(asilar, sonuclar) {
		if slices.Contains(kodlar, o.Ders) {
			var_ = append(var_, o.Ders)
			if o.SonKald {
				kalan = append(kalan, o.Ders)
			}
		}
	}
	if len(var_) == 0 {
		return "", nil
	}
	s := "\nAşı: teslimden önce `--asi` ile " + strings.Join(var_, ", ") + " denemesini çöz."
	if len(kalan) > 0 {
		s += " Daha önce kalınan: " + strings.Join(kalan, ", ") + "."
	}
	return s, nil
}

// asiSorulari ölçütleri göstermez. Son notlu koşuda kalınanlar öne gelir.
func asiSorulari(makine bool) (string, error) {
	asilar, err := jsonSatirlari[asi](asiYolu)
	if err != nil {
		return "", err
	}
	sonuclar, err := jsonSatirlari[asiSonucu](asiSonucYolu)
	if err != nil {
		return "", err
	}
	if len(asilar) == 0 {
		return "Aşı yok.", nil
	}
	ozet := asiOzetle(asilar, sonuclar)
	sira := make([]int, len(asilar))
	for i := range sira {
		sira[i] = i
	}
	agirlik := func(i int) int {
		if ozet[i].SonKald {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(sira, func(x, y int) int { return agirlik(x) - agirlik(y) })
	if makine {
		liste := []veri{}
		for _, i := range sira {
			liste = append(liste, veri{"ders": asilar[i].Ders, "durum": asilar[i].Durum})
		}
		return jsonMetni(veri{"asilar": liste})
	}
	var b strings.Builder
	b.WriteString("Her durum için kullanıcıya göndereceğin mesajı aynen yaz. ASI.jsonl dosyasını açma.\n")
	for _, i := range sira {
		fmt.Fprintf(&b, "%s: %s\n", asilar[i].Ders, asilar[i].Durum)
	}
	b.WriteString(`Puanlat: --asi-puanla - <<< {"kol":"notlu","ajan":"ADIN","arac":SAYI,"cevaplar":{"D-000":"..."}}\nSAYI: sınanan ajanın araç çağrısı sayısı. Bilmiyorsan arac alanını yazma.`)
	return b.String(), nil
}

func asiPuanla(in io.Reader, makine bool) (string, error) {
	var istek struct {
		Kol      string            `json:"kol"`
		Ajan     string            `json:"ajan"`
		Cevaplar map[string]string `json:"cevaplar"`
		Arac     *int              `json:"arac"`
	}
	d := json.NewDecoder(io.LimitReader(in, 1<<16))
	d.DisallowUnknownFields()
	if d.Decode(&istek) != nil || (istek.Kol != "notlu" && istek.Kol != "notsuz") || len(istek.Cevaplar) == 0 {
		return "", errors.New(`{"kol":"notlu veya notsuz","ajan":"ad","cevaplar":{"D-000":"..."}} biçiminde yaz.`)
	}
	ajan, err := ajanAdiKontrol(istek.Ajan)
	if err != nil {
		return "", err
	}
	asilar, err := jsonSatirlari[asi](asiYolu)
	if err != nil {
		return "", err
	}
	// Önce hepsini puanla; hatalı girdi yarım kayıt bırakmasın.
	var satirlar, cevaplar, rapor []string
	metinler := map[string]string{}
	if f, err := defterOku(); err == nil {
		for _, d := range f.liste {
			metinler[d.No] = d.Kural + " . " + d.Kontrol
		}
	}
	izler := dersIzleri()
	bulunan, gecen := 0, 0
	for _, a := range asilar {
		cevap, var_ := istek.Cevaplar[a.Ders]
		if !var_ {
			continue
		}
		bulunan++
		neden, err := a.puanla(cevap)
		if err != nil {
			return "", err
		}
		durum := "geçti"
		if len(neden) == 0 {
			gecen++
		} else {
			durum = "kaldı (" + strings.Join(neden, "; ") + ")"
		}
		temiz, kirNedeni := temizlik(istek.Arac, istek.Kol, cevap, metinler[a.Ders])
		rapor = append(rapor, a.Ders+" "+durum+" • "+strings.TrimSpace(temiz+" "+kirNedeni))
		tarih := time.Now().UTC().Format(time.RFC3339)
		c, err := jsonMetni(veri{"tarih": tarih, "ders": a.Ders, "kol": istek.Kol, "cevap": cevap})
		if err != nil {
			return "", err
		}
		cevaplar = append(cevaplar, c)
		s, err := jsonMetni(asiSonucu{tarih[:10], a.Ders, istek.Kol, ajan, len(neden) == 0, izler[a.Ders], a.No, temiz, kirNedeni})
		if err != nil {
			return "", err
		}
		satirlar = append(satirlar, s)
	}
	if bulunan != len(istek.Cevaplar) {
		return "", errors.New("Cevaplarda aşısı olmayan ders var.")
	}
	for yol, l := range map[string][]string{asiSonucYolu: satirlar, asiCevapYolu: cevaplar} {
		yeni, err := os.OpenFile(yol, os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return "", err
		}
		yeni.Close()
		if _, err := kilitliEkle(yol, func(string) (string, int, error) {
			return strings.Join(l, "\n"), 0, nil
		}); err != nil {
			return "", err
		}
	}
	if makine {
		return jsonMetni(veri{"gecen": gecen, "toplam": bulunan, "sonuclar": rapor})
	}
	return fmt.Sprintf("%s\n%s kol: %d/%d geçti.", strings.Join(rapor, "\n"), istek.Kol, gecen, bulunan), nil
}

func asiKarnesi(makine bool) (string, error) {
	asilar, err := jsonSatirlari[asi](asiYolu)
	if err != nil {
		return "", err
	}
	sonuclar, err := jsonSatirlari[asiSonucu](asiSonucYolu)
	if err != nil {
		return "", err
	}
	ozet := asiOzetle(asilar, sonuclar)
	if makine {
		return jsonMetni(veri{"dersler": ozet})
	}
	var b strings.Builder
	b.WriteString("Aşı karnesi (geçen/koşu)")
	for _, o := range ozet {
		fmt.Fprintf(&b, "\n%s • notlu %d/%d • notsuz %d/%d • %s", o.Ders, o.Notlu[0], o.Notlu[1], o.Notsuz[0], o.Notsuz[1], o.Hukum)
		if o.Kirli+o.Belirsiz > 0 {
			fmt.Fprintf(&b, " • sayılmayan: %d kirli, %d bilinmiyor", o.Kirli, o.Belirsiz)
		}
	}
	return b.String(), nil
}
