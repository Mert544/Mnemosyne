package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	klasor       = "hafiza_sistemi/"
	asil         = klasor + "DERSLER.md"
	cekirdekYolu = klasor + "CEKIRDEK.md"
	olcumYolu    = klasor + "OLCUM.md"
	veriYolu     = klasor + "VERI.jsonl"
	kanitYolu    = "KANIT.html"
	hafizaYolu   = "HAFIZA.md"
	haritaYolu   = "METRO.html"
)

var (
	baslik      = regexp.MustCompile(`^## (D-[0-9]{3}) \| (aktif|emekli)$`)
	kod         = regexp.MustCompile(`D-[0-9]{3}`)
	surumKodu   = regexp.MustCompile(`^[0-9a-f]{16}$`)
	kisaDers    = regexp.MustCompile(`^- \[(D-[0-9]{3})\] (.+)$`)
	satirKurali = regexp.MustCompile(`en çok ([1-9][0-9]*) (?:dolu )?satır`)
	harfKurali  = regexp.MustCompile(`([1-9][0-9]*) harf`)
	kanit       = regexp.MustCompile(`"[^"]+"|kullanıcı düzeltmesi`)
	dayanaklar  = []string{
		haritaYolu, klasor + "main.go", klasor + "defter.go", klasor + "devir.go",
		klasor + "olcum.go", klasor + "metro.go", klasor + "pano.go", klasor + "performans.go",
		klasor + "kilit_unix.go", klasor + "kilit_windows.go",
		klasor + "denetle.py", klasor + "metro.py", klasor + "gelistirme.py", klasor + "performans.py",
	}
)

func iz(m string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(m)))[:16] }
func temiz(b []byte) (string, error) {
	if !utf8.Valid(b) {
		return "", errors.New("Geçersiz UTF-8 metni.")
	}
	return strings.ReplaceAll(strings.ReplaceAll(string(b), "\r\n", "\n"), "\r", "\n"), nil
}
func oku(ad string) (string, error) {
	b, err := os.ReadFile(ad)
	if err != nil {
		return "", err
	}
	return temiz(b)
}

// Haritanın iki ölçüm alanı, ekran kodunun sürümüne dahil edilmez.
func veriAlani(metin, alan string) (string, string, error) {
	etiket := `<script id="` + alan + `" type="application/json">`
	bas, devam, varMi := strings.Cut(metin, etiket)
	_, son, kapanis := strings.Cut(devam, "</script>")
	if !varMi || !kapanis || strings.Contains(devam, etiket) {
		return "", "", errors.New("Harita veri alanı bozuk.")
	}
	return bas + etiket, "</script>" + son, nil
}
func dosyaIzi(ad string) string {
	if !slices.Contains(dayanaklar, ad) {
		return ""
	}
	yol, err := filepath.EvalSymlinks(ad)
	if err != nil || filepath.ToSlash(yol) != ad {
		return ""
	}
	m, err := oku(ad)
	if err != nil {
		return ""
	}
	if ad == haritaYolu {
		for _, alan := range []string{"veri", "performansVeri"} {
			once, sonra, err := veriAlani(m, alan)
			if err != nil {
				return ""
			}
			m = once + sonra
		}
	}
	return iz(m)
}

type karar struct {
	Secim   string `json:"secim"`
	Gerekce string `json:"gerekce"`
	Dayanak string `json:"dayanak"`
	Durum   string `json:"durum"`
}

// Yalnız devredilebilen alanlar JSON'a çıkar. Kaynak ve kanıt defterde kalır.
type ders struct {
	No           string `json:"no"`
	Kural        string `json:"kural"`
	Kontrol      string `json:"kontrol"`
	Kapsam       string `json:"kapsam"`
	Tekrar       string `json:"tekrar"`
	Karar        *karar `json:"karar,omitempty"`
	etiketler    []string
	yalniz       []string // doluysa ders yalnız bu köklerden biri geçen göreve önerilir
	turler       map[string]int
	tekrar, denk int
	son          time.Time
}
type defter struct {
	liste  []ders
	indeks map[string]ders
}

func dogal(s string) (int, error) {
	if s == "" || strings.Trim(s, "0123456789") != "" {
		return 0, errors.New("Sayı gerekli.")
	}
	return strconv.Atoi(s)
}
func dersOku(no string, a map[string]string) (ders, error) {
	d := ders{No: no, Kural: a["kural"], Kontrol: a["kontrol"], Kapsam: a["kapsam"], Tekrar: a["tekrar"]}
	for _, isim := range []string{"kural", "kontrol", "kapsam", "kaynak", "tekrar", "yakaladi", "denk", "son"} {
		if a[isim] == "" {
			return d, fmt.Errorf("%s boş", isim)
		}
	}
	var err error
	if d.son, err = time.Parse(time.DateOnly, a["son"]); err != nil {
		return d, errors.New("Geçersiz tarih.")
	}
	if d.tekrar, err = dogal(d.Tekrar); err != nil {
		return d, err
	}
	if d.denk, err = dogal(a["denk"]); err != nil {
		return d, err
	}
	if n, e := dogal(a["yakaladi"]); e != nil || n > 0 && a["kanit"] == "" {
		return d, errors.New("Yakalama sayısını ve kanıtı kontrol et.")
	}
	if d.tekrar > len(kanit.FindAllString(a["kaynak"], -1)) {
		return d, errors.New("Tekrar sayısının kaynağı eksik.")
	}
	for _, kok := range strings.Fields(sadelestir(a["etiket"])) {
		if strings.IndexFunc(kok, func(r rune) bool { return !unicode.IsLetter(r) }) != -1 {
			return d, errors.New("Etiketler boşlukla ayrılan tek sözcükler olmalı.")
		}
		if !slices.Contains(d.etiketler, kok) {
			d.etiketler = append(d.etiketler, kok)
		}
	}
	// Birden çok yer boşluk ya da virgülle yazılır; biri uysa yeter.
	d.yalniz = strings.FieldsFunc(sadelestir(a["yalniz"]), func(r rune) bool { return r == ',' || unicode.IsSpace(r) })
	// Hata türü adları serbesttir: yeni bir tür için yalnız "ad=sayı" yazılır.
	d.turler = map[string]int{}
	for _, cift := range strings.Fields(a["turler"]) {
		ad, sayi, var_ := strings.Cut(cift, "=")
		n, err := strconv.Atoi(sayi)
		if !var_ || ad == "" || ad == "unuttu" || err != nil || n < 0 {
			return d, errors.New("turler alanı ad=sayı olmalı; unuttu yerine tekrar kullan.")
		}
		d.turler[ad] += n
	}
	for _, ad := range []string{"karar", "gerekce", "dayanak", "iz"} {
		if _, varMi := a[ad]; !varMi {
			continue
		}
		if a["karar"] == "" || a["gerekce"] == "" || !slices.Contains(dayanaklar, a["dayanak"]) || !surumKodu.MatchString(a["iz"]) {
			return d, errors.New("Karar, gerekçe, dayanak veya iz geçersiz.")
		}
		durum := "değişti"
		switch dosyaIzi(a["dayanak"]) {
		case "":
			durum = "okunamadı"
		case a["iz"]:
			durum = "aynı"
		}
		d.Karar = &karar{a["karar"], a["gerekce"], a["dayanak"], durum}
		break
	}
	return d, nil
}

func defteriAyir(m string) (defter, error) {
	f := defter{indeks: map[string]ders{}}
	numaralar := map[string]bool{}
	kurallar := map[[2]string]bool{}
	for _, parca := range strings.Split("\n"+m, "\n## ")[1:] {
		ad, metin, _ := strings.Cut(parca, "\n")
		es := baslik.FindStringSubmatch("## " + strings.TrimSpace(ad))
		if es == nil {
			return f, errors.New("DERSLER.md başlığı bozuk.")
		}
		no := es[1]
		if numaralar[no] {
			return f, fmt.Errorf("%s iki kez kullanılmış", no)
		}
		numaralar[no] = true
		alan := map[string]string{}
		for _, s := range strings.Split(metin, "\n") {
			k, v, ok := strings.Cut(s, ":")
			if !ok {
				continue
			}
			k = strings.TrimSpace(k)
			if _, varMi := alan[k]; varMi {
				return f, fmt.Errorf("%s içinde %s iki kez yazılmış", no, k)
			}
			alan[k] = strings.TrimSpace(v)
		}
		d, err := dersOku(no, alan)
		if err != nil {
			return f, fmt.Errorf("%s • %w", no, err)
		}
		if es[2] == "emekli" {
			continue
		}
		anahtar := [2]string{strings.Join(strings.Fields(strings.ToLower(d.Kural)), " "), strings.Join(strings.Fields(strings.ToLower(d.Kapsam)), " ")}
		if kurallar[anahtar] {
			return f, fmt.Errorf("%s aynı kural ve kapsamı tekrarlıyor", no)
		}
		kurallar[anahtar] = true
		f.indeks[no] = d
		f.liste = append(f.liste, d)
	}
	if len(f.liste) == 0 || len(f.liste) > 15 {
		return f, errors.New("Etkin ders sayısı 1 ile 15 arasında olmalı.")
	}
	return f, nil
}
func defterOku() (defter, error) {
	m, err := oku(asil)
	if err != nil {
		return defter{}, err
	}
	return defteriAyir(m)
}

// Go'nun \b sınırı yalnız ASCII harflerini tanır. "ÖD-123" ve "6 satırı"
// gibi sözcüklerin içinden ders kodu veya sınır alma.
func tamEslesmeler(kalip *regexp.Regexp, m string) [][]int {
	sozcuk := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }
	return slices.DeleteFunc(kalip.FindAllStringSubmatchIndex(m, -1), func(es []int) bool {
		once, _ := utf8.DecodeLastRuneInString(m[:es[0]])
		sonra, _ := utf8.DecodeRuneInString(m[es[1]:])
		return sozcuk(once) || sozcuk(sonra)
	})
}

func sinir(m string) (int, error) {
	bulunan := tamEslesmeler(satirKurali, m)
	if len(bulunan) != 1 {
		return 0, errors.New("D-006 için tek bir satır sınırı gerekli.")
	}
	es := bulunan[0]
	return dogal(m[es[2]:es[3]])
}
func bolum(m, baslik string) (string, error) {
	// Bölüm başlıklarında ilerle. Binlerce günlük satırını bölüp birleştirme.
	var sonuc string
	bulundu := false
	for len(m) > 0 {
		if !strings.HasPrefix(m, "## ") {
			i := strings.Index(m, "\n## ")
			if i < 0 {
				break
			}
			m = m[i+1:]
		}
		bas, devam, _ := strings.Cut(m, "\n")
		son := len(devam)
		if strings.HasPrefix(devam, "## ") {
			son = 0
		} else if i := strings.Index(devam, "\n## "); i >= 0 {
			son = i + 1
		}
		if bas == baslik || strings.HasPrefix(bas, baslik+" ") {
			if bulundu {
				return "", fmt.Errorf("%s bölümü yinelenmiş", baslik)
			}
			bulundu = true
			sonuc = strings.TrimSpace(devam[:son])
		}
		m = devam[son:]
	}
	if sonuc == "" {
		return "", fmt.Errorf("%s boş veya eksik", baslik)
	}
	return sonuc, nil
}
func (f defter) karsilastir(m string) error {
	b, err := bolum(m, "## Dersler")
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(b) > 2500 {
		return errors.New("Dersler bölümü 2500 karakteri aşıyor.")
	}
	gorulen := map[string]bool{}
	for _, s := range strings.Split(b, "\n") {
		if strings.TrimSpace(s) == "" {
			continue
		}
		a := kisaDers.FindStringSubmatch(s)
		if a == nil {
			return errors.New("HAFIZA.md ders satırı bozuk.")
		}
		d, ok := f.indeks[a[1]]
		if !ok || gorulen[a[1]] {
			return fmt.Errorf("%s etkin değil veya yinelenmiş", a[1])
		}
		gorulen[d.No] = true
		if d.No == "D-006" {
			ilk, e1 := sinir(a[2])
			son, e2 := sinir(d.Kontrol)
			if e1 != nil || e2 != nil || ilk != son {
				return errors.New("D-006 satır sınırı uyuşmuyor.")
			}
		}
		for alan, sayi := range map[string]int{"tekrar": d.tekrar, "denk": d.denk} {
			n := 0
			for _, p := range strings.Split(a[2], "|")[1:] {
				p = strings.TrimSpace(p)
				if !strings.HasPrefix(p, alan) {
					continue
				}
				n++
				if n > 1 || p != fmt.Sprintf("%s: %d", alan, sayi) {
					return fmt.Errorf("%s %s uyuşmuyor", d.No, alan)
				}
			}
			if n == 0 && (alan == "tekrar" && sayi > 0 || alan == "denk" && d.No == "D-003") {
				return fmt.Errorf("%s %s eksik", d.No, alan)
			}
		}
	}
	if len(gorulen) != len(f.liste) {
		return errors.New("HAFIZA.md içinde eksik ders var.")
	}
	return nil
}
func (d ders) kuralMetni() string {
	m := d.Kural + " Kontrol: " + d.Kontrol
	if d.Kapsam != "her zaman" {
		m += " Kapsam: " + d.Kapsam
	}
	return m
}
func (f defter) cekirdek() (string, error) {
	liste := slices.Clone(f.liste)
	slices.SortFunc(liste, func(a, b ders) int {
		if a.tekrar != b.tekrar {
			return b.tekrar - a.tekrar
		}
		return strings.Compare(a.No, b.No)
	})
	var y strings.Builder
	y.WriteString("# Çekirdek (üretilen dosya, elle düzenleme)\nTeslimden önce her maddeyi uygula. Kullanıcı bir şeyi düzeltirse DERSLER.md'ye işle.\n\n")
	for _, d := range liste {
		// Dar ders ("yalniz") her oturuma yüklenmez; yeri geçen görevde nota girer.
		if !d.yerinde(nil, nil) {
			continue
		}
		fmt.Fprintf(&y, "- [%s] %s\n", d.No, d.kuralMetni())
	}
	if utf8.RuneCountInString(y.String()) > 2500 {
		return "", errors.New("Çekirdek 2500 karakteri aşıyor.")
	}
	return y.String(), nil
}

var sade = strings.NewReplacer("ı", "i", "ç", "c", "ğ", "g", "ö", "o", "ş", "s", "ü", "u", "â", "a", "î", "i", "û", "u")

func sadelestir(m string) string {
	m = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, m)
	return sade.Replace(m)
}
func kelimeler(m string) []string {
	return strings.FieldsFunc(sadelestir(m), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}
func kokVar(sozler []string, kok string) bool {
	return slices.ContainsFunc(sozler, func(k string) bool { return strings.HasPrefix(k, kok) })
}
func (f defter) bul(s string) ([]ders, error) {
	sonuc := []ders{}
	ad := strings.ToUpper(strings.TrimSpace(s))
	if kod.FindString(ad) == ad && ad != "" {
		if d, ok := f.indeks[ad]; ok {
			sonuc = append(sonuc, d)
		}
		return sonuc, nil
	}
	aranacak := kelimeler(s)
	if len(aranacak) == 0 {
		return nil, errors.New("Ders kodu veya kelime yaz.")
	}
dersler:
	for _, d := range f.liste {
		// Sunumdaki "Kontrol" ve "Kapsam" etiketleri aramaya katılmaz.
		m := d.Kural + " " + d.Kontrol + " " + d.Kapsam
		if d.Karar != nil {
			m += " " + d.Karar.Secim + " " + d.Karar.Gerekce
		}
		sozler := kelimeler(m)
		for _, a := range aranacak {
			if !kokVar(sozler, a) {
				continue dersler
			}
		}
		sonuc = append(sonuc, d)
	}
	return sonuc, nil
}

// Açıkça istenen dersleri ve silme uyarısını koru. Kalan yerleri görevde
// en çok farklı etiketi bulunan derslerle doldur.
// yer verilirse ve dersin yeri orada ya da görevde geçmiyorsa ders saklanır.
// yer verilmezse belirsizdir: gizlemek yerine gösterilir ve yeri yazılır.
func (f defter) oner(gorev string, yer ...string) ([]ders, error) {
	yerSozleri := kelimeler(strings.Join(yer, " "))
	sozler := kelimeler(gorev)
	if len(sozler) == 0 {
		return nil, errors.New("Bir görev veya ders kodu yaz.")
	}
	sonuc := []ders{}
	ekli := map[string]bool{}
	metin := strings.ToUpper(gorev)
	for _, es := range tamEslesmeler(kod, metin) {
		no := metin[es[0]:es[1]]
		d, ok := f.indeks[no]
		if !ok {
			return nil, fmt.Errorf("%s etkin bir ders değil", no)
		}
		if !ekli[no] {
			sonuc = append(sonuc, d)
			ekli[no] = true
		}
	}
	type aday struct {
		no   string
		puan int
	}
	var adaylar []aday
	genel := 0
	for _, d := range f.liste {
		if ekli[d.No] {
			continue
		}
		// "her": konu sözcüğü geçmese de gelir ve üç ders sınırını tüketmez.
		if slices.Contains(d.yalniz, "her") {
			sonuc = append(sonuc, d)
			genel++
			continue
		}
		if len(yerSozleri) > 0 && !d.yerinde(sozler, yerSozleri) {
			continue
		}
		puan := 0
		for _, kok := range d.etiketler {
			if kokVar(sozler, kok) {
				puan++
			}
		}
		if puan == 0 {
			continue
		}
		if d.No == "D-008" {
			sonuc = append(sonuc, d)
		} else {
			adaylar = append(adaylar, aday{d.No, puan})
		}
	}
	slices.SortFunc(adaylar, func(a, b aday) int {
		if a.puan != b.puan {
			return b.puan - a.puan
		}
		return strings.Compare(a.no, b.no)
	})
	for _, a := range adaylar {
		if len(sonuc)-genel >= 3 {
			break
		}
		sonuc = append(sonuc, f.indeks[a.no])
	}
	return sonuc, nil
}

// turSayimi hataları türüne göre toplar; "unuttu" derslerin tekrar sayacıdır.
func (f defter) turSayimi() string {
	toplam := map[string]int{}
	unuttu := 0
	for _, d := range f.liste {
		unuttu += d.tekrar
		for ad, n := range d.turler {
			toplam[ad] += n
		}
	}
	y := fmt.Sprintf("Hata türleri: unuttu %d", unuttu)
	for _, ad := range slices.Sorted(maps.Keys(toplam)) {
		y += fmt.Sprintf(", %s %d", ad, toplam[ad])
	}
	return y
}

// yerinde: dersin yeri yoksa ya da görevde veya bildirilen yerde geçiyorsa.
func (d ders) yerinde(gorev, yer []string) bool {
	return len(d.yalniz) == 0 || slices.Contains(d.yalniz, "her") ||
		slices.ContainsFunc(d.yalniz, func(k string) bool { return kokVar(gorev, k) || kokVar(yer, k) })
}
