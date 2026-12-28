package main

import (
	"encoding/json"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEkSecenekleri(t *testing.T) {
	for _, s := range []string{
		"--bekleyen --devral", "--bekleyen --karne", "--bekleyen --kisa", "--bekleyen --birak 0123456789abcdef",
		"--karne --kanit", "--karne --json --olcum", "--devir-karti --devral", "--devir-karti --teslim 0123456789abcdef --ilk-kabul evet --aciklama 0",
	} {
		if _, err := secenekler(strings.Fields(s), io.Discard); err == nil {
			t.Errorf("Geçersiz seçenekler kabul edildi • %s", s)
		}
	}
	for _, s := range []string{"--bekleyen", "--bekleyen --json", "--karne", "--karne --json", "--devir-karti", "--devir-karti --json"} {
		if _, err := secenekler(strings.Fields(s), io.Discard); err != nil {
			t.Errorf("Geçerli seçenekler reddedildi • %s • %v", s, err)
		}
	}
	a, err := secenekler(strings.Fields("--devir-karti --json"), io.Discard)
	if err != nil || !a.devirKarti || !a.json {
		t.Fatalf("Bayraklar okunmadı • %+v %v", a, err)
	}
}

const ekHafizaDersleri = `## Dersler
- [D-001] Denemeden dolu deme. Kontrol: dene.
- [D-003] Alınan kararı yeniden sorma. Kontrol: izin kapsıyorsa ilerle. | denk: 0
- [D-006] en çok 6 satır | tekrar: 0
- [D-008] Silmeden önce sor. Kontrol: listele ve onay al.
- [D-014] Sözü kural yapmadan sınırını belirle. Kontrol: sınırı yaz.
`

func ekDerslerMetni() string {
	return `## D-001 | aktif
kural: Denemeden dolu deme.
kontrol: Dene ve yaz.
kapsam: test işleri.
kaynak: kullanıcı düzeltmesi, 2026-12-27.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-27

## D-003 | aktif
kural: Alınan kararı yeniden sorma.
kontrol: İzin kapsıyorsa ilerle.
kapsam: izinli işler.
kaynak: kullanıcı düzeltmesi, 2026-12-27.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-27

## D-006 | aktif
kural: Türkçe, kısa yaz.
kontrol: en çok 6 satır yaz.
kapsam: sohbet yanıtı.
kaynak: kullanıcı düzeltmesi, 2026-12-27.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-27

## D-008 | aktif
etiket: sil kaldır
kural: Silmeden önce sor.
kontrol: Listele ve onay al.
kapsam: silme işleri.
kaynak: kullanıcı düzeltmesi, 2026-12-27.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-27

## D-014 | aktif
kural: Sözü kural yapmadan sınırını belirle.
kontrol: Sınırı yaz.
kapsam: ders yazarken.
kaynak: kullanıcı düzeltmesi, 2026-12-27.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-27
`
}

func ekYaz(t *testing.T, ad, m string) {
	t.Helper()
	if err := os.WriteFile(ad, []byte(m), 0600); err != nil {
		t.Fatal(err)
	}
}

func ekDefterKur(t *testing.T) defter {
	t.Helper()
	m := ekDerslerMetni()
	ekYaz(t, asil, m)
	f, err := defteriAyir(m)
	if err != nil {
		t.Fatal(err)
	}
	c, err := f.cekirdek()
	if err != nil {
		t.Fatal(err)
	}
	ekYaz(t, cekirdekYolu, c)
	return f
}

func ekHafiza(gunluk ...string) string {
	return ekHafizaDersleri + "## Günlük\n" + strings.Join(gunluk, "\n") + "\n"
}

func ekDosyalar(t *testing.T) map[string]string {
	t.Helper()
	anlik := map[string]string{}
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		anlik[filepath.ToSlash(p)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return anlik
}

func TestBekleyenKomutu(t *testing.T) {
	geciciDefter(t)
	ekDefterKur(t)
	p1 := "- 2026-01-01 | Ajan | Gizli A işi D-006 | D-003 kontrol et."
	p2 := "- 2026-01-02 | Ajan | Gizli B işi D-003 | D-014 ve D-006."
	p3 := "- 2026-01-03 | Ajan | Gizli C işi | Sonraki adım."
	p4 := "- 2026-01-04 | Ajan | Gizli D işi | D-006 ve D-003."
	ekYaz(t, hafizaYolu, ekHafiza(p1, p2, p3, p4))
	ekYaz(t, olcumYolu, "# Ölçüm\n"+
		"- [İş/"+isKodu(p1)+"] ilk kabul bilinmiyor, yeniden açıklama 1.\n"+
		"- [İş/"+isKodu(p2)+"] ilk kabul bilinmiyor, yeniden açıklama 0.\n"+
		"- [İş/"+isKodu(p3)+"] ilk kabul evet, yeniden açıklama 0.\n"+
		"- [İş/"+isKodu(p4)+"] ilk kabul bilinmiyor, yeniden açıklama 2.\n"+
		"- [İş/"+isKodu(p1)+"] ilk kabul hayır, yeniden açıklama 1.\n")
	once := ekDosyalar(t)
	metin, err := bekleyenKomutu(ayar{})
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(once, ekDosyalar(t)) {
		t.Fatal("Bekleyen listesi dosyaları değiştirdi.")
	}
	ilk := "Son iş " + isKodu(p4) + " • 2 bekleyen teslim\n"
	k4 := isKodu(p4) + " • 2026-01-04 • D-006, D-003 • 2 yeniden açıklama"
	k2 := isKodu(p2) + " • 2026-01-02 • D-003, D-014, D-006"
	if !strings.HasPrefix(metin, ilk) || !strings.Contains(metin, k4) || !strings.Contains(metin, k2) ||
		strings.Index(metin, k4) > strings.Index(metin, k2) ||
		strings.Contains(metin, isKodu(p1)) || strings.Contains(metin, isKodu(p3)) ||
		strings.Contains(metin, "Gizli") || !strings.Contains(metin, "--teslim KOD --ilk-kabul evet|hayır --aciklama N") ||
		!strings.Contains(metin, "onun için hayır yaz") {
		t.Errorf("Bekleyen metni hatalı •\n%s", metin)
	}
	js, err := bekleyenKomutu(ayar{json: true})
	if err != nil {
		t.Fatal(err)
	}
	var bilgi bekleyenBilgi
	if err := json.Unmarshal([]byte(js), &bilgi); err != nil {
		t.Fatalf("JSON okunamadı • %v", err)
	}
	if bilgi.SonIs != isKodu(p4) || bilgi.Toplam != 2 || len(bilgi.Bekleyen) != 2 ||
		bilgi.Bekleyen[0].Kod != isKodu(p4) || bilgi.Bekleyen[0].Aciklama != 2 ||
		!maps.Equal(slicesSet(bilgi.Bekleyen[0].Dersler), slicesSet([]string{"D-006", "D-003"})) ||
		bilgi.Bekleyen[1].Kod != isKodu(p2) || bilgi.Bekleyen[1].Aciklama != 0 ||
		!maps.Equal(slicesSet(bilgi.Bekleyen[1].Dersler), slicesSet([]string{"D-003", "D-014", "D-006"})) ||
		strings.Contains(js, "Gizli") || strings.Contains(js, "ilerle") {
		t.Errorf("Bekleyen JSON hatalı • %s", js)
	}
	// Sonuç evet/hayır olunca listeden çıkar; hiç bekleyen yoksa boş liste döner.
	ekYaz(t, olcumYolu, "# Ölçüm\n- [İş/"+isKodu(p4)+"] ilk kabul evet, yeniden açıklama 0.\n")
	if s, err := bekleyenKomutu(ayar{}); err != nil || !strings.HasSuffix(s, "Bekleyen teslim yok.") || strings.Contains(s, "Gizli") {
		t.Errorf("Boş liste metni hatalı • %q %v", s, err)
	}
	js, err = bekleyenKomutu(ayar{json: true})
	if err != nil || !strings.Contains(js, `"toplam":0`) || !strings.Contains(js, `"bekleyen":[]`) || strings.Contains(js, "Gizli") {
		t.Errorf("Boş liste JSON hatalı • %s %v", js, err)
	}
}

func TestBekleyenIpucuKosullu(t *testing.T) {
	sifir := bekleyenMetni(bekleyenBilgi{SonIs: "aaa", Toplam: 1, Bekleyen: []bekleyenKaydi{{Kod: "aaa", Tarih: "2026-01-01", Aciklama: 0}}})
	if strings.Contains(sifir, "onun için hayır yaz") {
		t.Errorf("Açıklamasız işte hayır uyarısı gereksiz • %s", sifir)
	}
	if !strings.Contains(sifir, "evet yalnız N=0 ile") {
		t.Errorf("evet kuralı belirtilmedi • %s", sifir)
	}
	iki := bekleyenMetni(bekleyenBilgi{SonIs: "bbb", Toplam: 1, Bekleyen: []bekleyenKaydi{{Kod: "bbb", Tarih: "2026-01-01", Aciklama: 2}}})
	if !strings.Contains(iki, "onun için hayır yaz") {
		t.Errorf("Açıklamalı işte hayır uyarısı yok • %s", iki)
	}
}

func slicesSet(s []string) map[string]bool {
	m := map[string]bool{}
	for _, v := range s {
		m[v] = true
	}
	return m
}

func TestBekleyenHatalari(t *testing.T) {
	geciciDefter(t)
	ekDefterKur(t)
	satir := "- 2026-01-01 | Ajan | Gizli iş | D-006."
	ekYaz(t, hafizaYolu, ekHafiza(satir))
	ekYaz(t, olcumYolu, "- [İş/"+isKodu(satir)+"] ilk kabul bilinmiyor, yeniden açıklama 0.\n")
	if _, err := bekleyenKomutu(ayar{}); err != nil {
		t.Fatal(err)
	}
	ekYaz(t, olcumYolu, "# Ölçüm\n- [İş/ffffffffffffffff] ilk kabul bilinmiyor, yeniden açıklama 0.\n")
	if _, err := bekleyenKomutu(ayar{}); err == nil || strings.Contains(err.Error(), "Gizli") {
		t.Fatalf("Günlüksüz teslim kabul edildi • %v", err)
	}
	ekYaz(t, olcumYolu, "- [İş/"+isKodu(satir)+"] ilk kabul evet, yeniden açıklama 0.\n- [İş/"+isKodu(satir)+"] ilk kabul bilinmiyor, yeniden açıklama 0.\n")
	if _, err := bekleyenKomutu(ayar{}); err == nil {
		t.Fatal("Çelişkili teslim kabul edildi.")
	}
	ekYaz(t, olcumYolu, "# Ölçüm\n- [İş/bozuk] ilk kabul bilinmiyor, yeniden açıklama 0.\n")
	if _, err := bekleyenKomutu(ayar{}); err == nil || strings.Contains(err.Error(), "Gizli") {
		t.Fatal("Bozuk teslim satırı kabul edildi.")
	}
	if err := os.Remove(olcumYolu); err != nil {
		t.Fatal(err)
	}
	if _, err := bekleyenKomutu(ayar{}); err == nil || !strings.Contains(err.Error(), "OLCUM.md") {
		t.Fatal("Eksik OLCUM.md atlandı.")
	}
}

func TestKarneKomutu(t *testing.T) {
	geciciDefter(t)
	ekDefterKur(t)
	ekYaz(t, olcumYolu, `# Ölçüm
Gizli yorum: müşteri adı burada.
- [D-001/1] ihlal yok, yeniden uyarı var, ajan aynı.
- [D-003/1] ihlal yok, yeniden uyarı yok, ajan aynı.
- [D-003/2] ihlal yok, yeniden uyarı yok, ajan farklı.
- [D-006/1] 5 dolu satır, sınır 6, yeniden uyarı yok, ajan aynı.
- [D-006/2] 7 dolu satır, sınır 6, yeniden uyarı yok, ajan farklı.
- [D-006/3] 5 dolu satır, sınır 6, yeniden uyarı var, ajan aynı.
- [D-014/1] ihlal var, yeniden uyarı yok, ajan aynı.
`)
	once := ekDosyalar(t)
	metin, err := karneKomutu(ayar{})
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(once, ekDosyalar(t)) {
		t.Fatal("Karne dosyaları değiştirdi.")
	}
	for _, aranan := range []string{
		"Ders karnesi • 5 etkin ders: 7 gözlem, 2 ihlal, 2 yeniden uyarı, farklı ajan 2 (1 ihlal, 0 uyarı).",
		"D-001 • 1 gözlem, 0 ihlal, 1 yeniden uyarı, farklı ajan 0 (0 ihlal, 0 uyarı) • Yeniden uyarı var; kullanıcı aynı konuyu yeniden söylemiş.",
		"D-003 • 2 gözlem, 0 ihlal, 0 yeniden uyarı, farklı ajan 1 (0 ihlal, 0 uyarı) • Temiz; gözlenen işlerde kural tutmuş.",
		"D-006 • 3 gözlem, 1 ihlal, 1 yeniden uyarı, farklı ajan 1 (1 ihlal, 0 uyarı) • İhlal ve yeniden uyarı var; kural aşılmış, kullanıcı yeniden söylemiş.",
		"D-014 • 1 gözlem, 1 ihlal, 0 yeniden uyarı, farklı ajan 0 (0 ihlal, 0 uyarı) • İhlal var; gözlenen işlerde kural aşılmış.",
		"Gözlem yok (1): D-008",
		"Not: Az sayıda gözlemden genelleme çıkarılmaz; bu iç ölçümdür, bağımsız doğrulama değildir.",
	} {
		if !strings.Contains(metin, aranan) {
			t.Errorf("Karnede eksik • %s", aranan)
		}
	}
	if strings.Contains(metin, "Gizli") || strings.Contains(metin, "müşteri adı") || strings.Contains(metin, "D-008 •") {
		t.Errorf("Karneye metin veya gözlemsiz satır sızdı •\n%s", metin)
	}
	js, err := karneKomutu(ayar{json: true})
	if err != nil {
		t.Fatal(err)
	}
	var bilgi karneBilgi
	if err := json.Unmarshal([]byte(js), &bilgi); err != nil {
		t.Fatalf("JSON okunamadı • %v", err)
	}
	if bilgi.Toplam.Ders != 5 || bilgi.Toplam.Gozlem != 7 || bilgi.Toplam.Ihlal != 2 || bilgi.Toplam.Uyari != 2 ||
		bilgi.Toplam.Gozlemsiz != 1 || bilgi.Toplam.FarkliAjan != (sayac{2, 1, 0}) ||
		bilgi.Not != karneNotu || len(bilgi.Dersler) != 5 || strings.Contains(js, "Gizli") {
		t.Errorf("Karne toplamı hatalı • %+v", bilgi)
	}
	beklenen := map[string]struct {
		gozlem, ihlal, uyari int
		farkli               sayac
		durum                string
	}{
		"D-001": {1, 0, 1, sayac{}, "uyari-var"},
		"D-003": {2, 0, 0, sayac{1, 0, 0}, "temiz"},
		"D-006": {3, 1, 1, sayac{1, 1, 0}, "ihlal-ve-uyari-var"},
		"D-008": {0, 0, 0, sayac{}, "gozlem-yok"},
		"D-014": {1, 1, 0, sayac{}, "ihlal-var"},
	}
	for _, k := range bilgi.Dersler {
		b, ok := beklenen[k.No]
		if !ok || k.Gozlem != b.gozlem || k.Ihlal != b.ihlal || k.Uyari != b.uyari || k.FarkliAjan != b.farkli || k.Durum != b.durum {
			t.Errorf("Ders karneyi hatalı • %+v", k)
		}
	}
	// Hiç gözlem yoksa bütün etkin dersler gözlem yok durumundadır.
	ekYaz(t, olcumYolu, "")
	js, err = karneKomutu(ayar{json: true})
	if err != nil {
		t.Fatal(err)
	}
	bilgi = karneBilgi{}
	if err := json.Unmarshal([]byte(js), &bilgi); err != nil || bilgi.Toplam.Gozlem != 0 || bilgi.Toplam.Gozlemsiz != 5 || len(bilgi.Dersler) != 5 {
		t.Fatalf("Boş karne hatalı • %s %v", js, err)
	}
	for _, k := range bilgi.Dersler {
		if k.Durum != "gozlem-yok" || k.Gozlem != 0 {
			t.Errorf("Boş derste gözlem var • %+v", k)
		}
	}
	if s, err := karneKomutu(ayar{}); err != nil || !strings.Contains(s, "5 etkin ders: 0 gözlem") || !strings.Contains(s, "Gözlem yok (5): D-001, D-003, D-006, D-008, D-014") {
		t.Errorf("Boş karne metni hatalı • %q %v", s, err)
	}
	ekYaz(t, olcumYolu, "- [D-006/2] 5 dolu satır, sınır 6, yeniden uyarı yok, ajan aynı.\n")
	if _, err := karneKomutu(ayar{}); err == nil {
		t.Fatal("Sırası bozuk ölçüm kabul edildi.")
	}
	if err := os.Remove(olcumYolu); err != nil {
		t.Fatal(err)
	}
	if _, err := karneKomutu(ayar{}); err == nil || !strings.Contains(err.Error(), "OLCUM.md") {
		t.Fatal("Eksik OLCUM.md atlandı.")
	}
}

func TestDevirKartiKomutu(t *testing.T) {
	geciciDefter(t)
	ekDefterKur(t)
	const kalan = "D-006 ve D-014 silme işini kontrol et."
	satir := "- 2026-01-04 | Ajan | Gizli müşteri adı tamam. | " + kalan
	ekYaz(t, hafizaYolu, ekHafiza(satir))
	ekYaz(t, olcumYolu, "# Ölçüm\n"+
		"- [D-006/1] 5 dolu satır, sınır 6, yeniden uyarı yok, ajan aynı.\n"+
		"- [D-006/2] 7 dolu satır, sınır 6, yeniden uyarı yok, ajan farklı.\n")
	once := ekDosyalar(t)
	metin, kod, err := calis(ayar{devirKarti: true}, strings.NewReader(""))
	if err != nil || kod != 0 {
		t.Fatalf("Devir kartı üretilemedi • %d %v", kod, err)
	}
	if !maps.Equal(once, ekDosyalar(t)) {
		t.Fatal("Devir kartı dosyaları veya sayaçları değiştirdi.")
	}
	// Ders seçimi devral ile aynı olmalı.
	devralJSON, err := devral(ayar{json: true})
	if err != nil {
		t.Fatal(err)
	}
	var paket struct {
		Dersler []string `json:"dersler"`
	}
	if err := json.Unmarshal([]byte(devralJSON), &paket); err != nil {
		t.Fatal(err)
	}
	if strings.Join(paket.Dersler, ",") != "D-006,D-014,D-008" {
		t.Fatalf("Devir dersleri beklenmedik • %v", paket.Dersler)
	}
	for _, aranan := range []string{
		"Farklı ajan devir kartı • İş " + isKodu(satir),
		"Sırada → " + kalan,
		"D-006 • Sıradaki gözlem 3: ./mnemosyne --kaydet 3 --uyari yok --ajan farklı",
		"Son devirde ihlal veya uyarı vardı. Önce bu dersi kontrol et.",
		"D-014 • Sıradaki gözlem 1: ./mnemosyne --ders D-014 --kaydet 1 --ihlal yok --uyari yok --ajan farklı",
		"D-008 • Sıradaki gözlem 1: ./mnemosyne --ders D-008 --kaydet 1 --ihlal yok --uyari yok --ajan farklı",
		"--ihlal var", "--uyari var", "--sonuc - --json", `"ajan":"farklı"`,
		"Yalnız işi gerçekten farklı bir ajan devraldıysa geçerlidir",
	} {
		if !strings.Contains(metin, aranan) {
			t.Errorf("Devir kartında eksik • %s", aranan)
		}
	}
	if strings.Contains(metin, "Gizli") || strings.Contains(metin, "müşteri adı") {
		t.Errorf("Gizli metin karta sızdı •\n%s", metin)
	}
	kartJSON, kod, err := calis(ayar{devirKarti: true, json: true}, strings.NewReader(""))
	if err != nil || kod != 0 {
		t.Fatalf("Devir kartı JSON üretilemedi • %d %v", kod, err)
	}
	var kart devirKartiBilgi
	if err := json.Unmarshal([]byte(kartJSON), &kart); err != nil {
		t.Fatalf("JSON okunamadı • %v", err)
	}
	if kart.Is != isKodu(satir) || kart.Kalan != kalan || kart.Ajan != "farklı" || kart.Sonuc != "./mnemosyne --sonuc - --json" ||
		kart.Not != kartNotu || len(kart.Dersler) != 3 || strings.Contains(kartJSON, "Gizli") {
		t.Errorf("Kart bilgisi hatalı • %+v", kart)
	}
	beklenen := []kartDersi{
		{No: "D-006", Sonraki: 3, Komut: "./mnemosyne --kaydet 3 --uyari yok --ajan farklı", Incele: true},
		{No: "D-014", Sonraki: 1, Komut: "./mnemosyne --ders D-014 --kaydet 1 --ihlal yok --uyari yok --ajan farklı"},
		{No: "D-008", Sonraki: 1, Komut: "./mnemosyne --ders D-008 --kaydet 1 --ihlal yok --uyari yok --ajan farklı"},
	}
	if len(kart.Dersler) != len(beklenen) {
		t.Fatalf("Kart dersleri hatalı • %+v", kart.Dersler)
	}
	for i := range beklenen {
		if kart.Dersler[i] != beklenen[i] {
			t.Errorf("Kart dersi %d hatalı • %+v", i, kart.Dersler[i])
		}
	}
	if !maps.Equal(once, ekDosyalar(t)) {
		t.Fatal("Kart JSON dosyaları veya sayaçları değiştirdi.")
	}
	// Ders seçilmezse kart yine yalnız okur.
	ekYaz(t, hafizaYolu, ekHafiza("- 2026-01-05 | Ajan | Gizli iş | Yarını planla."))
	metin, kod, err = calis(ayar{devirKarti: true, json: true}, strings.NewReader(""))
	if err != nil || kod != 0 || !strings.Contains(metin, `"dersler":[]`) || strings.Contains(metin, "Gizli") {
		t.Errorf("Derssiz kart hatalı • %d %q %v", kod, metin, err)
	}
	if s, err := devirKartiKomutu(ayar{}); err != nil || !strings.Contains(s, "Ders seçilmedi; bu iş için ölçüm komutu yok.") {
		t.Errorf("Derssiz kart metni hatalı • %q %v", s, err)
	}
	ekYaz(t, cekirdekYolu, "eski")
	if _, err := devirKartiKomutu(ayar{}); err == nil || !strings.Contains(err.Error(), "CEKIRDEK.md") {
		t.Errorf("Eski çekirdek atlandı • %v", err)
	}
}

func TestOtomatikSecenekleri(t *testing.T) {
	for _, args := range [][]string{
		{"--otomatik"},
		{"--bekleyen", "--otomatik"},
		{"--devral", "--otomatik", "--surum", "0123456789abcdef"},
		{"--devral", "--otomatik", "--kisa"},
		{"--devral", "--otomatik", "--ajan"},
		{"--devral", "--otomatik", "--ajan="},
		{"--devral", "--otomatik", "--ajan", "bilinmiyor"},
		{"--devral", "--otomatik", "--ajan", "a|b"},
		{"--devral", "--otomatik", "--ajan", "a\nb"},
		{"--devral", "--otomatik", "--ajan", strings.Repeat("a", 41)},
		{"--devral", "--ajan", "Codex"},
		{"--gorev", "x", "--otomatik"},
	} {
		if _, err := secenekler(args, io.Discard); err == nil {
			t.Errorf("Geçersiz seçenekler kabul edildi • %v", args)
		}
	}
	for _, s := range []string{
		"--devral --otomatik", "--devral --otomatik --json", "--devral --otomatik --ajan Codex",
		"--devral --otomatik --ajan=Codex --json",
	} {
		if _, err := secenekler(strings.Fields(s), io.Discard); err != nil {
			t.Errorf("Geçerli seçenekler reddedildi • %s • %v", s, err)
		}
	}
	a, err := secenekler([]string{"--devral", "--otomatik", "--ajan", "  Codex  "}, io.Discard)
	if err != nil || !a.devral || !a.otomatik || a.ajan != "Codex" {
		t.Fatalf("Otomatik bayraklar okunmadı • %+v %v", a, err)
	}
	a, err = secenekler([]string{"--devral", "--otomatik"}, io.Discard)
	if err != nil || a.ajan != "" {
		t.Fatalf("Ajansız otomatik ajan adı boş olmalı • %+v %v", a, err)
	}
}

func TestOtomatikDevral(t *testing.T) {
	geciciDefter(t)
	ekDefterKur(t)
	p1 := "- 2026-01-01 | Ajan | Gizli A işi D-006 | D-003 kontrol et."
	p2 := "- 2026-01-02 | Başka | Gizli B işi D-003 | D-014 ve D-006 silme işi."
	son := "- 2026-01-04 | Codex | Gizli son iş tamam. | D-006 ve D-008 kontrol et."
	ekYaz(t, hafizaYolu, ekHafiza(p1, p2, son))
	ekYaz(t, olcumYolu, "# Ölçüm\n"+
		"- [İş/"+isKodu(p1)+"] ilk kabul bilinmiyor, yeniden açıklama 0.\n"+
		"- [İş/"+isKodu(p2)+"] ilk kabul bilinmiyor, yeniden açıklama 2.\n"+
		"- [İş/"+isKodu(son)+"] ilk kabul evet, yeniden açıklama 0.\n"+
		"- [D-006/1] 5 dolu satır, sınır 6, yeniden uyarı yok, ajan aynı.\n"+
		"- [D-006/2] 7 dolu satır, sınır 6, yeniden uyarı yok, ajan farklı.\n"+
		"- [D-003/1] ihlal yok, yeniden uyarı yok, ajan farklı.\n")
	once := ekDosyalar(t)

	devralMetin, err := devral(ayar{})
	if err != nil {
		t.Fatal(err)
	}
	bekleyenMetin, err := bekleyenKomutu(ayar{})
	if err != nil {
		t.Fatal(err)
	}
	karneMetin, err := karneKomutu(ayar{})
	if err != nil {
		t.Fatal(err)
	}
	kartMetin, err := devirKartiKomutu(ayar{})
	if err != nil {
		t.Fatal(err)
	}
	beklenen := devralMetin + "\n\n" + bekleyenMetin + "\n\n" + karneMetin

	// Ajan adı verilmezse kart eklenmez; isteyen üç blok tek çıktıda gelir.
	metin, kod, err := calis(ayar{devral: true, otomatik: true}, strings.NewReader(""))
	if err != nil || kod != 0 {
		t.Fatalf("Otomatik devral üretilemedi • %d %v", kod, err)
	}
	if metin != beklenen || strings.Contains(metin, "Farklı ajan devir kartı") || strings.Contains(bekleyenMetin+karneMetin+kartMetin, "Gizli") {
		t.Errorf("Ajansız otomatik metin hatalı •\n%s", metin)
	}
	if !strings.Contains(metin, isKodu(p2)+" • 2026-01-02 • D-003, D-014, D-006 • 2 yeniden açıklama") {
		t.Errorf("Bekleyen satırı eksik •\n%s", metin)
	}
	// Son günlük yazarıyla aynı ad (büyük/küçük harf farkıyla) kart eklemez.
	ayni, kod, err := calis(ayar{devral: true, otomatik: true, ajan: "codex"}, strings.NewReader(""))
	if err != nil || kod != 0 || ayni != beklenen {
		t.Errorf("Aynı ajan kart ekledi • %d %v\n%s", kod, err, ayni)
	}
	// Farklı ajan adı kartı kendiliğinden ekler; yine hiçbir şey yazmaz.
	farkli, kod, err := calis(ayar{devral: true, otomatik: true, ajan: "Claude"}, strings.NewReader(""))
	if err != nil || kod != 0 || farkli != beklenen+"\n\n"+kartMetin {
		t.Errorf("Farklı ajan otomatik metni hatalı • %d %v\n%s", kod, err, farkli)
	}
	if !maps.Equal(once, ekDosyalar(t)) {
		t.Fatal("Otomatik devral dosyaları veya sayaçları değiştirdi.")
	}

	// JSON: iç bloklar tek komutların JSON'uyla aynı; kart yalnız farklı ajanda var.
	js, kod, err := calis(ayar{devral: true, otomatik: true, json: true}, strings.NewReader(""))
	if err != nil || kod != 0 {
		t.Fatalf("Otomatik JSON üretilemedi • %d %v", kod, err)
	}
	var paket struct {
		SonIs      string          `json:"son_is"`
		Surum      string          `json:"surum"`
		Degisti    bool            `json:"degisti"`
		Dersler    []string        `json:"dersler"`
		Not        string          `json:"not"`
		Bekleyen   json.RawMessage `json:"bekleyen"`
		Karne      json.RawMessage `json:"karne"`
		DevirKarti json.RawMessage `json:"devir_karti"`
	}
	if err := json.Unmarshal([]byte(js), &paket); err != nil {
		t.Fatalf("Otomatik JSON okunamadı • %v", err)
	}
	devralJS, err := devral(ayar{json: true})
	if err != nil {
		t.Fatal(err)
	}
	var tek struct {
		SonIs   string   `json:"son_is"`
		Surum   string   `json:"surum"`
		Degisti bool     `json:"degisti"`
		Dersler []string `json:"dersler"`
		Not     string   `json:"not"`
	}
	if err := json.Unmarshal([]byte(devralJS), &tek); err != nil {
		t.Fatal(err)
	}
	bekleyenJS, err := bekleyenKomutu(ayar{json: true})
	if err != nil {
		t.Fatal(err)
	}
	karneJS, err := karneKomutu(ayar{json: true})
	if err != nil {
		t.Fatal(err)
	}
	if paket.SonIs != tek.SonIs || paket.Surum != tek.Surum || !paket.Degisti || paket.Not != tek.Not ||
		!maps.Equal(slicesSet(paket.Dersler), slicesSet(tek.Dersler)) || len(paket.DevirKarti) != 0 ||
		string(paket.Bekleyen) != bekleyenJS || string(paket.Karne) != karneJS || strings.Contains(string(paket.Bekleyen)+string(paket.Karne), "Gizli") {
		t.Errorf("Ajansız otomatik JSON hatalı • %s", js)
	}
	jsFarkli, kod, err := calis(ayar{devral: true, otomatik: true, json: true, ajan: "Claude"}, strings.NewReader(""))
	if err != nil || kod != 0 {
		t.Fatalf("Farklı ajan JSON üretilemedi • %d %v", kod, err)
	}
	var farkliPaket struct {
		DevirKarti json.RawMessage `json:"devir_karti"`
	}
	if err := json.Unmarshal([]byte(jsFarkli), &farkliPaket); err != nil {
		t.Fatal(err)
	}
	kartJS, err := devirKartiKomutu(ayar{json: true})
	if err != nil {
		t.Fatal(err)
	}
	if string(farkliPaket.DevirKarti) != kartJS {
		t.Errorf("Farklı ajan kartı JSON'u tek komutla aynı değil • %s", jsFarkli)
	}
	jsAyni, err := devralOtomatik(ayar{json: true, ajan: "CODEX"})
	if err != nil || strings.Contains(jsAyni, `"devir_karti"`) {
		t.Errorf("Aynı ajanın JSON'unda kart var • %s %v", jsAyni, err)
	}
	if !maps.Equal(once, ekDosyalar(t)) {
		t.Fatal("Otomatik JSON dosyaları veya sayaçları değiştirdi.")
	}

	// Ölçüm defteri bozulursa otomatik akış eksik sonuç vermez.
	ekYaz(t, olcumYolu, "- [D-006/2] 5 dolu satır, sınır 6, yeniden uyarı yok, ajan aynı.\n")
	if _, err := devralOtomatik(ayar{}); err == nil {
		t.Fatal("Bozuk ölçümle otomatik akış kabul edildi.")
	}
}

func TestBeceriOtomatikDevir(t *testing.T) {
	depo, err := os.ReadFile("../.agents/skills/devir-al-birak/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	for ad, m := range map[string]string{"gömülü beceri": projeBecerisi, "depo becerisi": string(depo)} {
		for _, aranan := range []string{"--devral --otomatik --ajan", "--bekleyen", "--karne", "--devir-karti"} {
			if !strings.Contains(m, aranan) {
				t.Errorf("%s otomatik akışı anmıyor • eksik: %s", ad, aranan)
			}
		}
	}
}
