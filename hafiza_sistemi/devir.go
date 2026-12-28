package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"regexp"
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
func sonGunluk(m string) (string, error) {
	b, err := bolum(m, "## Günlük")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(b[strings.LastIndexByte(b, '\n')+1:]), nil
}
func (f defter) devir(m string) (is, error) {
	s, err := sonGunluk(m)
	if err != nil {
		return is{}, err
	}
	return f.devirSatiri(s)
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
func birakSatiri(in io.Reader, ozetler ...*[]string) (string, error) {
	const sinir = 8192
	// Yapıştırılan yapay zekâ yanıtı uzun olabilir; sınır ayıklanan bloğa uygulanır.
	b, err := io.ReadAll(io.LimitReader(in, 16*sinir+1))
	if err != nil || len(b) > 16*sinir || !utf8.Valid(b) {
		return "", errors.New("Devir girdisi en çok 8192 baytlık UTF-8 metni olmalı.")
	}
	if b, err = yapistirilanBlok(b); err != nil {
		return "", err
	}
	if len(b) > sinir {
		return "", errors.New("Devir girdisi en çok 8192 baytlık UTF-8 metni olmalı.")
	}
	bozuk := errors.New("Tek JSON nesnesinde ajan, yapilan ve kalan gerekli. Yalnız dersler, yer, karar, gecersiz, uygulanan, kanit, belirti, tutmayan, not ve dosyalar isteğe bağlı.")
	d := json.NewDecoder(bytes.NewReader(b))
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return "", bozuk
	}
	sinirlar := map[string]int{"ajan": 40, "yapilan": 240, "kalan": 240, "yer": 40, "karar": 160, "gecersiz": 240, "uygulanan": 160, "kanit": 80, "belirti": 160, "tutmayan": 80, "not": 400}
	alan := map[string]string{}
	var dersler, tasan []string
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
		if ad == "dosyalar" && len(ozetler) == 1 {
			if *ozetler[0] != nil || d.Decode(ozetler[0]) != nil || *ozetler[0] == nil {
				return "", bozuk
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
		if sirIzi.MatchString(s) {
			return "", fmt.Errorf("%q alanında şifre ya da anahtara benzeyen bir şey var; çıkarıp yeniden yaz.", ad)
		}
		if s == "" {
			return "", fmt.Errorf("%q alanı boş; yazmayacaksan alanı hiç koyma.", ad)
		}
		// Taşan alanların hepsi tek hatada söylensin; yoksa not deneme yanılmayla sığdırılıyor.
		if n := utf8.RuneCountInString(s); n > sinirlar[ad] {
			tasan = append(tasan, fmt.Sprintf("%s %d harf (sınır %d, %d fazla)", ad, n, sinirlar[ad], n-sinirlar[ad]))
		}
		alan[ad] = s
	}
	if t, err := d.Token(); err != nil || t != json.Delim('}') || d.Decode(new(any)) != io.EOF || alan["ajan"] == "" || alan["yapilan"] == "" || alan["kalan"] == "" {
		return "", bozuk
	}
	if len(tasan) > 0 {
		return "", errors.New("Uzun alanları kısalt: " + strings.Join(tasan, "; ") + ".")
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
	// Kapsam, henüz yapılmayan karar ve deneme kanıtı yapılan işin yanında durur.
	for _, ek := range []struct{ ad, once, sonra string }{
		{"yer", "yalnız ", "; dışında ne değişti, bak"},
		{"gecersiz", "geçersiz: ", ""},
		{"karar", "karar, yapılmadı: ", ""},
		{"uygulanan", "karar, uygulandı: ", ""},
		{"kanit", "denendi: ", ""},
		{"tutmayan", "tutmadı: ", ""},
		{"belirti", "belirti: ", ""},
		{"not", "not: ", ""},
	} {
		v := alan[ek.ad]
		if v == "" {
			continue
		}
		if ek.ad != "yer" && strings.ContainsAny(v, "[]") {
			return "", errors.New("Karar, geçersiz, uygulanan, kanıt, belirti, tutmayan ve not alanında köşeli ayraç kullanma.")
		}
		alan["yapilan"] += " [" + ek.once + v + ek.sonra + "]"
	}
	return fmt.Sprintf("- %s | %s | %s | %s", time.Now().Format(time.DateOnly), alan["ajan"], alan["yapilan"], alan["kalan"]), nil
}

// Günlük yalnızca eldeki son iş hâlâ geçerliyse ilerler. Tüm kontroller
// ve ekleme aynı dosya kilidinde, kullanıcı girdisini okuduktan sonra yapılır.
func birak(onceki string, in io.Reader, makine bool) (string, error) {
	if !surumKodu.MatchString(onceki) {
		return "", errors.New("Önce --emek ile son iş kodunu al.")
	}
	var dosyalar []string
	satir, err := birakSatiri(in, &dosyalar)
	if err != nil {
		return "", err
	}
	ozetler, err := ozetleriAyir(dosyalar)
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
		if isKodu(g[len(g)-1]) != onceki {
			return "", errors.New("Son iş değişti. Güncel devir notunu oku.")
		}
		gorulen := map[string]bool{isKodu(yeni): true}
		for _, s := range g {
			if _, err := isiAyir(s); err != nil {
				return "", errors.New("Günlükte eksik veya hatalı kayıt var.")
			}
			k := isKodu(s)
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
		return isKodu(yeni), nil
	})
	if err != nil {
		return "", err
	}
	// bilgi yazmadan önce alındı: zamanı bir önceki kaydın anıdır.
	uyari := strings.TrimSpace(kanitsizDuzeltme(satir) + "\n" + yeniDosyalar(".", bilgi.ModTime()))
	if err := dosyaNotuYaz(ozetler); err != nil {
		uyari = strings.TrimSpace(uyari + "\nUyarı: dosya notu yazılamadı; devralan dosyaları yeniden okusun.")
	}
	if makine {
		v := veri{"son_is": son}
		if uyari != "" {
			v["uyari"] = uyari
		}
		return jsonMetni(v)
	}
	return strings.TrimSpace("Son iş " + son + "\n" + uyari), nil
}

var duzeltmeSozu = regexp.MustCompile(`duzelt|onar|giderildi|cozul`)

// kanitsizDuzeltme kayıt anında kendiliğinden çalışır: "düzelttim" yazılıp
// deneme kanıtı verilmezse yazana söyler. Kaydı engellemez.
func kanitsizDuzeltme(satir string) string {
	p, err := isiAyir(satir)
	if err != nil || !duzeltmeSozu.MatchString(sadelestir(p.Yapilan)) || denendiIzi.MatchString(p.Yapilan) {
		return ""
	}
	return `Uyarı: düzeltme yazdın, kanıt yok. --kirmizi "test komutu" --dosya DOSYA ile sına, sonucu "kanit" alanına yaz.`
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
	sonIs       string
	kaynak      defter
	sayfa       string
	devir       is
	bulunan     []ders
	olcum       olcumler
	hafizaMetni string
	olcumMetni  string
}

var (
	yerSiniri  = regexp.MustCompile(`\[yalnız ([^;\]]+); dışında`)
	kararIzi   = regexp.MustCompile(`\[karar, yapılmadı: ([^\]]+)\]`)
	kalanIzi   = regexp.MustCompile(`\[karar: ([^\]]+)\]`)
	gecersiz   = regexp.MustCompile(`\[geçersiz: ([^\]]+)\]`)
	uygulaIzi  = regexp.MustCompile(`\[karar, uygulandı: ([^\]]+)\]`)
	serbestIzi = regexp.MustCompile(`\[not: ([^\]]+)\]`)
	tutmadiIzi = regexp.MustCompile(`\[tutmadı: ([^\]]+)\]`)
	ekIzi      = regexp.MustCompile(` *\[(?:yalnız |karar: |geçersiz: |karar, yapılmadı: |karar, uygulandı: |denendi: |tutmadı: |belirti: |not: |D-[0-9]{3})[^\]]*\]`)
	denendiIzi = regexp.MustCompile(`\[denendi: ([^\]]+)\]`)
)

// durumSatirlari karar, yapılan ve denenen birbirine karışmasın diyedir:
// kanıt yazılmamış iş devralana "yapıldı" diye geçmez.
func durumSatirlari(yapilan string) []string {
	if yapilan == "" {
		return nil
	}
	// Ne yapıldığı bilinmeden "sıradaki" iş yeniden araştırılıyordu.
	s := []string{"Son iş → " + ekIzi.ReplaceAllString(yapilan, "")}
	if m := serbestIzi.FindStringSubmatch(yapilan); m != nil {
		s = append(s, "Önceki yazanın notu → "+m[1])
	}
	if m := tutmadiIzi.FindStringSubmatch(yapilan); m != nil {
		s = append(s, "Tutmadı, yeniden deneme → "+m[1])
	}
	if m := kararIzi.FindStringSubmatch(yapilan); m != nil {
		s = append(s, "Karar verildi, yapılmadı → "+m[1])
	}
	// Kanıtsız "uygulandı" sözü yapılmış sayılmasın.
	if m := uygulaIzi.FindStringSubmatch(yapilan); m != nil {
		baslik := "Karar uygulandı → "
		if !denendiIzi.MatchString(yapilan) {
			baslik = "Karar uygulandı deniyor, kanıtı yok → "
		}
		s = append(s, baslik+m[1])
	}
	if m := denendiIzi.FindStringSubmatch(yapilan); m != nil {
		return append(s, "Denendi → "+m[1])
	}
	return append(s, "Son işin denendiğine kanıtı yok; yapıldı sayma (sınamak için --kirmizi).")
}

// ortakSozcuk: ilk beş harfi aynı bir sözcük var mı.
func ortakSozcuk(is, metin string) bool {
	sozler := kelimeler(metin)
	return slices.ContainsFunc(kelimeler(is), func(k string) bool { return len(k) >= 5 && kokVar(sozler, k[:5]) })
}

func (r rapor) kisaIcerik() string {
	var satir []string
	if r.devir.Kalan != "" {
		satir = append(satir, "Sırada → "+r.devir.Kalan)
	}
	// Yer sınırı kısa notta da görünsün; yoksa devralan onu kaçırır.
	if m := yerSiniri.FindStringSubmatch(r.devir.Yapilan); m != nil {
		satir = append(satir, "Son düzeltme yalnız "+m[1]+" için; dışında ne değişti, bak.")
	}
	satir = append(satir, durumSatirlari(r.devir.Yapilan)...)
	if r.bulunan != nil && len(r.bulunan) == 0 {
		satir = append(satir, "Eşleşen etkin ders yok.")
	}
	gorulen := map[string]bool{}
	for _, d := range slices.Concat(r.devir.Dersler, r.bulunan) {
		if gorulen[d.No] {
			continue
		}
		gorulen[d.No] = true
		// Geçerli eski karar yalnız sıradaki işle ortak sözcüğü varsa gelir;
		// dayanağı değişen karar her zaman uyarır.
		if k := d.Karar; k != nil && k.Durum == "aynı" && !ortakSozcuk(r.devir.Kalan, k.Secim+" "+k.Gerekce) {
			d.Karar = nil
		}
		satir = append(satir, d.metin(true))
		if r.olcum != nil {
			satir = append(satir, r.olcum[d.No].kisa())
		}
	}
	return strings.Join(satir, "\n")
}

// digerleri seçilmeyen dersleri de tam metniyle ekler: küçük sınavda ajan kısa
// addan hiçbir dersi açmadı. Dar ders yalnız yeri geçen görevde girer.
func (f defter) digerleri(gorev, yer string, secilen []ders) string {
	sozler, yerSozleri := kelimeler(gorev), kelimeler(yer)
	var s []string
	for _, d := range f.liste {
		if slices.ContainsFunc(secilen, func(x ders) bool { return x.No == d.No }) ||
			!d.yerinde(sozler, yerSozleri) {
			continue
		}
		d.Karar = nil // karar geçmişi yalnız seçilen derste gösterilir
		s = append(s, d.metin(true))
	}
	if len(s) == 0 {
		return ""
	}
	return "\nÖteki dersler:\n" + strings.Join(s, "\n")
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
	r := rapor{kaynak: f, sayfa: sayfa, hafizaMetni: hafiza}
	if a.devir {
		son, hata := sonGunluk(hafiza)
		if hata != nil {
			return rapor{}, hata
		}
		r.sonIs = isKodu(son)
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
		r.olcumMetni = m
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
		if err = cekirdekYaz(r.sayfa); err != nil {
			return "", err
		}
	}
	return r.normalNot(a), nil
}

// CEKIRDEK atomik yazılır: yazım yarıda kalırsa eski çekirdek okunabilir kalır,
// eşzamanlı --kisa/--devral yarım dosya görüp "güncel değil" ile düşmez.
func cekirdekYaz(icerik string) error {
	tmp, err := os.CreateTemp(".", ".cekirdek-*.tmp")
	if err != nil {
		return err
	}
	ad := tmp.Name()
	defer os.Remove(ad)
	if err = tmp.Chmod(0644); err == nil {
		_, err = tmp.WriteString(icerik)
	}
	if err == nil {
		err = tmp.Sync()
	}
	kapat := tmp.Close()
	if err != nil {
		return err
	}
	if kapat != nil {
		return kapat
	}
	return renameDene(ad, cekirdekYolu)
}

func (r rapor) normalNot(a ayar) string {
	f, sayfa := r.kaynak, r.sayfa
	var y strings.Builder
	if a.devir {
		p := r.devir
		fmt.Fprintf(&y, "Son iş (%s, %s) — %s\nSıradaki iş — %s\n", p.Tarih, p.Ajan, p.Yapilan, p.Kalan)
		for _, l := range durumSatirlari(p.Yapilan) {
			fmt.Fprintln(&y, l)
		}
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

// Önce açıkça devredilmiş dersleri kullan. Silme uyarısı ayrıca korunur.
func (r rapor) devirDersleri() ([]ders, error) {
	secilen, err := r.kaynak.oner(r.devir.Kalan)
	if err != nil && len(r.devir.Dersler) == 0 {
		return nil, err
	}
	if len(r.devir.Dersler) == 0 {
		return secilen, nil
	}
	dersler := r.devir.Dersler
	if !slices.ContainsFunc(dersler, func(d ders) bool { return d.No == "D-008" }) {
		for _, d := range secilen {
			if d.No == "D-008" {
				dersler = append(dersler, d)
			}
		}
	}
	return dersler, nil
}

func devralRaporu() (rapor, string, []string, error) {
	r, err := raporHazirla(ayar{devir: true, kisa: true, olcum: true})
	if err != nil {
		return rapor{}, "", nil, err
	}
	r.devir.Dersler, err = r.devirDersleri()
	if err != nil {
		return rapor{}, "", nil, err
	}
	not := r.kisaIcerik()
	kodlar := make([]string, 0, len(r.devir.Dersler))
	for _, d := range r.devir.Dersler {
		kodlar = append(kodlar, d.No)
		if r.olcum[d.No].incele {
			not += "\n" + d.No + " • Son devirde ihlal veya uyarı vardı. Önce bu dersi kontrol et."
		}
	}
	uyari, err := asiUyarilari(kodlar)
	if err != nil {
		return rapor{}, "", nil, err
	}
	if slices.Contains(kodlar, "D-001") {
		uyari += "\nKanıt: test yazdıysan `--kirmizi \"test komutu\" --dosya DOSYA` ile düzeltme yokken kaldığını göster."
	}
	if m := devamNotu(); m != "" {
		not += "\n" + m
	}
	return r, not + uyari + r.kaynak.digerleri(r.devir.Kalan, "", r.devir.Dersler), kodlar, nil
}

// İş kodu ve kısa not aynı günlük okumasından gelir. Sürüm, içerik aynı
// kalsa bile başka bir işin kapatılmasını önlemek için iş kodunu da kapsar.
func devral(a ayar) (string, error) {
	r, not, kodlar, err := devralRaporu()
	if err != nil {
		return "", err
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

// Arşiv yalnız iş özeti, sıradaki adım ve ders kodlarını taşır.
// Ajan adını ve kaynak konuşmayı arama yanıtına ekleme.
const sayfaBoyu = 6

type arsivIsi struct {
	Kod     string   `json:"kod"`
	Tarih   string   `json:"tarih"`
	Yapilan string   `json:"yapilan"`
	Kalan   string   `json:"kalan"`
	Dersler []string `json:"dersler"`
	aranan  string
}
type arsivSayfasi struct {
	Toplam int        `json:"toplam"`
	Sayfa  int        `json:"sayfa"`
	Isler  []arsivIsi `json:"isler"`
}
type isArsivi struct {
	iz    string
	liste []arsivIsi
}

func aramaKontrol(q string, sayfa int) error {
	if !utf8.ValidString(q) || len(q) > 256 || len(strings.Fields(q)) == 0 || len(strings.Fields(q)) > 12 || sayfa < 1 || sayfa > 1000000 {
		return errors.New("1–12 kelime, en çok 256 bayt ve geçerli sayfa numarası gerekli.")
	}
	// Birleşik işaretler sadeleşince kaybolabilir; pano bunu okuma hatası sanmasın.
	if len(strings.Fields(sadelestir(q))) == 0 {
		return errors.New("Arama için bir kelime gerekli.")
	}
	return nil
}

func (a *isArsivi) ara(q string, sayfa int) (arsivSayfasi, error) {
	sonuc := arsivSayfasi{Sayfa: sayfa, Isler: []arsivIsi{}}
	if err := aramaKontrol(q, sayfa); err != nil {
		return sonuc, err
	}
	h, err := oku(hafizaYolu)
	if err != nil {
		return sonuc, err
	}
	surum := iz(h)
	if surum != a.iz {
		satirlar, err := gunluk(h)
		if err != nil {
			return sonuc, err
		}
		liste := make([]arsivIsi, 0, len(satirlar))
		for i := len(satirlar) - 1; i >= 0; i-- {
			s := satirlar[i]
			p, err := isiAyir(s)
			if err != nil {
				return sonuc, err
			}
			is := arsivIsi{Kod: isKodu(s), Tarih: p.Tarih, Yapilan: p.Yapilan, Kalan: p.Kalan, Dersler: []string{}}
			metin := p.Yapilan + " " + p.Kalan
			for _, es := range tamEslesmeler(kod, metin) {
				no := metin[es[0]:es[1]]
				if !slices.Contains(is.Dersler, no) {
					is.Dersler = append(is.Dersler, no)
				}
			}
			is.aranan = is.Kod + " " + is.Tarih + " " + sadelestir(metin)
			liste = append(liste, is)
		}
		a.iz, a.liste = surum, liste
	}
	sozcukler := strings.Fields(sadelestir(q))
	if len(sozcukler) == 0 {
		return sonuc, errors.New("Arama için bir kelime gerekli.")
	}
	bas := (sayfa - 1) * sayfaBoyu
	for _, is := range a.liste {
		if slices.ContainsFunc(sozcukler, func(s string) bool { return !strings.Contains(is.aranan, s) }) {
			continue
		}
		if sonuc.Toplam >= bas && len(sonuc.Isler) < sayfaBoyu {
			sonuc.Isler = append(sonuc.Isler, is)
		}
		sonuc.Toplam++
	}
	return sonuc, nil
}

func isAraKomutu(a ayar) (string, error) {
	// Sayfa istenmediyse soru gibi aranır: en ilgili üç kayıt, kaynağıyla.
	if a.sayfa == 0 {
		parcalar, err := gecmisParcalari()
		if err != nil {
			return "", err
		}
		bulunan := gecmisAra(parcalar, a.isAra)
		if a.json {
			if bulunan == nil {
				bulunan = []gecmisParcasi{}
			}
			sonuc := veri{"cevaplar": bulunan}
			if len(bulunan) == 0 {
				sonuc["yakin"] = yakinBasliklar(parcalar, a.isAra)
			}
			return jsonMetni(sonuc)
		}
		if len(bulunan) == 0 {
			s := "Bu sözcüklerle bulunamadı (kayıt yok demek değil). Denenen: " + a.isAra
			if y := yakinBasliklar(parcalar, a.isAra); len(y) > 0 {
				s += "\nYakın başlıklar (cevap sayma):\n- " + strings.Join(y, "\n- ")
			}
			return s + "\nBaşka sözcüklerle bir kez daha sor.", nil
		}
		var b strings.Builder
		for i, p := range bulunan {
			fmt.Fprintf(&b, "%d. [%s] %s\n", i+1, p.Kaynak, p.Metin)
		}
		return strings.TrimRight(b.String(), "\n"), nil
	}
	var arsiv isArsivi
	r, err := arsiv.ara(a.isAra, a.sayfa)
	if err != nil {
		return "", err
	}
	if a.json {
		return jsonMetni(r)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d eşleşme • sayfa %d", r.Toplam, r.Sayfa)
	for _, is := range r.Isler {
		fmt.Fprintf(&b, "\n%s • %s • %s\nSırada → %s", is.Tarih, is.Kod, is.Yapilan, is.Kalan)
	}
	return b.String(), nil
}
