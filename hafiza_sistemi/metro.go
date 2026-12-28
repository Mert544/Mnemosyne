package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

// Gerçek komutu ikinci bir süreçte sınar. Bu, farklı bir ajan gözlemi değildir.
func komut(girdi string, beklenen int, args ...string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	ctx, iptal := context.WithTimeout(context.Background(), 10*time.Second)
	defer iptal()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Stdin = strings.NewReader(girdi)
	b, err := cmd.Output()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != beklenen {
		return "", fmt.Errorf("Komut başarısız • %s (%v)", strings.Join(args, " "), err)
	}
	return string(b), nil
}
func uyum(ok bool, m string) error {
	if !ok {
		return errors.New(m)
	}
	return nil
}
func sinirDene(n int) error {
	if n <= 0 || n > 1000 {
		return errors.New("D-006 satır sınırını kontrol et.")
	}
	tam := strings.Repeat("Örnek\n   \n", n)
	if n > 1 {
		if _, err := komut(tam, 1, "--yanit", "--bu-kez", fmt.Sprint(n-1)); err != nil {
			return err
		}
	}
	if _, err := komut(tam, 0, "--yanit"); err != nil {
		return err
	}
	if _, err := komut(tam+"Ek", 1, "--yanit"); err != nil {
		return err
	}
	_, err := komut(tam+"Ek", 0, "--yanit", "--ayrinti")
	return err
}

func gelistirme(a ayar) (veri, string, int, error) {
	alt := a.alt
	if !slices.Contains([]string{"", "hatirla", "devret", "olc"}, alt) {
		return nil, "", 2, errors.New("Bölüm hatirla, devret veya olc olmalı.")
	}
	defterMetni, okuma := oku(asil)
	f, dersHatasi := defteriAyir(defterMetni)
	hafiza, hafizaHatasi := oku(hafizaYolu)
	durum := map[string]string{}
	kararlar := map[string]string{}

	rapor := veri{"durum": durum}
	var metin strings.Builder
	ilk := ""
	test := func(ad string, atla bool, deneme func() error) {
		sonuc := "geçti"
		if atla {
			sonuc = "bekle"
		} else if err := deneme(); err != nil {
			sonuc = "durdu"
			if ilk == "" {
				ilk = ad
			}
			fmt.Fprintf(&metin, "%s • %s\n", ad, err)
		}
		durum[ad] = sonuc
		fmt.Fprintln(&metin, ad, sonuc)
	}
	n, sinirHatasi := sinir(f.indeks["D-006"].Kontrol)
	if alt == "" || alt == "hatirla" {
		test("H1", false, func() error {
			if okuma != nil {
				return okuma
			}
			for _, q := range []string{"D-006", "kisa yaz"} {
				liste, err := f.bul(q)
				if err != nil || !slices.ContainsFunc(liste, func(d ders) bool { return d.No == "D-006" }) {
					return errors.New("Kısa yazma dersi bulunamadı.")
				}
			}
			return nil
		})
		test("H2", false, func() error {
			if dersHatasi != nil {
				return dersHatasi
			}
			if _, err := defteriAyir(defterMetni + "\nkural: ek"); err == nil {
				return errors.New("Çift alan atlandı.")
			}
			if _, err := defteriAyir(defterMetni + "\n" + defterMetni); err == nil {
				return errors.New("Yinelenen ders atlandı.")
			}
			return nil
		})
		test("H3", false, func() error {
			if hafizaHatasi != nil {
				return hafizaHatasi
			}
			if err := f.karsilastir(hafiza); err != nil {
				return err
			}
			if sinirHatasi != nil {
				return sinirHatasi
			}
			for _, d := range f.liste {
				if d.Karar != nil {
					kararlar[d.No] = d.Karar.Durum
				}
			}
			for no, s := range kararlar {
				if s != "aynı" {
					return fmt.Errorf("%s karar dayanağını yeniden incele", no)
				}
			}
			return nil
		})
	}
	if alt == "" || alt == "devret" {
		test("D1", false, func() error {
			if _, err := f.devir(hafiza); err != nil {
				return err
			}
			_, err := f.devir(hafiza + "\n- 2026-01-01 | Ajan | İş | ")
			return uyum(err != nil, "Eksik son satır kabul edildi.")
		})
		test("D2", false, func() error {
			p, err := f.devir("## Günlük\n- 2026-01-01 | Ajan | D-006 | D-006 uygula")
			if err != nil {
				return err
			}
			r := raporKisa(p)
			s := r.kisaNot("")
			if len(p.Dersler) != 1 || !strings.Contains(s, p.Dersler[0].Kapsam) {
				return errors.New("İstisna eksik.")
			}
			surum := s[strings.LastIndex(s, " ")+1:]
			if r.kisaNot(surum) != "Değişmedi." {
				return errors.New("Sürüm kontrolü bozuk.")
			}
			r.devir.Dersler[0].Kapsam = "Değişen istisna"
			if !strings.Contains(r.kisaNot(surum), "Değişen istisna") {
				return errors.New("İstisna güncellenmedi.")
			}
			for _, d := range f.liste {
				if d.Karar == nil {
					continue
				}
				k := *d.Karar
				k.Durum = "değişti"
				d.Karar = &k
				if !strings.Contains(d.metin(true), k.Gerekce) || !strings.Contains(d.metin(false), "yeniden incele") {
					return errors.New("Karar uyarısı yok.")
				}
			}
			return nil
		})
		test("D3", durum["D1"] == "durdu" || durum["D2"] == "durdu" || durum["H3"] == "durdu" || durum["H2"] == "durdu", func() error {
			s, err := komut("", 0, "--devir", "--json")
			if err != nil {
				return err
			}
			var veri struct{ Devir is }
			if json.Unmarshal([]byte(s), &veri) != nil || veri.Devir.Kalan == "" || strings.Contains(s, `"kaynak":`) {
				return errors.New("Devir eksik veya gereksiz kaynak içeriyor.")
			}
			kisa, err := komut("", 0, "--kisa")
			if err != nil {
				return err
			}
			return uyum(kisa == raporKisa(veri.Devir).kisaNot("")+"\n", "Kısa not eşleşmiyor.")
		})
	}
	var gruplar olcumler
	var olcumMetni string
	if alt == "" || alt == "olc" {
		test("Ö1", durum["H3"] == "durdu", func() error {
			if sinirHatasi != nil {
				return sinirHatasi
			}
			if err := f.karsilastir(hafiza); err != nil {
				return err
			}
			return sinirDene(n)
		})
		veri, err := oku(olcumYolu)
		olcumMetni = veri
		test("Ö2", false, func() error {
			if err != nil {
				return err
			}
			if _, hata := sonucBaglari(veri); hata != nil {
				return hata
			}
			e, e1 := emekOku(veri)
			if e1 != nil {
				return e1
			}
			if alt == "" {
				rapor["emek"] = e
			}
			deneme := "- [İş/0000000000000000] ilk kabul bilinmiyor, yeniden açıklama 0.\n- [İş/0000000000000000] ilk kabul hayır, yeniden açıklama 2."
			kontrol, hata := emekOku(deneme)
			if hata != nil || kontrol.Toplam != 1 || kontrol.Aciklama != 2 {
				return errors.New("Teslim iki kez sayıldı.")
			}
			g, hata := olcumOku("- [D-003/1] ihlal var, yeniden uyarı yok, ajan aynı.\n- [D-003/2] ihlal yok, yeniden uyarı var, ajan farklı.")
			o := g["D-003"]
			return uyum(hata == nil && o.Ihlal == 1 && o.Uyari == 1 && o.Farkli == (sayac{1, 0, 1}) && o.incele, "Ölçüm grupları karıştı.")
		})
		test("Ö3", false, func() error {
			if err != nil {
				return err
			}
			var hata error
			gruplar, hata = olcumOku(veri)
			if hata != nil {
				return hata
			}
			for _, i := range []int{1, 3} {
				if _, hata = olcumOku(fmt.Sprintf("- [D-003/1] ihlal yok, yeniden uyarı yok.\n- [D-003/%d] ihlal yok, yeniden uyarı yok.", i)); hata == nil {
					return errors.New("Sıra hatası geçildi.")
				}
			}
			return nil
		})
	}
	if alt != "" {
		rapor["alt"] = alt
		rapor["siradaki"] = nil
	} else {
		test("X1", ilk != "", func() error {
			once, err := oku(olcumYolu)
			if err != nil {
				return err
			}
			s, err := komut("", 0, "--bul", "D-006", "--devir", "--olcum", "--json")
			if err != nil {
				return err
			}
			var veri struct {
				Dersler []ders
				Devir   is
			}
			if err = json.Unmarshal([]byte(s), &veri); err != nil || len(veri.Dersler) != 1 {
				return errors.New("D-006 devri okunamadı.")
			}
			d := veri.Dersler[0]
			for _, ders := range veri.Devir.Dersler {
				if ders.No == d.No && ders.Kontrol != d.Kontrol {
					return errors.New("İlgili kural eski.")
				}
			}
			limit, err := sinir(d.Kontrol)
			if err != nil || limit != n {
				return errors.New("Kural uyuşmuyor.")
			}
			s = strings.Repeat("Satır\n", n)
			if _, err = komut(s+"Ek", 1, "--yanit"); err != nil {
				return err
			}
			if _, err = komut(s, 0, "--yanit"); err != nil {
				return err
			}
			sonra, err := oku(olcumYolu)
			return uyum(err == nil && once == sonra, "Gerçek kayıtlar değişti.")
		})
		rapor["kararlar"] = kararlar
		rapor["sinir"] = nil
		if durum["H3"] == "geçti" {
			rapor["sinir"] = n
		}
		incele := devirSayilari(rapor, durum, gruplar)
		rapor["siradaki"] = "X2"
		fmt.Fprintln(&metin, "X2", durum["X2"])
		if len(incele) > 0 {
			fmt.Fprintln(&metin, "İncelenecek dersler", strings.Join(incele, ", "))
		}
	}
	if a.guncelle && ilk == "" {
		takip, err := f.takip(hafiza, olcumMetni, gruplar, a.gunluk)
		if err != nil {
			// Yarım raporu haritaya yaz ki eski yeşil durum diskte kalmasın.
			durum["X2"] = "durdu"
			if s, ok := rapor["siradaki"].(string); !ok || s == "" {
				rapor["siradaki"] = "X2"
			}
			return rapor, strings.TrimSpace(metin.String()), 1, err
		}
		rapor["takip"] = takip
	}
	rc := 0
	if ilk != "" {
		rapor["siradaki"] = ilk
		rc = 1
	}
	if rapor["siradaki"] != nil {
		fmt.Fprintln(&metin, "Sıradaki durak", rapor["siradaki"])
	}
	return rapor, strings.TrimSpace(metin.String()), rc, nil
}
func raporKisa(p is) rapor { return rapor{devir: p} }

func metro(a ayar) (string, int, error) {
	if a.veri && !a.guncelle {
		return veriOzet(a.json)
	}
	var r veri
	var s string
	var rc int
	var err error
	alan := "veri"
	if a.modul == "gelistirme" {
		r, s, rc, err = gelistirme(a)
	} else {
		alan = "performansVeri"
		r, s, err = performans(a.alt)
		if err != nil && a.guncelle {
			// Eski başarılı ölçümü güncelmiş gibi bırakma.
			if hata := haritaYaz(alan, `{"durum":"durdu"}`); hata != nil {
				err = errors.Join(err, hata)
			}
		}
	}
	if err != nil {
		if a.guncelle && a.modul == "gelistirme" && r != nil {
			if j, hata := jsonMetni(r); hata != nil {
				err = errors.Join(err, hata)
			} else if hata := haritaYaz(alan, j); hata != nil {
				err = errors.Join(err, hata)
			}
		}
		return "", rc, err
	}
	j, err := jsonMetni(r)
	if err != nil {
		return "", 1, err
	}
	if a.guncelle {
		if err := haritaYaz(alan, j); err != nil {
			return "", 1, err
		}
		if a.veri && a.modul == "performans" {
			if err := veriEkle(r); err != nil {
				return "", 1, err
			}
		}
	}
	if a.json {
		return j, rc, nil
	}
	return s, rc, nil
}

// İki ajan aynı anda farklı modülleri yenilerse ikisinin de son ölçümünü koru.
// Kilidi beklerken dosya değişmişse eski kopyaya yazma.
func haritaYaz(alan, jsonVerisi string) error {
	for {
		f, err := haritaKilitAc()
		if err != nil {
			return err
		}
		b, izin, tazele, err := haritaIcerik(f)
		if err != nil || tazele {
			f.Close()
			if err != nil {
				return err
			}
			continue
		}
		m, err := temiz(b)
		if err != nil {
			f.Close()
			return err
		}
		once, sonra, err := veriAlani(m, alan)
		if err != nil {
			f.Close()
			return err
		}
		yeni := once + jsonVerisi + sonra
		if yeni == m {
			f.Close()
			return nil
		}
		err = haritaDegistir(yeni, izin)
		f.Close()
		return err
	}
}

// Yazım yarıda kalırsa var olan harita kullanılabilir kalsın.
func haritaDegistir(yeni string, izin os.FileMode) error {
	tmp, err := os.CreateTemp(".", ".metro-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err = tmp.Chmod(izin); err == nil {
		_, err = tmp.WriteString(yeni)
	}
	kapat := tmp.Close()
	if err != nil {
		return err
	}
	if kapat != nil {
		return kapat
	}
	return renameDene(tmp.Name(), haritaYolu)
}

// Arayüzde yalnızca paylaşılabilir ders alanları vardır. Günlük metni ayrıca
// istenmedikçe dosyaya aktarılmaz. İş kodu ve ders sayacı ayrı tutulur.
func (f defter) takip(hafiza, olcumMetni string, gruplar olcumler, metinle bool) (veri, error) {
	satirlar, err := gunluk(hafiza)
	if err != nil {
		return nil, err
	}
	dersler := make([]veri, 0, len(f.liste))
	for _, d := range f.liste {
		diger := 0
		for _, n := range d.turler {
			diger += n
		}
		dersler = append(dersler, veri{
			"no": d.No, "kural": d.Kural, "not": d.metin(true), "etiket": d.etiketler,
			"tekrar": d.tekrar, "olcum": gruplar[d.No].sayac,
			"yalniz": d.yalniz, "digerHata": diger,
		})
	}
	// Ö2 doğrulamasından geçen kayıtlarda, belirsiz bir teslimin
	// ardından netleşen sonuç varsa yalnızca son durum gösterilir.
	sonuclar := map[string]veri{}
	for _, s := range strings.Split(olcumMetni, "\n") {
		if a := teslimSatiri.FindStringSubmatch(s); a != nil {
			sonuclar[a[1]] = veri{"kabul": a[2], "aciklama": a[3]}
		}
	}
	baglar, err := sonucBaglari(olcumMetni)
	if err != nil {
		return nil, err
	}
	karsilastir, err := ajanEmek(satirlar, baglar, sonuclar)
	if err != nil {
		return nil, err
	}
	sonIsler := []veri{}
	for i := len(satirlar) - 1; i >= 0 && len(sonIsler) < 5; i-- {
		p, err := isiAyir(satirlar[i])
		if err != nil {
			return nil, errors.New("Takipte gösterilecek günlük satırını kontrol et.")
		}
		kodu := isKodu(satirlar[i])
		satir := veri{"tarih": p.Tarih, "kod": kodu, "sonuc": sonuclar[kodu], "bag": baglar[kodu]}
		if d, err := f.devirSatiri(satirlar[i]); err == nil {
			satir["kisa_uygun"] = slices.ContainsFunc(d.Dersler, func(x ders) bool { return x.No == "D-006" })
		}
		if metinle {
			satir["yapilan"], satir["kalan"] = p.Yapilan, p.Kalan
			dersler := []string{}
			metin := p.Yapilan + " " + p.Kalan
			for _, es := range tamEslesmeler(kod, metin) {
				no := metin[es[0]:es[1]]
				if _, ok := f.indeks[no]; ok && !slices.Contains(dersler, no) {
					dersler = append(dersler, no)
				}
			}
			satir["dersler"] = dersler
		}
		sonIsler = append(sonIsler, satir)
	}
	return veri{"proje": projeKimligi, "isSayisi": len(satirlar), "dersler": dersler, "isler": sonIsler, "surum": programSurumu, "karsilastir": karsilastir}, nil
}

func devirSayilari(rapor veri, durum map[string]string, gruplar olcumler) []string {
	incele := []string{}
	rapor["kisa"], rapor["devir"] = nil, nil
	durum["X2"] = "bekle"
	if gruplar != nil {
		var toplam sayac
		for _, no := range slices.Sorted(maps.Keys(gruplar)) {
			o := gruplar[no]
			toplam.Toplam += o.Farkli.Toplam
			toplam.Ihlal += o.Farkli.Ihlal
			toplam.Uyari += o.Farkli.Uyari
			if o.incele {
				incele = append(incele, no)
			}
		}
		if toplam.Toplam > 0 {
			durum["X2"] = "gözlem"
		}
		rapor["kisa"], rapor["devir"] = gruplar["D-006"].sayac, toplam
	}
	rapor["incele"] = incele

	return incele
}

type isOzeti struct {
	Is       int `json:"is"`
	Tekrar   int `json:"tekrar"`
	Aciklama int `json:"aciklama"`
}

// Her işin son teslimini bir defa al. Ajanı belirtilmeyen eski kayıtları
// "aynı ajan" sınıfına sokmak karşılaştırmayı yanıltır.
func ajanEmek(gunluk []string, baglar, sonuclar map[string]veri) (map[string]isOzeti, error) {
	adet := map[string]int{}
	for _, satir := range gunluk {
		adet[isKodu(satir)]++
	}
	gruplar := map[string]isOzeti{"aynı": {}, "farklı": {}, "bilinmiyor": {}}
	for k, bag := range baglar {
		if adet[k] != 1 || sonuclar[k] == nil {
			return nil, errors.New("Devir sonucu tek bir iş ve teslimle eşleşmeli.")
		}
		if _, ok := gruplar[fmt.Sprint(bag["ajan"])]; !ok {
			return nil, errors.New("Geçersiz ajan bilgisi.")
		}
	}
	for kod, sonuc := range sonuclar {
		ajan := "bilinmiyor"
		if bag, ok := baglar[kod]; ok {
			ajan = fmt.Sprint(bag["ajan"])
		}
		n, err := dogal(fmt.Sprint(sonuc["aciklama"]))
		if err != nil {
			return nil, err
		}
		o := gruplar[ajan]
		o.Is++
		if n > 0 {
			o.Tekrar++
		}
		o.Aciklama += n
		gruplar[ajan] = o
	}
	return gruplar, nil
}

// Yerel sayfayı kayıtlardan bellekte hazırla. Her açılışta bütün teknik
// denemeleri koşma ve günlük metinlerini kalıcı HTML'e kopyalama.
func panoHTML(gunlukMetni bool) (string, error) {
	m, err := oku(haritaYolu)
	if err != nil {
		return "", err
	}
	once, sonra, err := veriAlani(m, "veri")
	if err != nil {
		return "", err
	}
	var son struct {
		Durum    map[string]string `json:"durum"`
		Siradaki string            `json:"siradaki"`
	}
	if json.Unmarshal([]byte(m[len(once):len(m)-len(sonra)]), &son) != nil || son.Durum == nil || son.Durum[son.Siradaki] == "" {
		return "", errors.New("Önce --modul gelistirme --guncelle çalıştır.")
	}
	r, err := raporHazirla(ayar{kisa: true})
	if err != nil {
		return "", err
	}
	kararlar := map[string]string{}
	for _, d := range r.kaynak.liste {
		if d.Karar != nil {
			kararlar[d.No] = d.Karar.Durum
		}
	}
	if kararlar["D-002"] != "aynı" {
		return "", errors.New("METRO.html sürümü doğrulanamadı. D-002 kararını incele.")
	}
	limit, err := sinir(r.kaynak.indeks["D-006"].Kontrol)
	if err != nil {
		return "", err
	}
	hafiza, err := oku(hafizaYolu)
	if err != nil {
		return "", err
	}
	if err = r.kaynak.karsilastir(hafiza); err != nil {
		return "", err
	}
	olcum, err := oku(olcumYolu)
	if err != nil {
		return "", err
	}
	gruplar, err := olcumOku(olcum)
	if err != nil {
		return "", err
	}
	e, err := emekOku(olcum)
	if err != nil {
		return "", err
	}
	takip, err := r.kaynak.takip(hafiza, olcum, gruplar, gunlukMetni)
	if err != nil {
		return "", err
	}
	rapor := veri{"takip": takip, "durum": son.Durum, "siradaki": son.Siradaki, "kararlar": kararlar, "sinir": limit, "emek": e}
	devirSayilari(rapor, son.Durum, gruplar)
	j, err := jsonMetni(rapor)
	if err != nil {
		return "", err
	}
	return once + j + sonra, nil
}
