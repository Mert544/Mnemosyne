package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSecenekler(t *testing.T) {
	for _, s := range []string{
		"--bagla . --devral", "--bagla . --kok .", "--is-ara x --sayfa 0", "--is-ara x --gunluk", "--sayfa 1",
		"--devral --kaydet 1", "--devral --surum hata", "--akis --uret", "--plan --devir", "--plan --surum bozuk", "--akis --kaydet 1",
		"--modul performans --alt boyut --guncelle", "--bu-kez 3",
		"--yanit --bu-kez 0", "--yanit --bu-kez 0xa", "--kaydet 1 --uyari belki",
		"--kaydet 1 --ders D-003 --uyari yok", "--teslim 0123456789abcdef --ilk-kabul evet",
	} {
		if _, err := secenekler(strings.Fields(s), io.Discard); err == nil {
			t.Errorf("Geçersiz seçenekler kabul edildi • %s", s)
		}
	}
	a, err := secenekler(strings.Fields("--kaydet 010 --bu-kez 08 --uyari yok"), io.Discard)
	if err != nil || a.kaydet != 10 || a.buKez != 8 {
		t.Fatalf("Sayılar onluk okunmadı • %+v %v", a, err)
	}
}

func TestBirakDersKoduSiniri(t *testing.T) {
	uzun := strings.Repeat("a", 240)
	girdi := `{"ajan":"A","yapilan":"` + uzun + `","kalan":"k","dersler":["D-001"]}`
	if _, err := birakSatiri(strings.NewReader(girdi)); err != nil {
		// Ekler yazanın 240 harfinden düşmez.
		t.Errorf("240 harflik özet ders koduyla reddedildi • %v", err)
	}
	kisa := strings.Repeat("b", 220)
	girdi2 := `{"ajan":"A","yapilan":"` + kisa + `","kalan":"k","dersler":["D-001"]}`
	s, err := birakSatiri(strings.NewReader(girdi2))
	if err != nil || !strings.Contains(s, "[D-001]") {
		t.Errorf("Sığan kod eklemesi reddedildi • %q %v", s, err)
	}
}

func TestGorevBosluk(t *testing.T) {
	if _, err := secenekler([]string{"--gorev", "   "}, io.Discard); err == nil {
		t.Error("Boşluk-only --gorev kabul edildi.")
	}
	if _, err := gorevNotu(ayar{gorev: "   "}); err == nil || !strings.Contains(err.Error(), "Bir görev yaz") {
		t.Errorf("Boşluk görev net mesaj vermedi • %v", err)
	}
}

func TestAramaBirlesikIsaret(t *testing.T) {
	if err := aramaKontrol("́", 1); err == nil {
		t.Error("Yalnız birleşik işaret sorgusu reddedilmedi.")
	}
	if err := aramaKontrol("odeme", 1); err != nil {
		t.Errorf("Geçerli sorgu reddedildi • %v", err)
	}
}

func TestPlanVeAkis(t *testing.T) {
	geciciDefter(t)
	yaz := func(ad, s string) {
		t.Helper()
		if err := os.WriteFile(ad, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const bas = "## Dersler\n- [D-006] en çok 6 satır | tekrar: 1\n## Plan\n"
	const son = "\n## Günlük\n- 2026-01-01 | A | D-006 | Son iş."
	const plan = "Go\nHatırla, Devret, Ölç."
	yaz(hafizaYolu, bas+plan+son)
	yaz(asil, ornekDers)
	yaz(olcumYolu, "")
	if _, err := raporOku(ayar{devir: true, uret: true}); err != nil {
		t.Fatal(err)
	}
	not, err := raporOku(ayar{devir: true, kisa: true, olcum: true})
	if err != nil {
		t.Fatal(err)
	}
	metin, kod, _ := strings.Cut(not, "\nSürüm ")
	istekler := []string{`{"plan":true}`, `{}`, `{"surum":"` + kod + `"}`, `{"plan":true,"surum":"` + iz(plan) + `"}`,
		`{"kaydet":1}`, `{"surum":"hata"}`, `{}{}`, `null`, `{`, `{}`}
	var yanit bytes.Buffer
	if err := akisOku(strings.NewReader(strings.Join(istekler, "\n")), &yanit); err != nil {
		t.Fatal(err)
	}
	var satirlar []veri
	for _, s := range strings.Split(strings.TrimSpace(yanit.String()), "\n") {
		var v veri
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			t.Fatal(err)
		}
		satirlar = append(satirlar, v)
	}
	if len(satirlar) != len(istekler) || satirlar[0]["not"] != plan || satirlar[1]["not"] != metin || satirlar[1]["surum"] != kod || satirlar[9]["not"] != metin {
		t.Fatalf("Plan, kısa not veya hata sonrası okuma bozuk • %v", satirlar)
	}
	for _, v := range satirlar[2:4] {
		if v["degisti"] != false || v["not"] != nil {
			t.Fatalf("Değişmeyen not gönderildi • %v", v)
		}
	}
	for _, v := range satirlar[4:9] {
		if v["hatalar"] == nil {
			t.Fatal(v)
		}
	}
	if m, err := oku(olcumYolu); err != nil || m != "" {
		t.Fatal("Akış ölçüme yazdı.")
	}
	yaz(haritaYolu, "Örnek")
	var onbellek tekKopya
	girdi := []byte("{}")
	v1, err := akisNotu(girdi, &onbellek)
	if err != nil || onbellek.surum == "" || !strings.Contains(v1, "Son iş.") {
		t.Fatal(v1, err)
	}
	paket, err := devral(ayar{json: true})
	var sonuc veri
	if err != nil || json.Unmarshal([]byte(paket), &sonuc) != nil || sonuc["son_is"] != iz(strings.Split(son, "\n")[2]) || sonuc["not"] != metin {
		t.Fatal(paket, err)
	}
	if kisa, err := gorevNotu(ayar{gorev: "Geliştir!", json: true}); err != nil || kisa != paket {
		t.Fatal(kisa, err)
	}
	if kisa, err := devral(ayar{surum: sonuc["surum"].(string)}); err != nil || kisa != "Değişmedi." {
		t.Fatal(kisa, err)
	}
	// Dosya boyu değişmeden iş değişir. Eski kopya geri verilmemeli.
	yaz(hafizaYolu, bas+plan+strings.Replace(son, "Son iş.", "Tek iş.", 1))
	if v2, err := akisNotu(girdi, &onbellek); err != nil || v2 == v1 || !strings.Contains(v2, "Tek iş.") {
		t.Fatal(v2, err)
	}
	yaz(hafizaYolu, bas+plan+strings.Replace(son, "| A |", "| B |", 1))
	if kisa, err := devral(ayar{surum: sonuc["surum"].(string)}); err != nil || kisa == "Değişmedi." {
		t.Fatal(kisa, err)
	}
	yaz(hafizaYolu, bas+plan+son+" Yeni görev.")
	if s, err := akisIstegi([]byte(istekler[2])); err != nil || !strings.Contains(s, "Yeni görev.") {
		t.Fatalf("Eski devir • %s %v", s, err)
	}
	if s, err := planOku(ayar{surum: iz(plan)}); err != nil || s != "Değişmedi." {
		t.Fatal(s, err)
	}
	yaz(hafizaYolu, bas+plan+"\n## Plan\nBaşka plan."+son)
	if _, err := planOku(ayar{}); err == nil {
		t.Fatal("İki plan kabul edildi.")
	}
	yaz(cekirdekYolu, "bozuk")
	if _, err := akisIstegi([]byte(istekler[2])); err == nil {
		t.Fatal("Bozuk çekirdek atlandı.")
	}
}

func TestHaritaModulleri(t *testing.T) {
	geciciDefter(t)
	const sayfa = `<script id="veri" type="application/json">{}</script><script id="performansVeri" type="application/json">{}</script>`
	if err := os.WriteFile(haritaYolu, []byte(sayfa), 0600); err != nil {
		t.Fatal(err)
	}
	once := dosyaIzi(haritaYolu)
	basla, hata := make(chan struct{}), make(chan error, 2)
	for _, ad := range []string{"veri", "performansVeri"} {
		go func() { <-basla; hata <- haritaYaz(ad, `{"alan":"`+ad+`"}`) }()
	}
	close(basla)
	for range 2 {
		if err := <-hata; err != nil {
			t.Error(err)
		}
	}
	m, err := oku(haritaYolu)
	if err != nil || once == "" || dosyaIzi(haritaYolu) != once || !strings.Contains(m, `{"alan":"veri"}`) || !strings.Contains(m, `{"alan":"performansVeri"}`) {
		t.Fatalf("İki güncellemeden biri kayboldu veya ekran izi değişti. %v %s", err, m)
	}
	if _, _, err := metro(ayar{modul: "performans", guncelle: true}); err == nil {
		t.Fatal("Eksik defterle performans ölçüldü.")
	}
	if m, err := oku(haritaYolu); err != nil || !strings.Contains(m, `{"alan":"veri"}`) || !strings.Contains(m, `{"durum":"durdu"}`) {
		t.Fatal(m, err)
	}
}

func TestMetroGelistirmeHataHaritasi(t *testing.T) {
	geciciDefter(t)
	ekDefterKur(t)
	const sayfa = `<script id="veri" type="application/json">{}</script><script id="performansVeri" type="application/json"></script>`
	if err := os.WriteFile(haritaYolu, []byte(sayfa), 0600); err != nil {
		t.Fatal(err)
	}
	const satir = "- 2026-01-01 | Ajan | İş | Devam."
	ekYaz(t, hafizaYolu, ekHafiza(satir))
	haritaRaporu := func() map[string]any {
		t.Helper()
		m, err := oku(haritaYolu)
		if err != nil {
			t.Fatal(err)
		}
		_, devam, _ := strings.Cut(m, `<script id="veri" type="application/json">`)
		js, _, ok := strings.Cut(devam, "</script>")
		var r map[string]any
		if !ok || json.Unmarshal([]byte(js), &r) != nil {
			t.Fatalf("Harita veri bloğu okunamadı: %s", m)
		}
		return r
	}
	a := ayar{modul: "gelistirme", alt: "hatirla", guncelle: true}
	if _, rc, err := metro(a); err != nil || rc != 0 {
		t.Fatalf("Başarılı geliştirme koşusu • rc=%d err=%v", rc, err)
	}
	if ilk := haritaRaporu(); ilk["takip"] == nil {
		t.Fatal("Başarılı koşuda takip bloğu yazılmadı.")
	}
	ekYaz(t, hafizaYolu, ekHafiza(satir, "bozuk", "- 2026-01-02 | Ajan | İş 2 | Devam."))
	if _, _, err := metro(a); err == nil {
		t.Fatal("Bozuk günlük satırıyla takip geçti.")
	}
	r := haritaRaporu()
	durum, _ := r["durum"].(map[string]any)
	if durum["X2"] != "durdu" || r["siradaki"] != "X2" || r["takip"] != nil {
		t.Fatalf("Hata sonrası harita eski durumu koruyor: %v", r)
	}
}

func TestIsArsivi(t *testing.T) {
	geciciDefter(t)
	s := "## Günlük\n"
	for _, no := range []string{"1", "2", "3", "4", "5", "6", "7"} {
		s += "- 2026-01-02 | GizliAjan | Ödeme " + no + " [D-002] | Ekranı dene.\n"
	}
	yaz := func(m string) {
		t.Helper()
		if err := os.WriteFile(hafizaYolu, []byte(m), 0600); err != nil {
			t.Fatal(err)
		}
	}
	yaz(s)
	var a isArsivi
	r, err := a.ara("odeme EKRANI", 1)
	if err != nil || r.Toplam != 7 || len(r.Isler) != 6 || r.Isler[0].Yapilan != "Ödeme 7 [D-002]" {
		t.Fatalf("Sıra veya arama bozuk • %+v %v", r, err)
	}
	if m, _ := jsonMetni(r); strings.Contains(m, "GizliAjan") {
		t.Fatal("Ajan alanı yanıta karıştı.")
	}
	r, err = a.ara("D-002", 2)
	if err != nil || len(r.Isler) != 1 || r.Isler[0].Yapilan != "Ödeme 1 [D-002]" {
		t.Fatalf("Sayfa bozuk • %+v %v", r, err)
	}
	kod := r.Isler[0].Kod
	yaz(strings.Replace(s, "Ödeme 1", "Ödeme 8", 1))
	if r, err = a.ara(kod, 1); err != nil || r.Toplam != 0 {
		t.Fatal("Aynı boydaki yeni defter okunmadı.", err)
	}
	yaz(s + "## Günlük\nbozuk")
	if _, err = a.ara("odeme", 1); err == nil {
		t.Fatal("Çift başlıkta eski sonuçlar gösterildi.")
	}
}

func TestProjeAyrimi(t *testing.T) {
	eski := projeKimligi
	defer func() { projeKimligi = eski }()
	geciciDefter(t)
	if err := yeniDosya(hafizaYolu, "İlk defter"); err != nil {
		t.Fatal(err)
	}
	if err := yeniDosya(asil, "Dersler"); err != nil {
		t.Fatal(err)
	}
	if _, err := projeBagla("."); err == nil {
		t.Fatal("Eski defterin önüne yeni defter açıldı.")
	}
	if err := yeniDosya(hafizaYolu, "İkinci defter"); err == nil {
		t.Fatal("Var olan dosya değiştirildi.")
	}
	if h, _ := oku(hafizaYolu); h != "İlk defter" {
		t.Fatal("Defter korunmadı.")
	}
	if err := os.MkdirAll("alt/.git", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir("alt"); err != nil {
		t.Fatal(err)
	}
	if _, err := projeBul(""); err == nil {
		t.Fatal("Ayrı Git deposunun üstündeki defter seçildi.")
	}
	if err := os.MkdirAll(".mnemosyne/"+klasor, 0700); err != nil {
		t.Fatal(err)
	}
	for _, ad := range []string{"kimlik", hafizaYolu, asil, cekirdekYolu, olcumYolu, haritaYolu} {
		if err := yeniDosya(".mnemosyne/"+ad, "0000000000000001"); err != nil {
			t.Fatal(err)
		}
	}
	if err := projeAc(""); err != nil {
		t.Fatal(err)
	}
	ilki := isKodu("iş")
	projeKimligi = "0000000000000002"
	if isKodu("iş") == ilki || ilki == iz("iş") {
		t.Fatal("İş kodu projeye bağlı olmalı.")
	}
}

func TestProjeBulMnemosyneOnceligi(t *testing.T) {
	eskiKimlik := projeKimligi
	eskiDizin, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		projeKimligi = eskiKimlik
		if e := os.Chdir(eskiDizin); e != nil {
			t.Error(e)
		}
	}()
	kok, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(kok, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	defter := filepath.Join(kok, ".mnemosyne")
	if err := os.MkdirAll(filepath.Join(defter, "hafiza_sistemi"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, ad := range []string{"kimlik", hafizaYolu, asil, cekirdekYolu, olcumYolu, haritaYolu} {
		icerik := "x\n"
		if ad == "kimlik" {
			icerik = "0123456789abcdef\n"
		}
		if err := os.WriteFile(filepath.Join(defter, ad), []byte(icerik), 0600); err != nil {
			t.Fatal(err)
		}
	}
	alt := filepath.Join(kok, "docs")
	if err := os.Mkdir(alt, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(alt, hafizaYolu), []byte("alt defter"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(alt); err != nil {
		t.Fatal(err)
	}
	if bulunan, err := projeBul(""); err != nil || bulunan != defter {
		t.Fatalf("Alt HAFIZA.md bağlı defteri gölgeledi • %q %v", bulunan, err)
	}
	if err := projeAc(""); err != nil {
		t.Fatal(err)
	}
	if projeKimligi != "0123456789abcdef" {
		t.Fatalf("Bağlı proje kimliği yüklenmedi • %q", projeKimligi)
	}
	if simdi, err := os.Getwd(); err != nil || simdi != defter {
		t.Fatalf("Bağlı defter açılmadı • %q %v", simdi, err)
	}

	eskiKok, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	eski := filepath.Join(eskiKok, "eski")
	if err := os.MkdirAll(filepath.Join(eski, "docs"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(eski, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(eski, hafizaYolu), []byte("eski defter"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(filepath.Join(eski, "docs")); err != nil {
		t.Fatal(err)
	}
	if bulunan, err := projeBul(""); err != nil || bulunan != eski {
		t.Fatalf("Eski HAFIZA.md geriye dönük bulunmadı • %q %v", bulunan, err)
	}
}

func TestPanoImzasi(t *testing.T) {
	m, err := oku("../" + haritaYolu)
	if err != nil {
		t.Fatal(err)
	}
	for _, alan := range []string{"veri", "performansVeri"} {
		a, b, err := veriAlani(m, alan)
		if err != nil {
			t.Fatal(err)
		}
		m = a + b
	}
	if iz(m) != panoImzasi {
		t.Fatal("METRO.html değişti. Ekranı kontrol et ve bağlantı şablonunu güncelle.")
	}
}

func TestBirakYerKapsami(t *testing.T) {
	satir, err := birakSatiri(strings.NewReader(`{"ajan":"A","yapilan":"tamir","kalan":"k","yer":"siper"}`))
	if err != nil || !strings.Contains(satir, "tamir [yalnız siper; dışında ne değişti, bak] | k") {
		t.Fatal(satir, err)
	}
	if _, err := birakSatiri(strings.NewReader(`{"ajan":"A","yapilan":"tamir","yer":"siper"}`)); err == nil {
		t.Fatal("kalan olmadan kabul edildi")
	}
}

func TestDevirDurumuAyriYazilir(t *testing.T) {
	satir, err := birakSatiri(strings.NewReader(`{"ajan":"A","yapilan":"plan","kalan":"k","karar":"fişe kuruş"}`))
	if err != nil {
		t.Fatal(err)
	}
	notu := strings.Join(durumSatirlari(satir), "\n")
	if !strings.Contains(notu, "Karar verildi, yapılmadı → fişe kuruş") || !strings.Contains(notu, "kanıtı yok") {
		t.Fatal(notu)
	}
	if notu = strings.Join(durumSatirlari("iş [denendi: test 3/3]"), "\n"); notu != "Son iş → iş\nDenendi → test 3/3" {
		t.Fatal(notu)
	}
	if _, err := birakSatiri(strings.NewReader(`{"ajan":"A","yapilan":"p","kalan":"k","kanit":"a]b"}`)); err == nil {
		t.Fatal("ayraçlı kanıt kabul edildi")
	}
}

func TestOtekiDerslerTamMetinle(t *testing.T) {
	f := defter{liste: []ders{{No: "D-001", Kural: "K.", Kontrol: "Bak.", Kapsam: "her zaman"}}}
	if s := f.digerleri("iş", "", nil); !strings.Contains(s, "D-001 K. Bak.") {
		t.Fatal(s)
	}
}

func TestKisaNotIlgisizKarariTasimaz(t *testing.T) {
	d := ders{No: "D-002", Kural: "K.", Kapsam: "her zaman", Karar: &karar{Secim: "Dokunma alanını birleştir.", Durum: "aynı"}}
	not := func(is_ string) string {
		r := rapor{devir: is{Kalan: is_, Dersler: []ders{d}}}
		return r.kisaIcerik()
	}
	if s := not("Sunucu neden yavaş"); strings.Contains(s, "birleştir") {
		t.Fatal(s)
	}
	if s := not("Dokunmayı dene"); !strings.Contains(s, "birleştir") {
		t.Fatal("ilgili karar düştü:", s)
	}
	d.Karar.Durum = "değişti"
	if s := not("Sunucu neden yavaş"); !strings.Contains(s, "yeniden incele") {
		t.Fatal("değişen karar uyarısı kayboldu:", s)
	}
}

func TestKanitsizDuzeltmeUyarilir(t *testing.T) {
	for satir, uyari := range map[string]bool{
		"- 2026-01-01 | A | Hata düzeltildi | k":                     true,
		"- 2026-01-01 | A | Hata düzeltildi [denendi: test 3/3] | k": false,
		"- 2026-01-01 | A | Plan çıkarıldı | k":                      false,
	} {
		if (kanitsizDuzeltme(satir) != "") != uyari {
			t.Error(satir)
		}
	}
}
