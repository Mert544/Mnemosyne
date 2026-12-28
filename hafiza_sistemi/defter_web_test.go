package main

// defter.html'deki kurallar Go programıyla aynı sonucu vermeli.

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func webCalistir(t *testing.T, govde string, girdi any) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node yok; web sayfası sınanmadı")
	}
	h, err := os.ReadFile("../defter.html")
	if err != nil {
		t.Fatal(err)
	}
	_, js, _ := strings.Cut(string(h), "<script>")
	js, _, _ = strings.Cut(js, "</script>")
	g, _ := json.Marshal(girdi)
	c := exec.Command(node, "-")
	c.Stdin = strings.NewReader(js + "\nconst G=" + string(g) + ";\n" + govde)
	cikti, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, cikti)
	}
	return string(cikti)
}

func TestWebDefteriGoIleAyni(t *testing.T) {
	ham, err := os.ReadFile("../HAFIZA.md")
	if err != nil {
		t.Skip(err)
	}
	// Windows kopyasında satır sonu CRLF olabilir; sayfa da dosyayı açarken bunu düzeltir.
	m := strings.ReplaceAll(string(ham), "\r\n", "\n")
	g, err := gunluk(m)
	if err != nil {
		t.Fatal(err)
	}
	cevap := "Tamam.\n```json\n" + `{"kod":"` + iz(g[len(g)-1]) + `","ajan":"ChatGPT","yapilan":"Başlık düzeltildi","kalan":"Telefonda bak","karar":"Renk yeşil kalsın, kullanıcı istedi","uygulanan":"","kanit":"sayfa açıldı","tutmayan":"","not":""}` + "\n```"
	blok, err := birakSatiri(strings.NewReader(cevap))
	if err != nil {
		t.Fatal(err)
	}
	bugun := blok[2:12]
	web := webCalistir(t, `const r=kayitKur(G.m,G.c,G.t); process.stdout.write(r.hatalar.length?r.hatalar.join(";"):r.satir)`,
		map[string]string{"m": m, "c": cevap, "t": bugun})
	if web != blok {
		t.Fatalf("kayıt farklı:\nweb %s\ngo  %s", web, blok)
	}
	// Aynı cevap ikinci kez işlenmez; sır ve uzun alan reddedilir.
	web = webCalistir(t, `const y=ekle(G.m,G.s); const sir=G.c.replace("Telefonda bak","password=abcdefgh12345");
process.stdout.write([kayitKur(y,G.c,G.t).hatalar.length, kayitKur(G.m,sir,G.t).hatalar.length, kayitKur(G.m,G.c.replace("Telefonda bak","a".repeat(241)),G.t).hatalar.length, defterKusuru(y)===""].join(" "))`,
		map[string]string{"m": m, "c": cevap, "t": bugun, "s": blok})
	if web != "1 1 1 true" {
		t.Fatal("ret kuralları:", web)
	}
	// Taşınan sayfa: Dosyalar bölümü ve bilgisayara özgü son not dışında Go ile aynı.
	eski, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(".."); err != nil {
		t.Fatal(err)
	}
	sayfa, err := tasimaMetni()
	if e := os.Chdir(eski); e != nil {
		t.Fatal(e)
	}
	if err != nil {
		t.Fatal(err)
	}
	web = webCalistir(t, `process.stdout.write(tasimaMetni(G.m).metin)`, map[string]string{"m": m})
	govde := func(s string) string {
		s, _, _ = strings.Cut(s, "Kullanıcıya not:")
		for _, baslik := range []string{"\n## Dosyalar\n", "\n## Kullanıcının kuralları\n"} {
			if i := strings.Index(s, baslik); i >= 0 {
				son := strings.Index(s[i+1:], "\n## ")
				s = s[:i] + s[i+1+son:]
			}
		}
		return strings.TrimSpace(s)
	}
	if govde(web) != govde(sayfa) {
		a, b := strings.Split(govde(web), "\n"), strings.Split(govde(sayfa), "\n")
		for i := 0; i < min(len(a), len(b)); i++ {
			if a[i] != b[i] {
				t.Fatalf("sayfa %d. satırda farklı:\nweb %s\ngo  %s", i, a[i], b[i])
			}
		}
		t.Fatalf("sayfa boyu farklı: %d %d", len(a), len(b))
	}
}
