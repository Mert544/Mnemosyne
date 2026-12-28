package main

import (
	"errors"
	"fmt"
	"html"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type kanitBilgi struct {
	Dosya  string `json:"dosya"`
	Kayit  int    `json:"kayit"`
	Ilk    string `json:"ilk"`
	Son    string `json:"son"`
	Surum  string `json:"surum"`
	Kaynak string `json:"kaynak"`
}

// Kanıt sayfası yalnız toplu sayıları paylaşır. Görev metni, kişisel bilgi
// veya ham ölçüm satırı sayfaya aktarılmaz.
func kanitKomutu(a ayar) (string, int, error) {
	kayitlar, err := veriOku()
	if err != nil {
		return "", 1, err
	}
	olcumMetni, err := oku(olcumYolu)
	if err != nil {
		return "", 1, errors.New("Ölçüm defteri OLCUM.md okunamadı.")
	}
	gruplar, err := olcumOku(olcumMetni)
	if err != nil {
		return "", 1, err
	}
	e, err := emekOku(olcumMetni)
	if err != nil {
		return "", 1, err
	}
	sayfa, bilgi := kanitHTML(kayitlar, gruplar, e)
	durum, err := dersDurumu()
	if err != nil {
		return "", 1, err
	}
	sayfa = strings.Replace(sayfa, "<!--ders-durumu-->\n", durum, 1)
	if err := kanitDosyaYaz(sayfa); err != nil {
		return "", 1, fmt.Errorf("Kanıt sayfası yazılamadı: %w", err)
	}
	if a.json {
		j, err := jsonMetni(bilgi)
		return j, 0, err
	}
	return fmt.Sprintf("Kanıt sayfası hazır • %s, %d iç deneme kaydı, %s.",
		bilgi.Dosya, bilgi.Kayit, kanitTarihAralik(bilgi.Ilk, bilgi.Son)), 0, nil
}

// Eski sayfa, yeni dosya tamamlanmadan bozulmasın.
func kanitDosyaYaz(icerik string) error {
	tmp, err := os.CreateTemp(".", ".kanit-*.tmp")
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
	return renameDene(ad, kanitYolu)
}

func kanitHTML(kayitlar []veriKaydi, gruplar olcumler, e emek) (string, kanitBilgi) {
	ilk, son := kanitTarihSiniri(kayitlar)
	bilgi := kanitBilgi{
		Dosya: kanitYolu, Kayit: len(kayitlar), Ilk: ilk, Son: son,
		Surum: programSurumu, Kaynak: "ic-deneme",
	}
	esc := html.EscapeString
	aralik := kanitTarihAralik(ilk, son)
	surumSayimi := map[string]int{}
	platformSayimi := map[string]int{}
	for _, k := range kayitlar {
		surum, platform := k.Surum, k.Platform
		if surum == "" {
			surum = "bilinmiyor"
		}
		if platform == "" {
			platform = "bilinmiyor"
		}
		surumSayimi[surum]++
		platformSayimi[platform]++
	}
	birimler := kanitGruplari(kayitlar)
	birimAdlari := slices.Sorted(maps.Keys(birimler))

	var b strings.Builder
	b.WriteString(`<!doctype html>
<html lang="tr">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Mnemosyne · Kanıt sayfası</title>
<meta name="description" content="Mnemosyne'nin kendi koşumlarından ölçülen token ve süre sonuçları. İç deneme; bağımsız doğrulama değil.">
<style>` + kanitStil + `</style>
</head>
<body>
<header class="hero icerik">
  <div class="ust">
    <span class="marka"><span class="marka-isaret" aria-hidden="true">M</span> Mnemosyne</span>
    <span class="uyari">İç deneme · bağımsız doğrulama değil</span>
  </div>
  <p class="ust-metin">Kanıt sayfası</p>
  <h1>Aynı iş, daha kısa devir notu.</h1>
  <p class="giris">Kendi koşumlarımızda ölçtüğümüz token ve süre sonuçları. Sayılar <code>hafiza_sistemi/VERI.jsonl</code> ve <code>hafiza_sistemi/OLCUM.md</code> dosyalarından otomatik üretilir.</p>
  <ul class="rozetler" aria-label="Veri seti özeti">
`)
	fmt.Fprintf(&b, `    <li>Sürüm <strong>%s</strong></li>
    <li><strong>%d</strong> iç deneme kaydı</li>
    <li>%s</li>
    <li>Kayıt sürümleri: %s</li>
    <li>Platform: %s</li>
  </ul>
</header>
<main class="icerik">
<!--ders-durumu-->
  <section class="bolum" aria-labelledby="olcum-baslik">
    <div class="bolum-basi">
      <p class="ust-metin">Ölçüm</p>
      <h2 id="olcum-baslik">Medyan sonuçlar</h2>
      <p class="aciklama">Her değer, seçili birimdeki kayıtların medyanıdır. Oranlar bu medyanlardan hesaplanır; tek tek işlerin ortalaması değildir. Örneklem küçüktür.</p>
    </div>
`, esc(programSurumu), len(kayitlar), esc(aralik), kanitSayimYaz(surumSayimi), kanitSayimYaz(platformSayimi))

	for _, birim := range birimAdlari {
		g := birimler[birim]
		med := kanitMedyanlari(g)
		fmt.Fprintf(&b, `    <div class="birim-basi"><h3>%s</h3><span>%d kayıt · medyan</span></div>
    <div class="kart-izgara">
      <article class="kart vurgu">
        <p class="kart-etiket">Kısa not</p>
        <p class="kart-sayi">%s</p>
        <p class="kart-alt">Normal not <b>%s</b></p>
        %s
      </article>
      <article class="kart">
        <p class="kart-etiket">Tek çağrı</p>
        <p class="kart-sayi">%s</p>
        <p class="kart-alt">İki çağrı <b>%s</b></p>
        %s
      </article>
      <article class="kart">
        <p class="kart-etiket">Değişmeyen not</p>
        <p class="kart-sayi">%s</p>
        <p class="kart-alt">Aynı not yeniden sorulunca dönen yanıt.</p>
      </article>
      <article class="kart">
        <p class="kart-etiket">Akışta çağrı</p>
        <p class="kart-sayi">%s</p>
        <p class="kart-alt">Açık program <b>%s</b></p>
      </article>
    </div>
`, esc(birim), len(g),
			kanitKartDeger(med, "boyut.kisa", birim), kanitDeger(med, "boyut.normal", birim), kanitFarkHTML(med, "boyut.kisa", "boyut.normal"),
			kanitKartDeger(med, "devral.simdi", birim), kanitDeger(med, "devral.once", birim), kanitFarkHTML(med, "devral.simdi", "devral.once"),
			kanitKartDeger(med, "tekrar.ayni", birim),
			kanitKartDeger(med, "hiz.akista_ms", "ms"), kanitDeger(med, "hiz.hazir_ms", "ms"))
	}

	b.WriteString(`  </section>

  <section class="bolum" aria-labelledby="veri-baslik">
    <div class="bolum-basi">
      <p class="ust-metin">Veri seti</p>
      <h2 id="veri-baslik">Neyi ölçtük?</h2>
      <p class="aciklama">Kayıtlar gerçek koşumlardan gelir; ancak hepsi iç denemedir. Görev metni veya kişisel bilgi bu sayfaya aktarılmaz.</p>
    </div>
`)
	fmt.Fprintf(&b, `    <div class="veri-izgara">
      <div class="veri-kutu"><span>Toplam kayıt</span><strong>%d</strong><small>hepsi iç deneme</small></div>
      <div class="veri-kutu"><span>Tarih aralığı</span><strong>%s</strong><small>veri setindeki kayıtlar</small></div>
      <div class="veri-kutu"><span>Platformlar</span><strong>%s</strong><small>kayıt sayısıyla</small></div>
      <div class="veri-kutu"><span>Kayıt sürümleri</span><strong>%s</strong><small>kayıt sayısıyla</small></div>
    </div>
`, len(kayitlar), esc(aralik), kanitSayimYaz(platformSayimi), kanitSayimYaz(surumSayimi))

	b.WriteString(`    <div class="tablo-sarmal">
      <table>
        <caption>Not boyutu ve çağrı medyanları</caption>
        <thead>
          <tr>
            <th scope="col">Birim</th>
            <th scope="col" class="sayi">Kayıt</th>
            <th scope="col" class="sayi">Normal not</th>
            <th scope="col" class="sayi">Kısa not</th>
            <th scope="col" class="sayi">Kısa not kazancı</th>
            <th scope="col" class="sayi">İki çağrı</th>
            <th scope="col" class="sayi">Tek çağrı</th>
            <th scope="col" class="sayi">Tek çağrı kazancı</th>
            <th scope="col" class="sayi">Değişmeyen not</th>
          </tr>
        </thead>
        <tbody>
`)
	for _, birim := range birimAdlari {
		g := birimler[birim]
		med := kanitMedyanlari(g)
		fmt.Fprintf(&b, `          <tr>
            <th scope="row">%s</th>
            <td class="sayi">%d</td>
            <td class="sayi">%s</td>
            <td class="sayi">%s</td>
            <td class="sayi">%s</td>
            <td class="sayi">%s</td>
            <td class="sayi">%s</td>
            <td class="sayi">%s</td>
            <td class="sayi">%s</td>
          </tr>
`, esc(birim), len(g),
			kanitHucre(med, "boyut.normal"), kanitHucre(med, "boyut.kisa"), kanitAzalis(med, "boyut.kisa", "boyut.normal"),
			kanitHucre(med, "devral.once"), kanitHucre(med, "devral.simdi"), kanitAzalis(med, "devral.simdi", "devral.once"),
			kanitHucre(med, "tekrar.ayni"))
	}
	b.WriteString(`        </tbody>
      </table>
    </div>
    <div class="tablo-sarmal">
      <table>
        <caption>Yerel süre medyanları (ms)</caption>
        <thead>
          <tr>
            <th scope="col">Birim</th>
            <th scope="col" class="sayi">Kayıt</th>
            <th scope="col" class="sayi">Normal komut</th>
            <th scope="col" class="sayi">Kısa komut</th>
            <th scope="col" class="sayi">Açık program</th>
            <th scope="col" class="sayi">Akışta çağrı</th>
          </tr>
        </thead>
        <tbody>
`)
	for _, birim := range birimAdlari {
		g := birimler[birim]
		med := kanitMedyanlari(g)
		fmt.Fprintf(&b, `          <tr>
            <th scope="row">%s</th>
            <td class="sayi">%d</td>
            <td class="sayi">%s</td>
            <td class="sayi">%s</td>
            <td class="sayi">%s</td>
            <td class="sayi">%s</td>
          </tr>
`, esc(birim), len(g),
			kanitHucre(med, "hiz.normal_ms"), kanitHucre(med, "hiz.kisa_ms"),
			kanitHucre(med, "hiz.hazir_ms"), kanitHucre(med, "hiz.akista_ms"))

	}
	b.WriteString(`        </tbody>
      </table>
    </div>
    <p class="tablo-not">Normal komut yeni süreçte <code>--devir --olcum</code>, kısa komut <code>--kisa --olcum</code>. Açık program, raporun açık programdaki okuma süresi; akışta çağrı, açık akışa gönderilen tek isteğin yanıt süresidir. Model süresi, ağ ve ücret dahil değildir.</p>
  </section>

  <section class="bolum" aria-labelledby="ders-baslik">
    <div class="bolum-basi">
      <p class="ust-metin">Ders gözlemleri</p>
      <h2 id="ders-baslik">Kural gerçek işlerde tuttu mu?</h2>
      <p class="aciklama">Yalnız numaralı gözlemleri sayar. D-006'da gözlem uygun yanıt, ihlal satır sınırı aşımı, yeniden uyarı kullanıcının tekrar uyarmasıdır. Diğer derslerde gözlem iş, ihlal kayıtlı kural ihlalidir. Farklı ajan sütunları yalnız doğrulanmış farklı ajan kayıtlarını sayar; bilinmeyenler dışarıda kalır.</p>
    </div>
`)
	dersler := slices.Sorted(maps.Keys(gruplar))
	if len(dersler) == 0 {
		b.WriteString(`    <p class="bos">Henüz ders gözlemi yok.</p>
`)
	} else {
		b.WriteString(`    <div class="tablo-sarmal">
      <table>
        <caption>Derslere göre gözlem, ihlal ve yeniden uyarı</caption>
        <thead>
          <tr>
            <th scope="col">Ders</th>
            <th scope="col" class="sayi">Gözlem</th>
            <th scope="col" class="sayi">İhlal / sınır aşımı</th>
            <th scope="col" class="sayi">Yeniden uyarı</th>
            <th scope="col" class="sayi">Farklı ajan gözlemi</th>
            <th scope="col" class="sayi">Farklı ajanda ihlal</th>
            <th scope="col" class="sayi">Farklı ajanda uyarı</th>
          </tr>
        </thead>
        <tbody>
`)
		for _, no := range dersler {
			o := gruplar[no]
			sinif := ""
			if no == "D-006" {
				sinif = ` class="vurgu-satir"`
			}
			fmt.Fprintf(&b, `          <tr%s>
            <th scope="row">%s</th>
            <td class="sayi">%d</td>
            <td class="sayi">%d</td>
            <td class="sayi">%d</td>
            <td class="sayi">%d</td>
            <td class="sayi">%d</td>
            <td class="sayi">%d</td>
          </tr>
`, sinif, esc(no), o.Toplam, o.Ihlal, o.Uyari, o.Farkli.Toplam, o.Farkli.Ihlal, o.Farkli.Uyari)
		}
		b.WriteString(`        </tbody>
      </table>
    </div>
`)
	}
	b.WriteString(`  </section>

  <section class="bolum" aria-labelledby="teslim-baslik">
    <div class="bolum-basi">
      <p class="ust-metin">Teslim özeti</p>
      <h2 id="teslim-baslik">İlk kabul ve yeniden açıklama</h2>
      <p class="aciklama">Yalnız <code>OLCUM.md</code> içindeki teslim kayıtlarını sayar. Belirsiz sonuçlar ilk kabul sayılmaz; sessizlik kabul değildir.</p>
    </div>
`)
	fmt.Fprintf(&b, `    <div class="teslim-izgara">
      <div class="teslim-kart"><span>Kayıtlı iş</span><strong>%d</strong></div>
      <div class="teslim-kart"><span>İlk kabul</span><strong>%d</strong></div>
      <div class="teslim-kart belirsiz"><span>Belirsiz</span><strong>%d</strong></div>
      <div class="teslim-kart"><span>Yeniden açıklanan iş</span><strong>%d</strong></div>
      <div class="teslim-kart"><span>Toplam yeniden açıklama</span><strong>%d</strong></div>
    </div>
  </section>

  <section class="sinirlar" aria-labelledby="sinir-baslik">
    <p class="ust-metin">Sınırlar ve dürüstlük notu</p>
    <h2 id="sinir-baslik">Bu sayfa neyi kanıtlamaz?</h2>
    <div class="uyari-kutu">İç deneme — bağımsız doğrulama değil.</div>
    <ul>
      <li><strong>İç deneme:</strong> Kayıtlar kendi koşumlarımızdır; bağımsız şirket, müşteri veya ürün dışı ekip doğrulaması değildir. “Bağımsız doğrulama” etiketi ürün dışı bir ekibe aittir.</li>
      <li><strong>Doğrulama ekibi biziz:</strong> Kullanıcı ve ajanları (Codex, Claude, OpenCode). Kendi aramızdaki gerçek devirler gerçek kanıttır; farklı ajan gözlemleri yalnız doğrulandığında sayılır.</li>
      <li><strong>Küçük örneklem:</strong> Veri setinde %d kayıt var. Genelleme, tasarruf sözü veya garanti çıkarılamaz.</li>
      <li><strong>Yalnız program çıktısı:</strong> Token sayımı ve yerel süre ölçümü program çıktısını kapsar. Model yanıtı, sohbet geçmişi, ek okumalar, ağ ve ücret hesaba katılmaz.</li>
      <li><strong>Oranlar:</strong> Kazanç oranları medyan değerlerden hesaplanır; tek tek işlerin ortalaması değildir.</li>
      <li><strong>Birim ve sayaç:</strong> Token sayımı isteğe bağlı <code>js-tiktoken</code> (<code>o200k_base</code>) ile yapılır; sayaç yoksa birim karakter olur.</li>
      <li><strong>Gizlilik:</strong> Sayfa yalnız toplu sayıları gösterir; görev metni, kişisel bilgi veya ham <code>OLCUM.md</code> satırı içermez.</li>
    </ul>
    <p class="alt-not">Kaynak dosyalar: <code>hafiza_sistemi/VERI.jsonl</code> ve <code>hafiza_sistemi/OLCUM.md</code>. Sayfa <code>./mnemosyne --kanit</code> ile yeniden üretilir.</p>
  </section>
</main>
<footer class="icerik dipnot">
  <p>Mnemosyne %s · İç deneme verisi · Bağımsız doğrulama değil.</p>
</footer>
</body>
</html>
`, e.Toplam, e.Kabul, e.Belirsiz, e.Tekrar, e.Aciklama, len(kayitlar), esc(programSurumu))
	return b.String(), bilgi
}

func kanitGruplari(kayitlar []veriKaydi) map[string][]veriKaydi {
	gruplar := map[string][]veriKaydi{}
	for _, k := range kayitlar {
		birim, _ := k.Olcum["birim"].(string)
		if birim == "" {
			birim = "bilinmiyor"
		}
		gruplar[birim] = append(gruplar[birim], k)
	}
	return gruplar
}

func kanitMedyanlari(kayitlar []veriKaydi) map[string]float64 {
	medyanlar := map[string]float64{}
	for _, alan := range veriAlanlari {
		var degerler []float64
		for _, k := range kayitlar {
			if f, ok := sayiAl(k.Olcum, strings.Split(alan, ".")...); ok {
				degerler = append(degerler, f)
			}
		}
		if len(degerler) > 0 {
			medyanlar[alan] = math.Round(medyan(degerler)*100) / 100
		}
	}
	return medyanlar
}

func kanitTarihSiniri(kayitlar []veriKaydi) (string, string) {
	if len(kayitlar) == 0 {
		return "", ""
	}
	ilk, son, err := veriTarihAraligi(kayitlar)
	if err != nil {
		return kayitlar[0].Tarih, kayitlar[0].Tarih
	}
	return ilk, son
}

var kanitAylar = [...]string{"Ocak", "Şubat", "Mart", "Nisan", "Mayıs", "Haziran", "Temmuz", "Ağustos", "Eylül", "Ekim", "Kasım", "Aralık"}

func kanitTarih(s string) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return fmt.Sprintf("%d %s %d", t.Day(), kanitAylar[t.Month()-1], t.Year())
}

func kanitTarihAralik(ilk, son string) string {
	a, b := kanitTarih(ilk), kanitTarih(son)
	if a == b {
		return a
	}
	return a + " – " + b
}

func kanitSayi(f float64) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "—"
	}
	f = math.Round(f*100) / 100
	if math.Abs(f-math.Round(f)) < 0.005 {
		return strconv.FormatFloat(math.Round(f), 'f', 0, 64)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func kanitYuzde(parca, tam float64) (string, bool) {
	if tam <= 0 || parca < 0 {
		return "", false
	}
	fark := (1 - parca/tam) * 100
	if math.Abs(fark) < 0.5 {
		return "fark yok", true
	}
	if fark > 0 {
		return fmt.Sprintf("≈ %%%.0f azalma", math.Round(fark)), true
	}
	return fmt.Sprintf("≈ %%%.0f artış", math.Round(-fark)), true
}

func kanitKartDeger(med map[string]float64, alan, birim string) string {
	v, ok := med[alan]
	if !ok {
		return "—"
	}
	if birim == "" {
		return kanitSayi(v)
	}
	return kanitSayi(v) + ` <span class="birim">` + html.EscapeString(birim) + `</span>`
}

func kanitDeger(med map[string]float64, alan, birim string) string {
	v, ok := med[alan]
	if !ok {
		return "—"
	}
	if birim == "" {
		return kanitSayi(v)
	}
	return kanitSayi(v) + " " + html.EscapeString(birim)
}

func kanitHucre(med map[string]float64, alan string) string {
	if v, ok := med[alan]; ok {
		return kanitSayi(v)
	}
	return "—"
}

func kanitAzalis(med map[string]float64, parca, tam string) string {
	p, ok1 := med[parca]
	t, ok2 := med[tam]
	if !ok1 || !ok2 {
		return "—"
	}
	s, ok := kanitYuzde(p, t)
	if !ok {
		return "—"
	}
	return s
}

func kanitFarkHTML(med map[string]float64, parca, tam string) string {
	s := kanitAzalis(med, parca, tam)
	if s == "—" {
		return ""
	}
	return `<p class="fark">` + html.EscapeString(s) + `</p>`
}

func kanitSayimYaz(m map[string]int) string {
	parcalar := make([]string, 0, len(m))
	for _, ad := range slices.Sorted(maps.Keys(m)) {
		parcalar = append(parcalar, fmt.Sprintf("%s (%d)", html.EscapeString(ad), m[ad]))
	}
	return strings.Join(parcalar, " · ")
}

const kanitStil = `
:root {
  --zemin: #f3efe4;
  --kagit: #fffdf8;
  --murekkep: #15231f;
  --ikincil: #58655f;
  --cizgi: #dcd4c4;
  --yesil: #0b5d4b;
  --yesil-koyu: #084536;
  --yesil-acik: #e3f2ea;
  --amber: #6e4300;
  --amber-zemin: #fff0d0;
  --amber-cizgi: #ecc987;
  --golge: 0 16px 40px rgba(21, 35, 31, .08);
  --radius: 18px;
}
* { box-sizing: border-box; }
html {
  background: var(--zemin);
  color: var(--murekkep);
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
  line-height: 1.55;
  -webkit-font-smoothing: antialiased;
}
body {
  margin: 0;
  min-height: 100vh;
  background:
    radial-gradient(circle at 92% 0%, rgba(11, 93, 75, .14), transparent 28rem),
    linear-gradient(180deg, #f8f5ed 0, var(--zemin) 24rem);
}
.icerik { width: min(1120px, 100%); margin: 0 auto; padding-left: 24px; padding-right: 24px; }
.hero { padding-top: 32px; padding-bottom: 12px; }
.ust { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 42px; }
.marka { display: inline-flex; align-items: center; gap: 10px; color: var(--yesil-koyu); font-size: .82rem; font-weight: 850; letter-spacing: .13em; text-transform: uppercase; }
.marka-isaret { display: inline-grid; place-items: center; width: 30px; height: 30px; border-radius: 9px; background: var(--yesil); color: #fff; font-size: 1rem; letter-spacing: 0; }
.uyari { display: inline-flex; align-items: center; gap: 8px; padding: 8px 12px; border: 1px solid var(--amber-cizgi); border-radius: 999px; background: var(--amber-zemin); color: var(--amber); font-size: .76rem; font-weight: 850; letter-spacing: .04em; text-transform: uppercase; }
.uyari::before { content: ""; width: 8px; height: 8px; border-radius: 50%; background: currentColor; }
.ust-metin { margin: 0 0 6px; color: var(--yesil); font-size: .74rem; font-weight: 850; letter-spacing: .14em; text-transform: uppercase; }
h1 { max-width: 860px; margin: 0 0 18px; font-size: clamp(2.25rem, 6vw, 4.45rem); font-weight: 850; line-height: 1.02; letter-spacing: -.05em; }
.giris { max-width: 730px; margin: 0 0 24px; color: var(--ikincil); font-size: clamp(1.02rem, 1.8vw, 1.2rem); }
.giris code, .tablo-not code, .aciklama code, .sinirlar code { padding: 2px 6px; border-radius: 6px; background: rgba(11, 93, 75, .08); color: var(--yesil-koyu); font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: .86em; }
.rozetler { display: flex; flex-wrap: wrap; gap: 8px; margin: 0; padding: 0; list-style: none; }
.rozetler li { padding: 7px 12px; border: 1px solid var(--cizgi); border-radius: 999px; background: rgba(255, 253, 248, .74); color: #37453f; font-size: .84rem; }
.rozetler strong { color: var(--murekkep); }
main { padding-bottom: 8px; }
.bolum { margin-top: 38px; }
.bolum-basi { margin-bottom: 16px; }
h2 { margin: 0 0 8px; font-size: clamp(1.55rem, 3vw, 2.15rem); font-weight: 850; line-height: 1.15; letter-spacing: -.03em; }
h3 { margin: 0; font-size: 1.05rem; }
.aciklama { max-width: 820px; margin: 0; color: var(--ikincil); font-size: .97rem; }
.birim-basi { display: flex; align-items: baseline; gap: 10px; margin: 22px 0 10px; }
.birim-basi span { color: var(--ikincil); font-size: .86rem; }
.kart-izgara { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 14px; }
.kart { position: relative; overflow: hidden; padding: 20px; border: 1px solid var(--cizgi); border-radius: var(--radius); background: var(--kagit); box-shadow: 0 2px 0 rgba(21, 35, 31, .03); }
.kart.vurgu { border-color: transparent; background: linear-gradient(145deg, #0d604d, var(--yesil-koyu)); color: #fff; box-shadow: var(--golge); }
.kart-etiket { margin: 0 0 16px; color: var(--ikincil); font-size: .71rem; font-weight: 850; letter-spacing: .1em; text-transform: uppercase; }
.kart.vurgu .kart-etiket { color: rgba(255, 255, 255, .74); }
.kart-sayi { margin: 0; font-size: clamp(2rem, 3.5vw, 2.85rem); font-weight: 850; line-height: 1.02; letter-spacing: -.04em; font-variant-numeric: tabular-nums; }
.kart-sayi .birim { font-size: .38em; font-weight: 650; letter-spacing: 0; opacity: .78; }
.kart-alt { margin: 12px 0 0; color: var(--ikincil); font-size: .89rem; }
.kart.vurgu .kart-alt { color: rgba(255, 255, 255, .78); }
.kart-alt b { color: inherit; font-weight: 750; }
.kart.vurgu .kart-alt b { color: #fff; }
.fark { display: inline-flex; margin: 14px 0 0; padding: 5px 10px; border-radius: 999px; background: var(--yesil-acik); color: var(--yesil-koyu); font-size: .8rem; font-weight: 850; }
.kart.vurgu .fark { background: rgba(255, 255, 255, .16); color: #fff; }
.veri-izgara { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; }
.veri-kutu { padding: 14px 16px; border: 1px solid var(--cizgi); border-radius: 14px; background: rgba(255, 253, 248, .68); }
.veri-kutu span { display: block; color: var(--ikincil); font-size: .72rem; font-weight: 800; letter-spacing: .08em; text-transform: uppercase; }
.veri-kutu strong { display: block; margin-top: 4px; font-size: 1rem; line-height: 1.35; overflow-wrap: anywhere; }
.veri-kutu small { display: block; margin-top: 3px; color: var(--ikincil); font-size: .78rem; }
.tablo-sarmal { margin-top: 14px; overflow-x: auto; border: 1px solid var(--cizgi); border-radius: var(--radius); background: var(--kagit); box-shadow: 0 2px 0 rgba(21, 35, 31, .03); }
table { width: 100%; border-collapse: collapse; font-size: .9rem; font-variant-numeric: tabular-nums; }
caption { padding: 16px 18px 0; color: var(--murekkep); font-weight: 800; text-align: left; }
th, td { padding: 12px 14px; text-align: left; vertical-align: top; }
thead th { background: #f7f3e9; color: var(--ikincil); font-size: .7rem; font-weight: 800; letter-spacing: .06em; text-transform: uppercase; white-space: nowrap; }
tbody th, tbody td { border-top: 1px solid #ebe5d8; white-space: nowrap; }
tbody th { font-weight: 750; }
tbody tr.vurgu-satir { background: rgba(227, 242, 234, .62); }
th.sayi, td.sayi { text-align: right; }
.tablo-not { margin: 10px 2px 0; color: var(--ikincil); font-size: .82rem; }
.bos { color: var(--ikincil); }
.teslim-izgara { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 12px; }
.teslim-kart { padding: 16px; border: 1px solid var(--cizgi); border-radius: 15px; background: var(--kagit); }
.teslim-kart span { display: block; color: var(--ikincil); font-size: .75rem; font-weight: 750; }
.teslim-kart strong { display: block; margin-top: 5px; font-size: 2rem; font-weight: 850; line-height: 1; font-variant-numeric: tabular-nums; }
.teslim-kart.belirsiz strong { color: var(--amber); }
.sinirlar { margin-top: 38px; padding: clamp(22px, 4vw, 34px); border-radius: 22px; background: var(--murekkep); color: #edf2ec; }
.sinirlar .ust-metin { color: #95d4bd; }
.sinirlar h2 { color: #fff; }
.sinirlar code { background: rgba(255, 255, 255, .09); color: #bfe8d8; }
.uyari-kutu { margin: 16px 0 0; padding: 12px 14px; border: 1px solid rgba(236, 201, 135, .45); border-radius: 12px; background: rgba(255, 240, 208, .08); color: #ffe4b3; font-weight: 800; }
.sinirlar ul { display: grid; gap: 9px; margin: 18px 0 0; padding-left: 1.2rem; color: rgba(237, 242, 236, .88); }
.sinirlar li::marker { color: #8ed1b8; }
.sinirlar li strong { color: #fff; }
.alt-not { margin: 18px 0 0; padding-top: 16px; border-top: 1px solid rgba(255, 255, 255, .14); color: rgba(237, 242, 236, .64); font-size: .82rem; }
.dipnot { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 8px; margin-top: 20px; padding-top: 18px; padding-bottom: 36px; border-top: 1px solid var(--cizgi); color: var(--ikincil); font-size: .82rem; }
.dipnot p { margin: 0; }
@media (max-width: 980px) {
  .kart-izgara, .veri-izgara { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .teslim-izgara { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
@media (max-width: 560px) {
  .icerik { padding-left: 18px; padding-right: 18px; }
  .hero { padding-top: 24px; }
  .ust { margin-bottom: 32px; }
  .kart-izgara, .veri-izgara { grid-template-columns: 1fr; }
  .teslim-izgara { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .kart { padding: 18px; }
}
@media print {
  body { background: #fff; }
  .kart, .tablo-sarmal, .teslim-kart, .veri-kutu { box-shadow: none; }
  .sinirlar { -webkit-print-color-adjust: exact; print-color-adjust: exact; }
}
`

// dersDurumu her etkin ders için alıştırma sonucunu tek bakışta gösterir.
// Yalnız ders kodu ve kuralı yazılır; kaynak ve alıntı yazılmaz.
func dersDurumu() (string, error) {
	f, err := defterOku()
	if err != nil {
		return "", nil // defter yoksa bölüm de yok
	}
	asilar, err := jsonSatirlari[asi](asiYolu)
	if err != nil {
		return "", err
	}
	sonuclar, err := jsonSatirlari[asiSonucu](asiSonucYolu)
	if err != nil {
		return "", err
	}
	ozet := map[string]asiOzeti{}
	for _, o := range asiOzetle(asilar, sonuclar) {
		ozet[o.Ders] = o
	}
	sira := []string{"İşe yarıyor", "Notla tutmuyor", "Model zaten biliyor", "Bilinmiyor"}
	say := map[string]int{}
	var satirlar strings.Builder
	for _, d := range f.liste {
		o, var_ := ozet[d.No]
		durum, olcum := sira[3], "alıştırma yok"
		if var_ {
			olcum = fmt.Sprintf("notsuz %d/%d, notlu %d/%d", o.Notsuz[0], o.Notsuz[1], o.Notlu[0], o.Notlu[1])
			if o.Notsuz[1]+o.Notlu[1] == 0 {
				olcum = "temiz koşu yok"
			}
			switch {
			case strings.HasPrefix(o.Hukum, "not fark"):
				durum = sira[0]
			case strings.HasPrefix(o.Hukum, "notla tutmuyor"):
				durum = sira[1]
			case strings.HasPrefix(o.Hukum, "not olmadan"):
				durum = sira[2]
			}
		}
		say[durum]++
		isaret := map[string]string{sira[0]: "✅", sira[1]: "❌", sira[2]: "➖", sira[3]: "❔"}[durum]
		// Telefonda sığsın: iki sütun, kod ve sayılar küçük satırda.
		fmt.Fprintf(&satirlar, "<tr><th scope=\"row\" style=\"white-space:normal\">%s<br><small>%s</small></th><td style=\"white-space:normal\">%s %s<br><small>%s</small></td></tr>\n",
			html.EscapeString(d.Kural), html.EscapeString(d.No), isaret, durum, olcum)
	}
	var ozetler []string
	for _, ad := range sira {
		ozetler = append(ozetler, fmt.Sprintf("%s: <strong>%d</strong>", ad, say[ad]))
	}
	return `<section class="bolum" aria-labelledby="durum-baslik">
<div class="bolum-basi"><p class="ust-metin">Tek bakış</p><h2 id="durum-baslik">Hangi ders işe yarıyor?</h2>
<p class="aciklama">` + strings.Join(ozetler, " · ") + `. Bunlar küçük, kontrollü iç denemelerdir (kol başına en az 3 koşu). Gerçek işlerin sonucu ayrı tutulur ve bu sayfada henüz yok. Ders kuralları görünür; sayfayı paylaşmadan önce oku.</p></div>
<div class="tablo-sarmal"><table style="min-width:0;width:100%"><thead><tr><th scope="col">Ders</th><th scope="col">Durum</th></tr></thead>
<tbody>
` + satirlar.String() + "</tbody></table></div></section>\n", nil
}
