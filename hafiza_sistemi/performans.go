package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Bütün notları aynı birimle say. Sayaç başarısızsa sonucu kısmen kullanma.
func boyutlar(metinler ...string) (string, []int) {
	paket := os.Getenv("MNEMOSYNE_TOKENIZER")
	if filepath.IsAbs(paket) && filepath.Base(paket) == "js-tiktoken" {
		if n := tokenSay(paket, metinler); n != nil {
			return "token", n
		}
	}
	n := make([]int, len(metinler))
	for i, m := range metinler {
		n[i] = utf8.RuneCountInString(m)
	}
	return "karakter", n
}

func tokenSay(paket string, metinler []string) []int {
	veri, _ := json.Marshal(metinler)
	ctx, iptal := context.WithTimeout(context.Background(), 10*time.Second)
	defer iptal()
	// Depodaki node_modules veya NODE_OPTIONS içinden kod yükleme.
	js := `const enc=require(process.cwd()).getEncoding('o200k_base');
 const texts=JSON.parse(require('node:fs').readFileSync(0,'utf8'));
 console.log(JSON.stringify(texts.map(t=>enc.encode(t,[],[]).length)));`
	cmd := exec.CommandContext(ctx, "node", "-e", js)
	cmd.Dir = paket
	cmd.Env = []string{}
	cmd.Stdin = bytes.NewReader(veri)
	b, err := cmd.Output()
	var n []int
	if err != nil || json.Unmarshal(b, &n) != nil || len(n) != len(metinler) {
		return nil
	}
	for i, sayi := range n {
		// o200k_base'de her token en az bir baytı temsil eder.
		if sayi < 0 || sayi > len(metinler[i]) || sayi == 0 && metinler[i] != "" {
			return nil
		}
	}
	return n
}

type hizDenemesi struct {
	alan, beklenen string
	calistir       func() (string, error)
}

func hizOlc(yollar [3]hizDenemesi) (veri, error) {
	// Her yöntem bir kez ilk, bir kez ortada, bir kez son çalışsın.
	const tur = 3
	var sureler [3][tur]time.Duration
	for i := range tur {
		for j := range yollar {
			k := (i + j) % len(yollar)
			yol := yollar[k]
			basla := time.Now()
			metin, err := yol.calistir()
			sureler[k][i] = time.Since(basla)
			if err != nil {
				return nil, err
			}
			if metin != yol.beklenen {
				return nil, errors.New("Ölçüm sırasında çıktı değişti. Yeniden dene.")
			}
		}
	}
	hiz := veri{"motor": "Go", "tur": tur}
	for i, yol := range yollar {
		slices.Sort(sureler[i][:])
		ms := float64(sureler[i][tur/2]) / float64(time.Millisecond)
		hiz[yol.alan] = math.Round(ms*100) / 100
	}
	return hiz, nil
}

// Denemede yalnızca raporun kopyası değişir. Karar, istisna ve ölçümler korunur.
func tekrarSurumu(r rapor, kisa string) (string, error) {
	metin := r.kisaIcerik()
	surum := iz(metin)
	if kisa != metin+"\nSürüm "+surum {
		return "", errors.New("Kısa not veya sürümü eşleşmedi.")
	}
	r.devir.Kalan += " (örnek)"
	yeni := r.kisaNot(surum)
	if yeni == kisa || yeni != r.kisaNot("") || !strings.Contains(yeni, r.devir.Kalan) {
		return "", errors.New("Yeni iş sürüm kontrolünde atlandı.")
	}
	return surum, nil
}

func performans(alt string) (veri, string, error) {
	if !slices.Contains([]string{"", "boyut", "tekrar", "hiz"}, alt) {
		return nil, "", errors.New("Bölüm boyut, tekrar veya hiz olmalı.")
	}
	boyut := alt == "" || alt == "boyut"
	tekrar := alt == "" || alt == "tekrar"
	a := ayar{devir: true, kisa: true, olcum: true}
	normalAyar := ayar{devir: true, olcum: true}
	ornek, err := raporHazirla(a)
	if err != nil {
		return nil, "", err
	}
	kisa := ornek.kisaNot("")
	var normal string
	if alt != "tekrar" {
		normal = ornek.normalNot(normalAyar)
	}
	for _, d := range ornek.devir.Dersler {
		if !strings.Contains(kisa, d.metin(true)) || alt != "tekrar" && !strings.Contains(normal, d.metin(false)) {
			return nil, "", errors.New("İşin kuralı veya istisnası uyuşmuyor.")
		}
	}
	r := veri{}
	var metin strings.Builder
	if boyut || tekrar {
		// Komutun son satır sonu da aktarılan metnin parçası.
		metinler := []string{kisa + "\n"}
		if boyut {
			ozet, err := teslim(ayar{emek: true, json: true})
			if err != nil {
				return nil, "", err
			}
			tek, err := devral(ayar{})
			if err != nil || !strings.HasPrefix(tek, "İş "+ornek.sonIs+"\n") || !strings.Contains(ozet, ornek.sonIs) {
				return nil, "", errors.New("İş değişti. Devir maliyetini tekrar ölç.")
			}
			metinler = append(metinler, normal+"\n", ozet+"\n", tek+"\n")
		}
		if tekrar {
			kontrol := a
			kontrol.surum, err = tekrarSurumu(ornek, kisa)
			if err != nil {
				return nil, "", err
			}
			ayni, err := raporOku(kontrol)
			if err != nil {
				return nil, "", err
			}
			if ayni != "Değişmedi." {
				return nil, "", errors.New("Not değişti veya sürüm eşleşmedi.")
			}
			metinler = append(metinler, ayni+"\n")
		}
		birim, n := boyutlar(metinler...)
		r["birim"] = birim
		if boyut {
			r["boyut"] = veri{"normal": n[1], "kisa": n[0]}
			r["devral"] = veri{"once": n[2] + n[0], "simdi": n[3]}
			fmt.Fprintf(&metin, "Devralma • iki çağrı %d, tek çağrı %d %s.\n", n[2]+n[0], n[3], birim)
			fmt.Fprintf(&metin, "Normal not %d, kısa not %d %s.\n", n[1], n[0], birim)
		}
		if tekrar {
			ayni := n[len(n)-1]
			r["tekrar"] = veri{"kisa": n[0], "ayni": ayni, "yeni_is_geldi": true}
			fmt.Fprintf(&metin, "Değişmeyen notun yanıtı %d %s.\n", ayni, birim)
		}
	}
	if alt == "" || alt == "hiz" {
		hiz, err := hizOlc([3]hizDenemesi{
			{"normal_ms", normal + "\n", func() (string, error) { return komut("", 0, "--devir", "--olcum") }},
			{"kisa_ms", kisa + "\n", func() (string, error) { return komut("", 0, "--kisa", "--olcum") }},
			{"hazir_ms", kisa, func() (string, error) { return raporOku(a) }},
		})
		if err != nil {
			return nil, "", err
		}
		var k tekKopya
		istek := func() (string, error) { return akisNotu([]byte("{}"), &k) }
		beklenen, err := istek()
		if err != nil {
			return nil, "", err
		}
		var sure [3]time.Duration
		for i := range sure {
			basla := time.Now()
			son, err := istek()
			sure[i] = time.Since(basla)
			if err != nil || son != beklenen {
				return nil, "", errors.New("Akışta not değişti. Yeniden ölç.")
			}
		}
		slices.Sort(sure[:])
		hiz["akista_ms"] = math.Round(float64(sure[1])/1e4) / 100
		r["hiz"] = hiz
		fmt.Fprintf(&metin, "Go • Normal komut %.2f ms, kısa komut %.2f ms, açık program %.2f ms.", hiz["normal_ms"], hiz["kisa_ms"], hiz["hazir_ms"])
	} else {
		// Hız denemeleri açılmadığında da sayım sırasında değişmiş çıktıyı reddet.
		if son, err := raporOku(a); err != nil || son != kisa {
			return nil, "", errors.New("Sayım sırasında kısa not değişti. Yeniden dene.")
		}
		if boyut {
			if son, err := raporOku(normalAyar); err != nil || son != normal {
				return nil, "", errors.New("Sayım sırasında normal not değişti. Yeniden dene.")
			}
		}
	}
	return r, strings.TrimSpace(metin.String()), nil
}
