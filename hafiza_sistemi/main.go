// Mnemosyne yerelde çalışır. Yalnız --pano bu bilgisayarda bir dinleme noktası açar.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type veri map[string]any

func jsonMetni(v any) (string, error) { b, e := json.Marshal(v); return string(b), e }

const programSurumu = "v0.4"

type ayar struct {
	bagla, isAra                                                                               string
	tasi                                                                                       bool
	al                                                                                         string
	sayfa                                                                                      int
	pano, devral, otomatik                                                                     bool
	sonuc                                                                                      string
	gorev, birak                                                                               string
	gunluk, versiyon                                                                           bool
	plan, akis                                                                                 bool
	hafiza, uret, devir, durum, olcum, emek, kisa, json, yanit, ayrinti, guncelle, veri, kanit bool
	bekleyen, karne, devirKarti                                                                bool
	asi, asiKarne                                                                              bool
	ajanKarnesi                                                                                bool
	tazelik                                                                                    bool
	olcut                                                                                      bool
	sakli                                                                                      string
	taslak, yer                                                                                string
	asiPuanla                                                                                  string
	kirmizi, dosya                                                                             string
	teslim, kabul, bul, surum, ders, ihlal, ajan, uyari, modul, alt, kok                       string
	kaydet, buKez, aciklama                                                                    int
}

func secenekler(args []string, cikti io.Writer) (ayar, error) {
	var a ayar
	f := flag.NewFlagSet("mnemosyne", flag.ContinueOnError)
	f.SetOutput(cikti)
	// Sıra numarası 010 yazılsa bile onluk tabanda 10'dur.
	tamSayi := func(hedef *int, ad, bilgi string) {
		f.Func(ad, bilgi, func(s string) error {
			n, err := strconv.Atoi(s)
			if err != nil {
				return errors.New("ondalık tam sayı gerekli")
			}
			*hedef = n
			return nil
		})
	}
	f.StringVar(&a.bagla, "bagla", "", "Mevcut proje klasörüne ayrı bir hafıza ve devir becerisi kur")
	f.StringVar(&a.isAra, "is-ara", "", "Geçmişte ara (neden yaptık, denedik mi); --sayfa ile iş listesi")
	tamSayi(&a.sayfa, "sayfa", "İş aramasında sayfa numarası")
	f.StringVar(&a.al, "al", "", "Başka yapay zekâdan dönen yanıt dosyasını Günlük'e işle")
	f.BoolVar(&a.tasi, "tasi", false, "--devral ile: programı bilmeyen bir yapay zekâya verilecek tek sayfa")
	f.BoolVar(&a.devral, "devral", false, "Son işi, kısa dersleri ve ölçümü tek çağrıda al")
	f.BoolVar(&a.otomatik, "otomatik", false, "Devral notuna bekleyen teslimleri, ders karnesini ve farklı ajansa devir kartını ekle")
	f.BoolVar(&a.pano, "pano", false, "Yerel takip ve sonuç kaydı ekranını başlat")
	f.StringVar(&a.sonuc, "sonuc", "", "Teslim sonucu dosyasını kaydet (- ile girdiden oku)")
	f.StringVar(&a.gorev, "gorev", "", "Göreve uygun kısa devir notu hazırla (- ile girdiden oku)")
	f.StringVar(&a.birak, "birak", "", "Son iş kodunu doğrula ve girdideki paylaşılabilir JSON kaydını Günlük'e ekle")
	f.BoolVar(&a.gunluk, "gunluk", false, "Panoda veya güncellenen haritada son beş işin metnini de göster")
	f.BoolVar(&a.versiyon, "versiyon", false, "Mnemosyne sürümünü göster")
	f.BoolVar(&a.plan, "plan", false, "Dil kararı ve çalışma dalları")
	f.BoolVar(&a.akis, "akis", false, "Satır başına bir JSON isteğiyle kısa not veya plan oku")
	f.BoolVar(&a.hafiza, "hafiza", false, "Dersler ile kısa notu karşılaştır")
	f.BoolVar(&a.uret, "uret", false, "Denetlenmiş çekirdeği yenile")
	f.BoolVar(&a.devir, "devir", false, "Son iş ve ilgili dersler")
	f.BoolVar(&a.durum, "durum", false, "Ders bakımı ve karar izleri")
	f.BoolVar(&a.olcum, "olcum", false, "Ders ölçümleri")
	f.BoolVar(&a.emek, "emek", false, "Kullanıcı emeği ve son iş kodu")
	f.StringVar(&a.teslim, "teslim", "", "Günlükteki işin kodu")
	f.StringVar(&a.kabul, "ilk-kabul", "", "evet, hayır veya bilinmiyor")
	tamSayi(&a.aciklama, "aciklama", "Yeniden açıklama sayısı")
	f.StringVar(&a.bul, "bul", "", "Ders kodu veya kelimeler")
	f.BoolVar(&a.kisa, "kisa", false, "Kısa devir veya arama notu")
	f.StringVar(&a.surum, "surum", "", "Eldeki kısa notun sürümü")
	f.BoolVar(&a.json, "json", false, "Makineye okunabilir sonuç")
	f.BoolVar(&a.yanit, "yanit", false, "Standart girdideki taslağı kontrol et")
	f.BoolVar(&a.ayrinti, "ayrinti", false, "Ayrıntı istendi, ölçme")
	tamSayi(&a.buKez, "bu-kez", "Sadece bu yanıta özel satır sınırı")
	tamSayi(&a.kaydet, "kaydet", "Gözlemin sıra numarası")
	f.StringVar(&a.ders, "ders", "D-006", "Ölçülen ders")
	f.StringVar(&a.ihlal, "ihlal", "", "D-006 dışındaki derslerde var veya yok")
	f.StringVar(&a.uyari, "uyari", "", "Yeniden uyarı var veya yok")
	f.StringVar(&a.ajan, "ajan", "bilinmiyor", "aynı, farklı veya bilinmiyor")
	f.StringVar(&a.modul, "modul", "", "gelistirme veya performans")
	f.StringVar(&a.alt, "alt", "", "hatirla, devret, olc veya boyut, tekrar, hiz")
	f.BoolVar(&a.guncelle, "guncelle", false, "Seçilen modülün haritasını yenile")
	f.BoolVar(&a.veri, "veri", false, "Performans ölçümünü veri setine ekle veya birikmiş veriyi özetle")
	f.BoolVar(&a.kanit, "kanit", false, "Ölçümlerden paylaşılabilir KANIT.html sayfası üret")
	f.BoolVar(&a.bekleyen, "bekleyen", false, "Sonucu belirsiz teslimleri listele")
	f.BoolVar(&a.karne, "karne", false, "Ders başına gözlem, ihlal ve farklı ajan özeti")
	f.BoolVar(&a.devirKarti, "devir-karti", false, "Farklı ajana devredilecek dersleri ve kayıt adımlarını göster")
	f.BoolVar(&a.asi, "asi", false, "Derslerin kısa denemelerini sor (ölçütsüz)")
	f.StringVar(&a.asiPuanla, "asi-puanla", "", "Deneme cevaplarını puanla ve kaydet (- ile girdiden)")
	f.BoolVar(&a.asiKarne, "asi-karne", false, "Ders başına notlu ve notsuz deneme sonucu")
	f.StringVar(&a.kirmizi, "kirmizi", "", "Test komutu: düzeltme olmadan gerçekten kalıyor mu? (--dosya ile)")
	f.StringVar(&a.dosya, "dosya", "", "--kirmizi için düzeltmeyi içeren dosyalar, virgülle")
	f.StringVar(&a.taslak, "taslak", "", "Kullanıcının sözünden ders taslağı (- ile girdiden; deftere yazmaz)")
	f.BoolVar(&a.ajanKarnesi, "ajan-karnesi", false, "Ajan başına zayıf dersler (notlu alıştırmalar)")
	f.BoolVar(&a.tazelik, "tazelik", false, "Eskimiş olabilecek dersleri göster (değiştirmez)")
	f.BoolVar(&a.olcut, "olcut", false, "Sabit soru takımıyla modelsiz ölçüm")
	f.StringVar(&a.sakli, "sakli", "", "--olcut ile: geliştirirken bakılmayan soru dosyası")
	f.StringVar(&a.yer, "yer", "", "--gorev ile: çalıştığın yer (ekran, parça); başka yere ait dersler saklanır")
	f.StringVar(&a.kok, "kok", "", "Proje veya Mnemosyne defterinin yolu")
	if err := f.Parse(args); err != nil {
		return a, err
	}
	if f.NArg() != 0 {
		return a, errors.New("Tanımsız seçenek. --help kullan.")
	}
	varlar := map[string]bool{}
	f.Visit(func(p *flag.Flag) { varlar[p.Name] = true })
	if varlar["kok"] && strings.TrimSpace(a.kok) == "" {
		return a, errors.New("--kok için bir klasör gerekli.")
	}
	izin := func(adlar ...string) error {
		for k := range varlar {
			if k != "kok" && !slices.Contains(adlar, k) {
				return fmt.Errorf("--%s bu işlemle kullanılamaz", k)
			}
		}
		return nil
	}
	varYok := func(s string) bool { return s == "var" || s == "yok" }
	switch {
	case varlar["bagla"]:
		if strings.TrimSpace(a.bagla) == "" || varlar["kok"] {
			return a, errors.New("--bagla için tek bir proje klasörü seç.")
		}
		return a, izin("bagla")
	case varlar["is-ara"]:
		if !varlar["sayfa"] {
			a.sayfa = 0
			if err := aramaKontrol(a.isAra, 1); err != nil {
				return a, err
			}
		} else if err := aramaKontrol(a.isAra, a.sayfa); err != nil {
			return a, err
		}
		return a, izin("is-ara", "json", "sayfa")
	case a.devral && a.tasi:
		return a, izin("devral", "tasi")
	case a.devral:
		if a.otomatik {
			if varlar["surum"] {
				return a, errors.New("--otomatik ile --surum birlikte kullanılmaz.")
			}
			if varlar["ajan"] {
				ad, err := ajanAdiKontrol(a.ajan)
				if err != nil {
					return a, err
				}
				a.ajan = ad
			} else {
				a.ajan = ""
			}
			return a, izin("devral", "json", "otomatik", "ajan")
		}
		if varlar["surum"] && !surumKodu.MatchString(a.surum) {
			return a, errors.New("Devir sürümü hatalı.")
		}
		return a, izin("devral", "json", "surum")
	case a.pano:
		return a, izin("pano", "gunluk")
	case varlar["sonuc"]:
		if strings.TrimSpace(a.sonuc) == "" {
			return a, errors.New("Sonuç dosyası veya - gerekli.")
		}
		return a, izin("sonuc", "json")
	case a.versiyon:
		return a, izin("versiyon")
	case varlar["al"]:
		if strings.TrimSpace(a.al) == "" {
			return a, errors.New("Yanıt dosyasının adını yaz.")
		}
		return a, izin("al", "json")
	case varlar["birak"]:
		if !surumKodu.MatchString(a.birak) {
			return a, errors.New("--birak için --emek ile alınan son iş kodu gerekli.")
		}
		return a, izin("birak", "json")
	case varlar["gorev"]:
		if strings.TrimSpace(a.gorev) == "" {
			return a, errors.New("Bir görev yaz.")
		}
		if varlar["surum"] && !surumKodu.MatchString(a.surum) {
			return a, errors.New("Görev sürüm kodu hatalı.")
		}
		return a, izin("gorev", "yer", "olcum", "surum", "json")
	case a.akis:
		return a, izin("akis")
	case a.plan:
		if varlar["surum"] && !surumKodu.MatchString(a.surum) {
			return a, errors.New("Plan için geçerli bir sürüm kodu gerekli.")
		}
		return a, izin("plan", "surum", "json")
	case varlar["kirmizi"] || varlar["dosya"]:
		if strings.TrimSpace(a.kirmizi) == "" || strings.TrimSpace(a.dosya) == "" || varlar["kok"] {
			return a, errors.New(`--kirmizi "test komutu" --dosya "duzelttigin.go" biçiminde kullan.`)
		}
		return a, izin("kirmizi", "dosya")
	case varlar["taslak"]:
		if a.taslak != "-" {
			return a, errors.New("Sözü girdiden ver: --taslak -")
		}
		return a, izin("taslak")
	case a.tazelik:
		return a, izin("tazelik")
	case a.olcut:
		return a, izin("olcut", "sakli", "ayrinti")
	case a.ajanKarnesi:
		return a, izin("ajan-karnesi")
	case a.asi:
		return a, izin("asi", "json")
	case a.asiKarne:
		return a, izin("asi-karne", "json")
	case varlar["asi-puanla"]:
		if a.asiPuanla != "-" {
			return a, errors.New("Cevapları girdiden ver: --asi-puanla -")
		}
		return a, izin("asi-puanla", "json")
	case a.kanit:
		return a, izin("kanit", "json")
	case a.bekleyen:
		return a, izin("bekleyen", "json")
	case a.karne:
		return a, izin("karne", "json")
	case a.devirKarti:
		return a, izin("devir-karti", "json")
	case a.guncelle || varlar["modul"] || varlar["alt"] || varlar["veri"]:
		if !varlar["modul"] {
			a.modul = "gelistirme"
		}
		if a.modul != "gelistirme" && a.modul != "performans" {
			return a, errors.New("Modül hatalı.")
		}
		if a.guncelle && a.alt != "" {
			return a, errors.New("Haritayı yenilemek için tüm modülü çalıştır.")
		}
		if a.gunluk && (!a.guncelle || a.modul != "gelistirme") {
			return a, errors.New("--gunluk yalnız geliştirme haritasını yenilerken kullanılabilir.")
		}
		if a.veri && a.modul != "performans" {
			return a, errors.New("--veri yalnız performans modülüyle kullanılır.")
		}
		if a.veri && a.alt != "" {
			return a, errors.New("--veri ile --alt kullanma; bütün modül ölçülür.")
		}
		return a, izin("modul", "guncelle", "alt", "json", "gunluk", "veri")
	case a.emek:
		return a, izin("emek", "json")
	case varlar["teslim"] || varlar["ilk-kabul"] || varlar["aciklama"]:
		if !surumKodu.MatchString(a.teslim) || !varlar["aciklama"] || a.aciklama < 0 || !slices.Contains([]string{"evet", "hayır", "bilinmiyor"}, a.kabul) {
			return a, errors.New("--teslim KOD --ilk-kabul evet/hayır/bilinmiyor --aciklama ADET kullan.")
		}
		return a, izin("teslim", "ilk-kabul", "aciklama", "json")
	case a.yanit || varlar["kaydet"]:
		if varlar["bu-kez"] && (a.buKez <= 0 || a.ayrinti || a.ders != "D-006") {
			return a, errors.New("Özel sınır D-006 için pozitif bir sayı olmalı.")
		}
		if a.yanit {
			return a, izin("yanit", "ayrinti", "bu-kez")
		}
		if a.kaydet <= 0 || !varYok(a.uyari) || !slices.Contains([]string{"aynı", "farklı", "bilinmiyor"}, a.ajan) {
			return a, errors.New("Kayıt numarasını, uyarı ve ajan bilgisini kontrol et.")
		}
		if a.ders == "D-006" && varlar["ihlal"] || a.ders != "D-006" && !varYok(a.ihlal) {
			return a, errors.New("D-006 dışındaki derslerde --ihlal var veya yok yaz.")
		}
		return a, izin("kaydet", "ders", "ihlal", "uyari", "ajan", "bu-kez")
	}
	if varlar["bul"] && strings.TrimSpace(a.bul) == "" {
		return a, errors.New("Bir ders kodu veya sözcük yaz.")
	}
	if varlar["surum"] && (!a.kisa || !surumKodu.MatchString(a.surum)) {
		return a, errors.New("Sürüm için --kisa ve geçerli bir kod gerekli.")
	}
	if a.kisa {
		if a.bul == "" {
			a.devir = true
		}
		return a, izin("devir", "bul", "olcum", "kisa", "surum", "hafiza")
	}
	if a.json && (a.uret || a.durum || !(a.olcum || a.devir || a.bul != "")) {
		return a, errors.New("--json için --devir, --olcum veya --bul kullan.")
	}
	return a, izin("devir", "bul", "olcum", "durum", "uret", "hafiza", "json")
}

func calis(a ayar, in io.Reader) (string, int, error) {
	if a.sonuc != "" {
		if a.sonuc != "-" {
			dosya, err := os.Open(a.sonuc)
			if err != nil {
				return "", 1, errors.New("Sonuç dosyası açılamadı.")
			}
			defer dosya.Close()
			in = dosya
		}
		kayit, err := sonucKaydet(in)
		if err != nil {
			return "", 1, err
		}
		if a.json {
			j, err := jsonMetni(kayit)
			return j, 0, err
		}
		return fmt.Sprintf("İş %s için sonuç kaydedildi.", kayit["is"]), 0, nil
	}
	if a.yanit || a.kaydet > 0 {
		return yanit(a, in)
	}
	if a.modul != "" {
		return metro(a)
	}
	if a.kanit {
		return kanitKomutu(a)
	}
	if a.taslak != "" || a.ajanKarnesi || a.tazelik || a.olcut {
		var s string
		var err error
		if a.olcut {
			s, err = olcutKomutu(a.sakli, a.ayrinti)
		} else if a.tazelik {
			s, err = tazelikKomutu()
		} else if a.ajanKarnesi {
			s, err = ajanKarnesiKomutu()
		} else {
			s, err = taslakKomutu(in)
		}
		if err != nil {
			return "", 1, err
		}
		return s, 0, nil
	}
	if a.asi || a.asiKarne || a.asiPuanla != "" {
		var s string
		var err error
		switch {
		case a.asi:
			s, err = asiSorulari(a.json)
		case a.asiKarne:
			s, err = asiKarnesi(a.json)
		default:
			s, err = asiPuanla(in, a.json)
		}
		if err != nil {
			return "", 1, err
		}
		return s, 0, nil
	}
	var s string
	var err error
	if a.versiyon {
		return "Mnemosyne " + programSurumu, 0, nil
	} else if a.isAra != "" {
		s, err = isAraKomutu(a)
	} else if a.devral && a.tasi {
		s, err = tasimaMetni()
	} else if a.devral {
		if a.otomatik {
			s, err = devralOtomatik(a)
		} else {
			s, err = devral(a)
		}
	} else if a.al != "" {
		s, err = yanitiAl(a.al, a.json)
	} else if a.birak != "" {
		s, err = birak(a.birak, in, a.json)
	} else if a.gorev != "" {
		if a.gorev == "-" {
			b, e := io.ReadAll(io.LimitReader(in, 4097))
			if e != nil || len(b) > 4096 {
				return "", 1, errors.New("Görev okunamadı veya 4096 bayttan uzun.")
			}
			a.gorev = string(b)
		}
		s, err = gorevNotu(a)
	} else if a.plan {
		s, err = planOku(a)
	} else if a.emek || a.teslim != "" {
		s, err = teslim(a)
	} else if a.bekleyen {
		s, err = bekleyenKomutu(a)
	} else if a.karne {
		s, err = karneKomutu(a)
	} else if a.devirKarti {
		s, err = devirKartiKomutu(a)
	} else {
		s, err = raporOku(a)
	}
	if err != nil {
		return "", 1, err
	}
	return s, 0, nil
}

func baslat() int {
	a, err := secenekler(os.Args[1:], os.Stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	// --kok ile depo değişse de içe aktarma yolu çağrının yapıldığı klasöre aittir.
	if a.sonuc != "" && a.sonuc != "-" {
		a.sonuc, err = filepath.Abs(a.sonuc)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Sonuç dosyasının yolu okunamadı.")
			return 2
		}
	}
	if a.bagla != "" {
		m, hata := projeBagla(a.bagla)
		if hata != nil {
			fmt.Fprintln(os.Stderr, hata)
			return 1
		}
		fmt.Println(m)
		return 0
	}
	// Kanıt, defterde değil çağrının yapıldığı projede koşar.
	if a.kirmizi != "" {
		m, tamam, hata := kirmiziKanit(".", a.kirmizi, a.dosya)
		if hata != nil {
			fmt.Fprintln(os.Stderr, "HATA", hata)
			return 2
		}
		fmt.Println(m)
		if !tamam {
			return 1
		}
		return 0
	}
	if !a.versiyon {
		if err = projeAc(a.kok); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
	}
	if a.pano {
		if err := panoBaslat(a.gunluk, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if a.akis {
		if err := akisOku(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	sonuc, durum, err := calis(a, os.Stdin)
	if err != nil {
		if a.json {
			sonuc, _ = jsonMetni(veri{"hatalar": []string{err.Error()}})
		} else {
			fmt.Fprintln(os.Stderr, "HATA", err)
		}
		if durum == 0 {
			durum = 1
		}
	}
	if sonuc != "" {
		fmt.Println(sonuc)
	}
	return durum
}
func main() { os.Exit(baslat()) }

// Akış yalnız okumaya izin verir. Her istekte defteri yeniden denetle.
// Görev metinlerini önbelleğe alma.
func akisIstegi(satir []byte) (string, error) {
	return akisNotu(satir, nil)
}

func akisNotu(satir []byte, son *tekKopya) (string, error) {
	var istek *struct {
		Plan  bool    `json:"plan"`
		Gorev *string `json:"gorev"`
		Surum string  `json:"surum"`
	}
	d := json.NewDecoder(bytes.NewReader(satir))
	d.DisallowUnknownFields()
	if d.Decode(&istek) != nil || istek == nil || d.Decode(new(any)) != io.EOF {
		return "", errors.New("Bir satıra tek bir JSON nesnesi yaz. Sadece gorev, plan ve surum alanları kullanılabilir.")
	}
	if istek.Surum != "" && !surumKodu.MatchString(istek.Surum) {
		return "", errors.New("Sürüm kodu hatalı.")
	}
	a := ayar{json: true, surum: istek.Surum}
	if istek.Gorev != nil {
		if istek.Plan {
			return "", errors.New("Plan ve görevi ayrı iste.")
		}
		a.gorev = *istek.Gorev
		return gorevNotu(a)
	}
	if istek.Plan {
		return planOku(a)
	}
	// Yalnız son kısa notu bellekte tut. Kullanıcının görevlerini saklama.
	uret := func() (string, error) {
		r, err := raporHazirla(ayar{devir: true, kisa: true, olcum: true})
		if err != nil {
			return "", err
		}
		return r.kisaIcerik(), nil
	}
	var m string
	var err error
	if son == nil {
		m, err = uret()
	} else {
		m, err = son.oku(uret)
	}
	if err != nil {
		return "", err
	}
	return notuSun(m, istek.Surum, true), nil
}

func akisOku(in io.Reader, out io.Writer) error {
	var son tekKopya
	tara := bufio.NewScanner(in)
	for tara.Scan() {
		y, err := akisNotu(tara.Bytes(), &son)
		if err != nil {
			y, _ = jsonMetni(veri{"hatalar": []string{err.Error()}})
		}
		if _, err := fmt.Fprintln(out, y); err != nil {
			return err
		}
	}
	return tara.Err()
}

// Görevden öneri üretmek dosyaları ve gerçek iş sayaçlarını değiştirmez.
func gorevNotu(a ayar) (string, error) {
	if !utf8.ValidString(a.gorev) || len(a.gorev) > 4096 {
		return "", errors.New("Görev en çok 4096 baytlık geçerli bir metin olmalı.")
	}
	konu := strings.Join(strings.Fields(a.gorev), " ")
	if konu == "" {
		return "", errors.New("Bir görev yaz.")
	}
	switch strings.Join(kelimeler(konu), " ") {
	case "gelistir", "devam", "devam et":
		return devral(a)
	}
	r, err := raporHazirla(ayar{kisa: true, olcum: a.olcum})
	if err != nil {
		return "", err
	}
	secilen, err := r.kaynak.oner(konu, a.yer)
	if err != nil {
		return "", err
	}
	r.devir.Kalan, r.devir.Yapilan = konu, ""
	r.devir.Dersler = secilen
	not := r.kisaIcerik() + r.kaynak.yerNotu(konu, a.yer, secilen) + r.kaynak.digerleri(konu, a.yer, secilen)
	if !a.json || a.surum == iz(not) {
		return notuSun(not, a.surum, a.json), nil
	}
	kodlar := make([]string, 0, len(secilen))
	for _, d := range secilen {
		kodlar = append(kodlar, d.No)
	}
	return jsonMetni(veri{"not": not, "dersler": kodlar, "degisti": true, "surum": iz(not)})
}
