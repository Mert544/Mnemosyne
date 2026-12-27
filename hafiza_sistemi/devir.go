package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type is struct {
	Tarih   string `json:"tarih"`
	Ajan    string `json:"ajan"`
	Yapilan string `json:"yapilan"`
	Kalan   string `json:"kalan"`
	Dersler []ders `json:"dersler"`
}

func gunluk(m string) ([]string, error) {
	b, err := bolum(m, "## Günlük")
	if err != nil {
		return nil, err
	}
	var liste []string
	for _, s := range strings.Split(b, "\n") {
		if s = strings.TrimSpace(s); s != "" {
			liste = append(liste, s)
		}
	}
	return liste, nil
}
func isiAyir(s string) (is, error) {
	a := strings.Split(strings.TrimPrefix(s, "- "), "|")
	for i := range a {
		a[i] = strings.TrimSpace(a[i])
	}
	if !strings.HasPrefix(s, "- ") || len(a) != 4 || slices.Contains(a, "") {
		return is{}, errors.New("Son günlük kaydında tarih, ajan, yapılan ve kalan iş olmalı.")
	}
	if _, err := time.Parse(time.DateOnly, a[0]); err != nil {
		return is{}, errors.New("Son günlük kaydının tarihini kontrol et.")
	}
	return is{a[0], a[1], a[2], a[3], []ders{}}, nil
}
func (f defter) devir(m string) (is, error) {
	g, err := gunluk(m)
	if err != nil {
		return is{}, err
	}
	return f.devirSatiri(g[len(g)-1])
}

func (f defter) devirSatiri(s string) (is, error) {
	paket, err := isiAyir(s)
	if err != nil {
		return is{}, err
	}
	ekli := map[string]bool{}
	metin := paket.Yapilan + " " + paket.Kalan
	for _, es := range tamEslesmeler(kod, metin) {
		no := metin[es[0]:es[1]]
		if ekli[no] {
			continue
		}
		d, ok := f.indeks[no]
		if !ok {
			return is{}, fmt.Errorf("Günlükteki %s etkin değil", no)
		}
		paket.Dersler = append(paket.Dersler, d)
		ekli[no] = true
	}
	return paket, nil
}

// Alan adları tam eşleşmelidir. Aynı anahtarı iki kez yazıp ilk değeri
// ezmeye izin verme. Hatalarda kullanıcının metnini gösterme.
func birakSatiri(in io.Reader) (string, error) {
	const sinir = 8192
	b, err := io.ReadAll(io.LimitReader(in, sinir+1))
	if err != nil || len(b) > sinir || !utf8.Valid(b) {
		return "", errors.New("Devir girdisi en çok 8192 baytlık UTF-8 metni olmalı.")
	}
	bozuk := errors.New("Tek JSON nesnesinde ajan, yapilan ve kalan gerekli. Yalnız dersler isteğe bağlı.")
	d := json.NewDecoder(bytes.NewReader(b))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return "", bozuk
	}
	sinirlar := map[string]int{"ajan": 40, "yapilan": 240, "kalan": 240}
	alan := map[string]string{}
	var dersler []string
	for d.More() {
		t, err := d.Token()
		ad, ok := t.(string)
		if err != nil || !ok {
			return "", bozuk
		}
		if ad == "dersler" {
			if dersler != nil || d.Decode(&dersler) != nil || dersler == nil || len(dersler) > 15 {
				return "", errors.New("Dersler en çok 15 etkin kod içeren tek liste olmalı.")
			}
			continue
		}
		var s string
		if sinirlar[ad] == 0 || alan[ad] != "" || d.Decode(&s) != nil {
			return "", bozuk
		}
		if strings.ContainsAny(s, "|\u2028\u2029\ufffd") || strings.IndexFunc(s, unicode.IsControl) >= 0 {
			return "", errors.New("Her alan tek satır olmalı. Dikey çizgi ve denetim karakterleri kullanma.")
		}
		s = strings.TrimSpace(s)
		if s == "" || utf8.RuneCountInString(s) > sinirlar[ad] {
			return "", errors.New("Ajan 1–40, yapılan ve kalan iş ayrı ayrı 1–240 karakter olmalı.")
		}
		alan[ad] = s
	}
	if t, err := d.Token(); err != nil || t != json.Delim('}') || d.Decode(new(any)) != io.EOF || len(alan) != 3 {
		return "", bozuk
	}
	metin := alan["yapilan"] + " " + alan["kalan"]
	ekli := map[string]bool{}
	for _, es := range tamEslesmeler(kod, metin) {
		ekli[metin[es[0]:es[1]]] = true
	}
	var eksik []string
	for _, no := range dersler {
		if no == "" || kod.FindString(no) != no {
			return "", errors.New("Ders kodu D-006 biçiminde olmalı.")
		}
		if !ekli[no] {
			eksik = append(eksik, no)
			ekli[no] = true
		}
	}
	if len(eksik) > 0 {
		alan["yapilan"] += " [" + strings.Join(eksik, ", ") + "]"
	}
	return fmt.Sprintf("- %s | %s | %s | %s", time.Now().Format(time.DateOnly), alan["ajan"], alan["yapilan"], alan["kalan"]), nil
}

// Günlük yalnızca eldeki son iş hâlâ geçerliyse ilerler. Tüm kontroller
// ve ekleme aynı dosya kilidinde, kullanıcı girdisini okuduktan sonra yapılır.
func birak(onceki string, in io.Reader, makine bool) (string, error) {
	if !surumKodu.MatchString(onceki) {
		return "", errors.New("Önce --emek ile son iş kodunu al.")
	}
	satir, err := birakSatiri(in)
	if err != nil {
		return "", err
	}
	bilgi, err := os.Lstat(hafizaYolu)
	if err != nil || !bilgi.Mode().IsRegular() {
		return "", errors.New("HAFIZA.md normal bir dosya olmalı.")
	}
	son, err := ekle(hafizaYolu, satir, func(m, yeni string) (string, error) {
		g, err := gunluk(m)
		if err != nil {
			return "", err
		}
		baslik, _, _ := strings.Cut(m[strings.LastIndex(m, "\n## ")+1:], "\n")
		if baslik != "## Günlük" && !strings.HasPrefix(baslik, "## Günlük ") {
			return "", errors.New("Günlük HAFIZA.md'nin son bölümü olmalı.")
		}
		if iz(g[len(g)-1]) != onceki {
			return "", errors.New("Son iş değişti. Güncel devir notunu oku.")
		}
		gorulen := map[string]bool{iz(yeni): true}
		for _, s := range g {
			if _, err := isiAyir(s); err != nil {
				return "", errors.New("Günlükte eksik veya hatalı kayıt var.")
			}
			k := iz(s)
			if gorulen[k] {
				return "", errors.New("Aynı günlük kaydı ikinci kez yazılamaz.")
			}
			gorulen[k] = true
		}
		r, err := raporHazirla(ayar{devir: true, olcum: true})
		if err != nil {
			return "", err
		}
		if _, err := r.kaynak.devirSatiri(yeni); err != nil {
			return "", errors.New("Yeni kayıt hatalı veya ders etkin değil.")
		}
		olcum, err := oku(olcumYolu)
		if err != nil {
			return "", err
		}
		if _, err := emekOku(olcum); err != nil {
			return "", err
		}
		if _, err := sonucBaglari(olcum); err != nil {
			return "", err
		}
		return iz(yeni), nil
	})
	if err != nil {
		return "", err
	}
	if makine {
		return jsonMetni(veri{"son_is": son})
	}
	return "Son iş " + son, nil
}

func (d ders) metin(kisa bool) string {
	s := fmt.Sprintf("%s (%s tekrar) — %s", d.No, d.Tekrar, d.kuralMetni())
	if kisa {
		s = d.No + " " + d.Kural + " " + d.Kontrol
		if d.Kapsam != "her zaman" {
			s += " [" + d.Kapsam + "]"
		}
	}
	if k := d.Karar; k != nil {
		baslik := "Karar"
		if k.Durum != "aynı" {
			baslik = "Önceki karar"
		}
		s += " " + baslik + " • " + k.Secim + " " + k.Gerekce
		if k.Durum != "aynı" {
			s += " " + k.Dayanak + " " + k.Durum + ". Uygulamadan önce yeniden incele."
		}
	}
	return s
}

type rapor struct {
	sonIs   string
	kaynak  defter
	sayfa   string
	devir   is
	bulunan []ders
	olcum   olcumler
}

func (r rapor) kisaIcerik() string {
	var satir []string
	if r.devir.Kalan != "" {
		satir = append(satir, "Sırada → "+r.devir.Kalan)
	}
	if r.bulunan != nil && len(r.bulunan) == 0 {
		satir = append(satir, "Eşleşen etkin ders yok.")
	}
	gorulen := map[string]bool{}
	for _, d := range slices.Concat(r.devir.Dersler, r.bulunan) {
		if gorulen[d.No] {
			continue
		}
		gorulen[d.No] = true
		satir = append(satir, d.metin(true))
		if r.olcum != nil {
			satir = append(satir, r.olcum[d.No].kisa())
		}
	}
	return strings.Join(satir, "\n")
}

func (r rapor) kisaNot(surum string) string {
	return notuSun(r.kisaIcerik(), surum, false)
}

// Sürüm yalnızca istenen notun içeriğine bağlıdır.
func notuSun(m, onceki string, makine bool) string {
	yeni := iz(m)
	if makine {
		v := veri{"surum": yeni, "degisti": yeni != onceki}
		if yeni != onceki {
			v["not"] = m
		}
		b, _ := jsonMetni(v)
		return b
	}
	if yeni == onceki {
		return "Değişmedi."
	}
	return m + "\nSürüm " + yeni
}

func planOku(a ayar) (string, error) {
	m, err := oku(hafizaYolu)
	if err != nil {
		return "", err
	}
	plan, err := bolum(m, "## Plan")
	if err != nil {
		return "", err
	}
	return notuSun(plan, a.surum, a.json), nil
}

// İki farklı uzunluktaki not aynı doğrulanmış kayıttan üretilir.
func raporHazirla(a ayar) (rapor, error) {
	f, err := defterOku()
	if err != nil {
		return rapor{}, err
	}
	sayfa, err := f.cekirdek()
	if err != nil {
		return rapor{}, err
	}
	var hafiza string
	if a.hafiza || a.devir || a.kisa {
		hafiza, err = oku(hafizaYolu)
		if err != nil {
			return rapor{}, err
		}
		if err = f.karsilastir(hafiza); err != nil {
			return rapor{}, err
		}
	}
	if !a.uret && (a.devir || a.kisa) {
		eski, err := oku(cekirdekYolu)
		if err != nil || eski != sayfa {
			return rapor{}, errors.New("CEKIRDEK.md güncel değil. Dersleri kontrol edip --uret --devir çalıştır.")
		}
	}
	r := rapor{kaynak: f, sayfa: sayfa}
	if a.devir {
		satirlar, hata := gunluk(hafiza)
		if hata != nil {
			return rapor{}, hata
		}
		son := satirlar[len(satirlar)-1]
		r.sonIs = iz(son)
		r.devir, err = f.devirSatiri(son)
		if err != nil {
			return rapor{}, err
		}
	}
	if a.bul != "" {
		r.bulunan, err = f.bul(a.bul)
		if err != nil {
			return rapor{}, err
		}
	}
	if a.olcum {
		m, err := oku(olcumYolu)
		if err != nil {
			return rapor{}, err
		}
		r.olcum, err = olcumOku(m)
		if err != nil {
			return rapor{}, err
		}
	}
	return r, nil
}

func raporOku(a ayar) (string, error) {
	r, err := raporHazirla(a)
	if err != nil {
		return "", err
	}
	if a.kisa {
		return notuSun(r.kisaIcerik(), a.surum, a.json), nil
	}
	if a.json {
		j := veri{}
		if a.devir {
			j["devir"] = r.devir
		}
		if a.bul != "" {
			j["dersler"] = r.bulunan
		}
		if a.olcum {
			j["olcum"] = r.olcum
		}
		return jsonMetni(j)
	}
	if a.uret {
		if err = os.WriteFile(cekirdekYolu, []byte(r.sayfa), 0644); err != nil {
			return "", err
		}
	}
	return r.normalNot(a), nil
}

func (r rapor) normalNot(a ayar) string {
	f, sayfa := r.kaynak, r.sayfa
	var y strings.Builder
	if a.devir {
		p := r.devir
		fmt.Fprintf(&y, "Son iş (%s, %s) — %s\nSıradaki iş — %s\n", p.Tarih, p.Ajan, p.Yapilan, p.Kalan)
		for _, d := range p.Dersler {
			fmt.Fprintln(&y, d.metin(false))
		}
	}
	if a.bul != "" && len(r.bulunan) == 0 {
		fmt.Fprintln(&y, "Eşleşen etkin ders yok.")
	}
	for _, d := range r.bulunan {
		fmt.Fprintln(&y, d.metin(false))
	}
	if a.olcum && len(r.olcum) == 0 {
		fmt.Fprintln(&y, "Henüz numaralı gözlem yok. İlk kayıt numarası 1.")
	}
	for _, no := range slices.Sorted(maps.Keys(r.olcum)) {
		fmt.Fprintln(&y, r.olcum[no].metin(no))
	}
	if a.durum {
		for _, d := range f.liste {
			if k := d.Karar; k != nil {
				imza := dosyaIzi(k.Dayanak)
				if imza == "" {
					imza = "yok"
				}
				fmt.Fprintf(&y, "%s • %s %s • dosya izi %s\n", d.No, k.Dayanak, k.Durum, imza)
			}
			if d.tekrar >= 2 {
				fmt.Fprintf(&y, "%s: %d kez tekrarladı, kural yetmiyor, otomatik kontrol dene\n", d.No, d.tekrar)
			}
			if d.denk >= 5 {
				fmt.Fprintf(&y, "%s: %d kez denk geldi, hata yok: tutuyor (işaret). Emekli etmeden önce tek soruluk notsuz sınav\n", d.No, d.denk)
			} else if gun := int(time.Since(d.son).Hours() / 24); gun >= 14 && d.denk == 0 && d.tekrar < 2 {
				fmt.Fprintf(&y, "%s: %d gündür hiç denk gelmedi, ölçülemedi (emekli etme)\n", d.No, gun)
			}
		}
	}
	fmt.Fprintln(&y, f.turSayimi())
	fmt.Fprintf(&y, "Tamam: %d aktif ders, çekirdek %d karakter", len(f.liste), utf8.RuneCountInString(sayfa))
	return y.String()
}

// İş kodu ve kısa not aynı günlük okumasından gelir. Sürüm, içerik aynı
// kalsa bile başka bir işin kapatılmasını önlemek için iş kodunu da kapsar.
func devral(a ayar) (string, error) {
	r, err := raporHazirla(ayar{devir: true, kisa: true, olcum: true})
	if err != nil {
		return "", err
	}
	// Önce açıkça devredilmiş dersleri kullan. Silme uyarısı ayrıca korunur.
	secilen, err := r.kaynak.oner(r.devir.Kalan)
	if err != nil && len(r.devir.Dersler) == 0 {
		return "", err
	}
	if len(r.devir.Dersler) == 0 {
		r.devir.Dersler = secilen
	} else if !slices.ContainsFunc(r.devir.Dersler, func(d ders) bool { return d.No == "D-008" }) {
		for _, d := range secilen {
			if d.No == "D-008" {
				r.devir.Dersler = append(r.devir.Dersler, d)
			}
		}
	}
	not := r.kisaIcerik()
	kodlar := make([]string, 0, len(r.devir.Dersler))
	for _, d := range r.devir.Dersler {
		kodlar = append(kodlar, d.No)
		if r.olcum[d.No].incele {
			not += "\n" + d.No + " • Son devirde ihlal veya uyarı vardı. Önce bu dersi kontrol et."
		}
	}
	metin := "İş " + r.sonIs + "\n" + not
	if !a.json {
		return notuSun(metin, a.surum, false), nil
	}
	surum := iz(metin)
	j := veri{"son_is": r.sonIs, "surum": surum, "degisti": surum != a.surum}
	if surum != a.surum {
		j["dersler"] = kodlar
		j["not"] = not
	}
	return jsonMetni(j)
}
