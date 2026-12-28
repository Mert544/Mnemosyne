package main

// Taşınabilir devir paketi: bu programı hiç bilmeyen bir yapay zekâya
// yapıştırılan tek sayfa ve onun doldurup geri verdiği kayıt bloğu.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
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
	var kararlar, tutmayan []string
	// En yeni önde, son 12 kayıttan.
	for i := len(satirlar) - 1; i >= 0 && i >= len(satirlar)-12; i-- {
		p, err := isiAyir(satirlar[i])
		if err != nil {
			continue
		}
		kim := p.Tarih + " " + p.Ajan
		if m := kararIzi.FindStringSubmatch(p.Yapilan); m != nil && len(kararlar) < 8 {
			kararlar = append(kararlar, "- "+m[1]+" (karar, henüz yapılmadı; "+kim+")")
		}
		if m := uygulaIzi.FindStringSubmatch(p.Yapilan); m != nil && len(kararlar) < 8 {
			kararlar = append(kararlar, "- "+m[1]+" ("+uygulandi(p.Yapilan)+"; "+kim+")")
		}
		if m := tutmadiIzi.FindStringSubmatch(p.Yapilan); m != nil && len(tutmayan) < 6 {
			tutmayan = append(tutmayan, "- "+m[1]+" ("+kim+")")
		}
	}
	var b strings.Builder
	b.WriteString(`# Devir paketi

Bu sayfa tek başına yeter; bir program kurman ya da komut bilmen gerekmez. Sen bu projeyi kaldığı yerden sürdüreceksin.
- Aşağıdaki kararları, kullanıcı istemeden değiştirme. "Tutmayan yol"u yeniden deneme.
- Dosyayı göremiyorsan içeriğini tahmin etme, kullanıcıdan iste.
- Denemediğin işe "yaptım" ya da "çalışıyor" deme.
- Buradaki bilgi eski olabilir; dosyayla çelişirse dosyaya güven ve çelişkiyi söyle.

`)
	fmt.Fprintf(&b, "## Sırada\n%s\n\n## En son yapılan (%s, %s)\n%s\n", son.Kalan, son.Tarih, son.Ajan, ekIzi.ReplaceAllString(son.Yapilan, ""))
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
	bolumYaz("Kararlar (yeni önce)", kararlar)
	bolumYaz("Tutmayan yollar", tutmayan)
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
	b.WriteString("\n## İşi bırakırken\nYanıtının en sonuna şu bloğu doldurup ekle. Bilmediğin alanı boş bırak; kişisel bilgi yazma.\n```json\n" +
		`{"ajan":"", "yapilan":"", "kalan":"", "karar":"", "uygulanan":"", "kanit":"", "tutmayan":""}` +
		"\n```\nSınırlar (harf): yapilan ve kalan 240; karar, uygulanan, kanit, tutmayan 80; ajan 40.\n")
	fmt.Fprintf(&b, "Kullanıcıya not: yanıtı bir dosyaya kaydedip `mnemosyne --birak %s --json < cevap.txt` çalıştır (Windows'ta Komut İstemi'nde).\n", isKodu(satirlar[len(satirlar)-1]))
	return b.String(), nil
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
