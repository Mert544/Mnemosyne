package main

// Taşınabilir devir paketi: bu programı hiç bilmeyen bir yapay zekâya
// yapıştırılan tek sayfa ve onun doldurup geri verdiği kayıt bloğu.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

// tasimaMetni son kayıtlardan, plan notlarından ve dosya özetlerinden tek sayfa kurar.
func tasimaMetni() (string, error) {
	h, err := oku(hafizaYolu)
	if err != nil {
		return "", err
	}
	satirlar, err := gunluk(h)
	if err != nil || len(satirlar) == 0 {
		return "", errors.New("Devredilecek kayıt yok.")
	}
	son, err := isiAyir(satirlar[len(satirlar)-1])
	if err != nil {
		return "", err
	}
	var kararlar, tutmayan, bitti, eskiler []string
	gorulen := map[string]bool{}
	// Kararlar ve tutmayan yollar Günlük'ün tamamından gelir; yerine yenisi geçen yazılmaz.
	for i := len(satirlar) - 1; i >= 0; i-- {
		p, err := isiAyir(satirlar[i])
		if err != nil {
			continue
		}
		kim := p.Tarih + " " + p.Ajan + eskiImi(p.Tarih, time.Now())
		for _, iz := range []struct {
			re    *regexp.Regexp
			durum string
		}{{kalanIzi, "karar"}, {kararIzi, "karar, henüz yapılmadı"}, {uygulaIzi, uygulandi(p.Yapilan)}} {
			for _, m := range iz.re.FindAllStringSubmatch(p.Yapilan, -1) {
				if len(kararlar) < 200 && !gorulen[m[1]] && !slices.ContainsFunc(eskiler, func(e string) bool { return strings.Contains(m[1], e) }) {
					gorulen[m[1]] = true
					kararlar = append(kararlar, "- "+m[1]+" ("+iz.durum+"; "+kim+")")
				}
			}
		}
		// Yalnız denendiği yazılan iş "bitti" sayılır; yazılı olsa da yinelenmesin diye ayrı durur.
		if denendiIzi.MatchString(p.Yapilan) && len(bitti) < 6 && i >= len(satirlar)-12 {
			bitti = append(bitti, "- "+ekIzi.ReplaceAllString(p.Yapilan, "")+" ("+kim+")")
		}
		if m := tutmadiIzi.FindStringSubmatch(p.Yapilan); m != nil && len(tutmayan) < 10 {
			tutmayan = append(tutmayan, "- "+m[1]+" ("+kim+")")
		}
		for _, m := range gecersiz.FindAllStringSubmatch(p.Yapilan, -1) {
			if len([]rune(m[1])) >= 12 {
				eskiler = append(eskiler, m[1])
			}
		}
	}
	// Yalnız karar yazan satır "en son yapılan iş" yerine geçmesin.
	for i := len(satirlar) - 1; i >= 0; i-- {
		if p, err := isiAyir(satirlar[i]); err == nil && ekIzi.ReplaceAllString(p.Yapilan, "") != "Karar kaydı." {
			p.Kalan = son.Kalan
			son = p
			break
		}
	}
	var b strings.Builder
	b.WriteString(`# Devir paketi

Bu sayfa tek başına yeter; bir program kurman ya da komut bilmen gerekmez. Sen bu projeyi kaldığı yerden sürdüreceksin.
- Aşağıdaki kararları, kullanıcı istemeden değiştirme. "Tutmayan yol"u yeniden deneme.
- Dosyayı göremiyorsan içeriğini tahmin etme, kullanıcıdan iste.
- Denemediğin işe "yaptım" ya da "çalışıyor" deme.
- Buradaki bilgi eski olabilir; dosyayla çelişirse dosyaya güven ve çelişkiyi söyle.
- Kullanıcı hangi dilde yazıyorsa o dilde yanıtla ve kayıt bloğunu o dilde doldur; alan adlarını değiştirme.
  (Answer in the user's language; fill the block in that language but keep the field names.)

`)
	fmt.Fprintf(&b, "## Sırada\n%s\n\n## En son yapılan (%s, %s%s)\n%s\n", son.Kalan, son.Tarih, son.Ajan, eskiImi(son.Tarih, time.Now()), ekIzi.ReplaceAllString(son.Yapilan, ""))
	if m := denendiIzi.FindStringSubmatch(son.Yapilan); m != nil {
		b.WriteString("Nasıl denendi: " + m[1] + "\n")
	} else {
		b.WriteString("Denendiğine kanıt yok; yapılmış sayma.\n")
	}
	if m := yerSiniri.FindStringSubmatch(son.Yapilan); m != nil {
		b.WriteString("Yalnız şurada geçerli: " + m[1] + "\n")
	}
	bolumYaz := func(baslik string, s []string) {
		if len(s) > 0 {
			b.WriteString("\n## " + baslik + "\n" + strings.Join(s, "\n") + "\n")
		}
	}
	if m := serbestIzi.FindStringSubmatch(son.Yapilan); m != nil {
		b.WriteString("Önceki yazanın notu: " + m[1] + "\n")
	}
	bolumYaz("Kararlar (yeni önce)", kararlar)
	bolumYaz("Tutmayan yollar", tutmayan)
	bolumYaz("Bitti, yeniden yapma", bitti)
	if plan, err := bolum(h, "## Plan"); err == nil {
		var s []string
		for _, satir := range strings.Split(plan, "\n") {
			if r := []rune(satir); strings.HasPrefix(satir, "- ") && len(s) < 8 {
				if len(r) > 200 {
					satir = string(r[:200]) + "…"
				}
				s = append(s, satir)
			}
		}
		bolumYaz("Projenin kalıcı notları", s)
	}
	if d := devamNotu(); d != "" {
		b.WriteString("\n## Dosyalar\n" + d + "\n")
	}
	if f, err := defterOku(); err == nil {
		var s []string
		for _, d := range f.liste {
			if len(d.yalniz) == 0 {
				s = append(s, "- "+d.Kural)
			}
		}
		bolumYaz("Kullanıcının kuralları", s[:min(len(s), 12)])
	}
	b.WriteString("\n## İşi bırakırken\nUzun işte her önemli adımdan sonra, en geç yanıtının sonunda şu bloğu doldurup ver; sohbet sınırı dolarsa sona kalmayabilir. Bilmediğin alanı boş bırak; kişisel bilgi yazma.\n```json\n" +
		`{"kod":"` + isKodu(satirlar[len(satirlar)-1]) + `", "ajan":"", "yapilan":"", "kalan":"", "karar":"", "gecersiz":"", "uygulanan":"", "kanit":"", "tutmayan":"", "not":""}` +
		"\n```\n\"karar\" ve \"uygulanan\" alanına nedenini de yaz. Bir karar değiştiyse eskisinin metnini \"gecersiz\" alanına aynen kopyala. \"not\": başka alana sığmayan ama sonrakinin bilmesi gereken şey. \"kod\"u değiştirme.\n" +
		"Sınırlar (harf): yapilan ve kalan 240; karar ve uygulanan 160; kanit ve tutmayan 80; not 400; ajan 40. Köşeli ayraç ve dikey çizgi kullanma.\n")
	b.WriteString("Kullanıcıya not: yanıtı cevap.txt olarak kaydedip `mnemosyne --al cevap.txt` çalıştır ya da defter.html sayfasına yapıştır.\n")
	sayfa, gizlenen := gizle(b.String())
	if gizlenen > 0 {
		sayfa += fmt.Sprintf("UYARI: %d yerde şifre, anahtar ya da e-postaya benzeyen bilgi gizlendi. Göndermeden önce sayfaya yine de göz at.\n", gizlenen)
	}
	return sayfa, nil
}

// eskiImi otuz günden eski kaydı görünür işaretler; sessizce eskiyen not yanlış yönlendiriyor.
func eskiImi(tarih string, simdi time.Time) string {
	t, err := time.ParseInLocation(time.DateOnly, tarih, simdi.Location())
	if err != nil || simdi.Sub(t) <= 30*24*time.Hour {
		return ""
	}
	return ", ESKİ: doğrula"
}

// uygulandi kanıtsız bir "uygulandı" sözünü olduğu gibi aktarmaz.
func uygulandi(yapilan string) string {
	if denendiIzi.MatchString(yapilan) {
		return "uygulandı"
	}
	return "uygulandı deniyor, kanıtı yok"
}

// yapistirilanBlok yapay zekâ yanıtının içindeki son ```json bloğunu ayıklar ve
// boş bırakılan alanları atar. Girdi zaten JSON ise dokunmaz.
func yapistirilanBlok(b []byte) ([]byte, error) {
	m := bytes.TrimSpace(bytes.TrimPrefix(b, []byte("\ufeff")))
	if bytes.HasPrefix(m, []byte("{")) {
		return m, nil
	}
	i := bytes.LastIndex(m, []byte("```json"))
	if i < 0 {
		return nil, errors.New("Yanıtta ```json ile başlayan kayıt bloğu yok.")
	}
	blok, _, kapali := bytes.Cut(m[i+len("```json"):], []byte("```"))
	var alanlar map[string]any
	if !kapali || json.Unmarshal(blok, &alanlar) != nil {
		return nil, errors.New("Kayıt bloğu geçerli JSON değil ya da kapanmamış.")
	}
	delete(alanlar, "kod") // --al kodu ayrıca okur
	for k, v := range alanlar {
		if s, ok := v.(string); ok && strings.TrimSpace(s) == "" {
			delete(alanlar, k)
		}
		if l, ok := v.([]any); ok && len(l) == 0 {
			delete(alanlar, k)
		}
	}
	for _, zorunlu := range []string{"ajan", "yapilan", "kalan"} {
		if !slices.Contains(anahtarlar(alanlar), zorunlu) {
			return nil, fmt.Errorf("Kayıt bloğunda %q alanını doldur.", zorunlu)
		}
	}
	return json.Marshal(alanlar)
}

func anahtarlar(m map[string]any) []string {
	var s []string
	for k := range m {
		s = append(s, k)
	}
	return s
}

var blokKodu = regexp.MustCompile(`"kod"\s*:\s*"([0-9a-f]{16})"`)

// yanitiAl kaydedilen yanıt dosyasını tek komutla Günlük'e işler; kod bloktan okunur.
func yanitiAl(yol string, makine bool) (string, error) {
	f, err := os.Open(yol)
	if err != nil {
		return "", errors.New("Yanıt dosyası açılamadı.")
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 1<<17+1))
	if err != nil || len(b) > 1<<17 {
		return "", errors.New("Yanıt dosyası okunamadı ya da çok büyük.")
	}
	i := bytes.LastIndex(b, []byte("```json"))
	if i < 0 {
		i = 0
	}
	m := blokKodu.FindSubmatch(b[i:])
	if m == nil {
		return "", errors.New("Yanıttaki blokta \"kod\" yok; sayfayı yeniden verip bloğu eksiksiz iste.")
	}
	return birak(string(m[1]), bytes.NewReader(b), makine)
}
