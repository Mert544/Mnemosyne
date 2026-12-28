package main

// Üç küçük parça: yer etiketi (yer dışı dersleri haber ver), sözden ders
// taslağı ve ajan karnesi. Hiçbiri deftere yazmaz.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"
)

const enCokDers = 15

// yerNotu: yeri belirsizse gösterilen dar kapsamlı dersleri işaretler; yer
// bildirildiyse saklananları yalnız kod ve yerle anar.
func (f defter) yerNotu(gorev, yer string, secilen []ders) string {
	sozler, yerSozleri := kelimeler(gorev), kelimeler(yer)
	var belirsiz, sakli []string
	for _, d := range f.liste {
		if d.yerinde(sozler, yerSozleri) {
			continue
		}
		m := fmt.Sprintf("%s (yalnız: %s)", d.No, strings.Join(d.yalniz, ", "))
		switch {
		case slices.ContainsFunc(secilen, func(s ders) bool { return s.No == d.No }):
			belirsiz = append(belirsiz, m)
		case len(yerSozleri) > 0 && slices.ContainsFunc(d.etiketler, func(k string) bool { return kokVar(sozler, k) }):
			sakli = append(sakli, m)
		}
	}
	not := ""
	if len(belirsiz) > 0 {
		not += "\nYer belirsiz: " + strings.Join(belirsiz, "; ") + ". Başka yerdeysen uygulama."
	}
	if len(sakli) > 0 {
		not += "\nBu kurallar başka yer için: " + strings.Join(sakli, "; ") + "."
	}
	return not
}

type soz struct {
	Soz   string `json:"soz"`             // kullanıcının isteği, kendi cümlenle
	Yer   string `json:"yer"`             // söylendiği iş, ekran ya da parça; her yerdeyse "her"
	Durum string `json:"durum,omitempty"` // hatanın yaşandığı an; alıştırma olur
}

// benzer: sözle en az iki kelime kökü paylaşan dersler.
func (f defter) benzer(metin string) []string {
	var sonuc []string
	sozler := kelimeler(metin)
	for _, d := range f.liste {
		hedef := kelimeler(d.Kural + " " + strings.Join(d.etiketler, " "))
		ortak := 0
		for _, k := range sozler {
			// Türkçe ekler sonda: ilk dört harf aynıysa aynı kök say.
			if r := []rune(k); len(r) >= 4 && kokVar(hedef, string(r[:4])) {
				ortak++
			}
		}
		if ortak >= 2 {
			sonuc = append(sonuc, d.No)
		}
	}
	return sonuc
}

func (f defter) taslak(s soz, bugun string) (string, error) {
	for _, m := range []*string{&s.Soz, &s.Yer, &s.Durum} {
		*m = strings.Join(strings.Fields(*m), " ")
	}
	if s.Soz == "" {
		return "", errors.New("soz boş.")
	}
	switch sadelestir(s.Yer) {
	case "":
		return "", errors.New(`yer boş olamaz: bir yer, "her yerde" ya da "belirsiz" yaz.`)
	case "her yerde":
		s.Yer = "her"
	case "belirsiz":
		s.Yer = ""
	}
	// Kelime eşleşmesi denemede dersi kaçırdı ve yanlış ders gösterdi.
	// Karar ajana kalsın: bütün kuralları yanına koy.
	var var_ strings.Builder
	var_.WriteString("Önce var olanlara bak; aynı konuysa yeni ders açma, tekrar sayacını artır.")
	for _, d := range f.liste {
		fmt.Fprintf(&var_, "\n%s %s", d.No, d.Kural)
	}
	if b := f.benzer(s.Soz); len(b) > 0 {
		var_.WriteString("\nKelimesi benzeyen (emin değil): " + strings.Join(b, ", "))
	}
	switch {
	case s.Yer == "":
		var_.WriteString("\nYer belirsiz: kullanıcıya sor; bilmeden her yerde uygulama.")
	case sadelestir(s.Yer) != "her":
		var_.WriteString("\nBu söz şu yer için: " + s.Yer + ". Eski derse eklerken de yeri düşürme.")
	}
	if len(f.liste) >= enCokDers {
		fmt.Fprintf(&var_, "\n\nDefter dolu (%d ders). Yeni ders için birinin emekli edilmesi gerekir; bunu kullanıcıya sor.", enCokDers)
		return var_.String(), nil
	}
	no := 1
	for {
		if _, var_ := f.indeks[fmt.Sprintf("D-%03d", no)]; !var_ {
			break
		}
		no++
	}
	kodu := fmt.Sprintf("D-%03d", no)
	// Yer, kuralın cümlesinde de dursun: saha denemesinde söz kısaltılırken
	// yer düşünce kural her yere uygulandı.
	yalniz, kural, kapsam := "", s.Soz, s.Yer+"."
	switch {
	case s.Yer == "":
		kural, kapsam = "[yer belirsiz] "+s.Soz, "yer belirsiz; kullanıcıya sorulacak."
	case sadelestir(s.Yer) != "her":
		kural = "[yalnız " + s.Yer + "] " + s.Soz
		yalniz = "\nyalniz: " + strings.Join(strings.FieldsFunc(sadelestir(s.Yer), func(r rune) bool { return r == ',' || r == ' ' }), " ")
	default:
		yalniz = "\nyalniz: her"
	}
	var b strings.Builder
	b.WriteString(var_.String() + "\n\n")
	fmt.Fprintf(&b, "TASLAK, deftere yazılmadı. Gözden geçirmeden ekleme; emekli derslerin numarasını yeniden kullanma.\n\n")
	fmt.Fprintf(&b, "## %s | aktif\netiket: DOLDUR%s\nkural: %s\nkontrol: DOLDUR\nkapsam: %s\nkaynak: kullanıcı düzeltmesi, %s.\ntekrar: 0\nyakaladi: 0\ndenk: 0\nson: %s\n",
		kodu, yalniz, kural, kapsam, bugun, bugun)
	if strings.Contains(yalniz, " ") && s.Yer != "" {
		b.WriteString("\nyalniz satırında yalnız ayırt edici sözcükleri bırak; biri uysa ders gösterilir.")
	}
	b.WriteString("\nKullanıcının özgün cümlesini yalnız yerel defterde sakla; açık depoya yazma.")
	if s.Durum != "" {
		j, err := jsonMetni(asi{Ders: kodu, Durum: s.Durum})
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "\nAlıştırma taslağı (ASI.jsonl); olmali ya da olmamali ölçütü yazmadan ekleme:\n%s\n", j)
	}
	b.WriteString("\nSor: ne zamana dek geçerli, emir mi fikir mi, neden, eski sözle çakışıyor mu?")
	return b.String(), nil
}

func taslakKomutu(in io.Reader) (string, error) {
	var s soz
	d := json.NewDecoder(io.LimitReader(in, 4096))
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil {
		return "", errors.New(`{"soz":"...","yer":"...","durum":"..."} biçiminde yaz.`)
	}
	f, err := defterOku()
	if err != nil {
		return "", err
	}
	return f.taslak(s, time.Now().UTC().Format(time.DateOnly))
}

// ajanKarnesi notlu alıştırmalardan ajan başına zayıf dersleri verir.
// Az koşuda hüküm vermez ve ajanları birbirine göre sıralamaz.
func ajanKarnesi(sonuclar []asiSonucu, izler map[string]string) string {
	say := map[string]map[string][2]int{}
	for _, s := range sonuclar {
		if s.Kol != "notlu" || s.Surum != izler[s.Ders] {
			continue
		}
		if say[s.Ajan] == nil {
			say[s.Ajan] = map[string][2]int{}
		}
		x := say[s.Ajan][s.Ders]
		x[1]++
		if s.Gecti {
			x[0]++
		}
		say[s.Ajan][s.Ders] = x
	}
	if len(say) == 0 {
		return "Ajan karnesi: kayıt yok."
	}
	var b strings.Builder
	b.WriteString("Ajan karnesi (notlu alıştırmalar, geçen/koşu)")
	for _, ajan := range slices.Sorted(maps.Keys(say)) {
		var zayif, gecen, az []string
		for _, no := range slices.Sorted(maps.Keys(say[ajan])) {
			x := say[ajan][no]
			m := fmt.Sprintf("%s %d/%d", no, x[0], x[1])
			switch {
			case x[1] < asiEnAz:
				az = append(az, m)
			case 3*x[0] <= 2*x[1]:
				zayif = append(zayif, m)
			default:
				gecen = append(gecen, m)
			}
		}
		fmt.Fprintf(&b, "\n%s", ajan)
		for _, g := range []struct {
			ad    string
			liste []string
		}{{"zayıf", zayif}, {"geçiyor", gecen}, {"yetersiz veri", az}} {
			if len(g.liste) > 0 {
				fmt.Fprintf(&b, "\n  %s: %s", g.ad, strings.Join(g.liste, ", "))
			}
		}
	}
	return b.String()
}

func ajanKarnesiKomutu() (string, error) {
	s, err := jsonSatirlari[asiSonucu](asiSonucYolu)
	if err != nil {
		return "", err
	}
	return ajanKarnesi(s, dersIzleri()), nil
}

const bayatGun = 14

// tazelik eskimiş olabilecek dersleri gösterir. Hiçbir şeyi değiştirmez:
// emekliye ayırma ve anlam değişikliği insanın kararıdır.
func (f defter) tazelik(bugun time.Time, asilar []asi, sonuclar []asiSonucu, izler map[string]string) string {
	var sessiz, tutmayan, gereksiz, sinanmamis, yeni []string
	for _, d := range f.liste {
		gun := int(bugun.Sub(d.son).Hours() / 24)
		if gun >= bayatGun && d.denk == 0 {
			sessiz = append(sessiz, fmt.Sprintf("%s (%d gün)", d.No, gun))
		}
		if gun <= 1 {
			yeni = append(yeni, d.No)
		}
		i := slices.IndexFunc(asilar, func(a asi) bool { return a.Ders == d.No })
		if i >= 0 && !slices.ContainsFunc(sonuclar, func(s asiSonucu) bool {
			return s.Ders == d.No && s.No == asilar[i].No && s.Kol == "notlu" && s.Surum == izler[d.No] && s.Temiz == "temiz"
		}) {
			sinanmamis = append(sinanmamis, d.No)
		}
	}
	// asiOzetle yalnız dersin güncel metniyle yapılan koşuları sayar.
	for _, o := range asiOzetle(asilar, sonuclar) {
		switch {
		case o.Notlu[1] < asiEnAz:
		case strings.HasPrefix(o.Hukum, "notla tutmuyor"):
			tutmayan = append(tutmayan, fmt.Sprintf("%s (notlu %d/%d)", o.Ders, o.Notlu[0], o.Notlu[1]))
		// Gerçek işte yakın zamanda tekrarlanan hata, sınav ne derse desin tazedir.
		case strings.HasPrefix(o.Hukum, "not olmadan") && !slices.ContainsFunc(f.liste, func(d ders) bool {
			return d.No == o.Ders && d.tekrar >= 2 && bugun.Sub(d.son) < bayatGun*24*time.Hour
		}):
			gereksiz = append(gereksiz, fmt.Sprintf("%s (notsuz %d/%d)", o.Ders, o.Notsuz[0], o.Notsuz[1]))
		}
	}
	satir := func(baslik string, l []string) string {
		if len(l) == 0 {
			return ""
		}
		return "\n" + baslik + ": " + strings.Join(l, ", ")
	}
	s := satir("Uzun süredir görülmedi (yeniden sına; yalnız zaman emekli ettirmez)", sessiz) +
		satir("Notla tutmuyor (nottan güçlü bir kilit öner)", tutmayan) +
		satir("Model notsuz da biliyor (emeklilik için kullanıcıya sor)", gereksiz) +
		satir("Metni değişti, yeniden sınanmadı", sinanmamis) +
		satir("Yeni ya da değişen ders (eski derslerle çelişiyor mu, oku)", yeni)
	if s == "" {
		return "Tazelik: bakılacak bir şey yok."
	}
	return "Tazelik önerileri (hiçbir şey değiştirilmedi):" + s
}

func tazelikKomutu() (string, error) {
	f, err := defterOku()
	if err != nil {
		return "", err
	}
	asilar, err := jsonSatirlari[asi](asiYolu)
	if err != nil {
		return "", err
	}
	sonuclar, err := jsonSatirlari[asiSonucu](asiSonucYolu)
	if err != nil {
		return "", err
	}
	return f.tazelik(time.Now().UTC(), asilar, sonuclar, dersIzleri()), nil
}
