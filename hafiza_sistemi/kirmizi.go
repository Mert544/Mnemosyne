package main

// D-001 için kilit: test, düzeltme yokken de geçiyorsa hiçbir şey denemiyordur.
// Asıl klasöre dokunulmaz; her şey geçici bir kopyada koşar.

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Her koşunun üst sınırı. Aşılırsa iş kilitlenmez, "SINANMADI" yazılır.
var kirmiziSuresi = 2 * time.Minute

var errSure = errors.New("süre aşıldı")

// Test koşucusunun "teste hiç geçemedim" deyişleri (Go, Python, Node, Jest, Rust).
// Böyle bir kalış, testin hatayı yakaladığını göstermez.
// Kalıplar satır başına bağlı: kalan bir testin mesajında aynı söz geçerse sayılmasın.
var kosamadi = regexp.MustCompile(`(?m)^FAIL\s.*\[(build|setup) failed\]` +
	`|^(ImportError: cannot import name|ModuleNotFoundError: No module named)` +
	`|^!+ Interrupted: \d+ errors? during collection` +
	`|^[# ]*(Error( \[ERR_MODULE_NOT_FOUND\])?: Cannot find (module|package)|SyntaxError: .*does not provide an export named)` +
	`|^ *● Test suite failed to run|^error: could not compile`)

// Aynı dosyalar, komut ve düzeltme için verilmiş kanıt yeniden koşulmaz.
func kirmiziOnbellek(kopya, komut, dosyalar string, liste ...[]byte) (string, error) {
	h := sha256.New()
	// Baştaki sayı karar kuralı değişince eski kanıtları geçersiz kılar.
	fmt.Fprintf(h, "3 %q %q", komut, dosyalar)
	for _, b := range liste {
		fmt.Fprintf(h, "%d:%s", len(b), b)
	}
	err := filepath.WalkDir(kopya, func(yol string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		b, err := os.ReadFile(yol)
		goreli, hata := filepath.Rel(kopya, yol)
		fmt.Fprintf(h, "%q %d:%s", goreli, len(b), b)
		return errors.Join(err, hata)
	})
	if err != nil {
		return "", err
	}
	taban, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(taban, "mnemosyne", "kirmizi", fmt.Sprintf("%x", h.Sum(nil))), nil
}

func git(dizin string, arg ...string) ([]byte, error) {
	c := exec.Command("git", arg...)
	c.Dir = dizin
	return c.Output()
}

func kopyala(kaynak, hedef string) error {
	return filepath.WalkDir(kaynak, func(yol string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		goreli, err := filepath.Rel(kaynak, yol)
		if err != nil {
			return err
		}
		// Eski derlenmiş Python dosyası, geri alınan kaynağın yerine koşmasın.
		if d.IsDir() && d.Name() == "__pycache__" {
			return filepath.SkipDir
		}
		if d.Name() == ".git" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		yeni := filepath.Join(hedef, goreli)
		bilgi, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(yeni, 0o755)
		case d.Type()&fs.ModeSymlink != 0:
			baglanti, err := os.Readlink(yol)
			if err != nil {
				return err
			}
			return os.Symlink(baglanti, yeni)
		case !d.Type().IsRegular():
			return nil
		}
		g, err := os.Open(yol)
		if err != nil {
			return err
		}
		defer g.Close()
		c, err := os.OpenFile(yeni, os.O_CREATE|os.O_WRONLY, bilgi.Mode().Perm())
		if err != nil {
			return err
		}
		_, err = io.Copy(c, g)
		return errors.Join(err, c.Close())
	})
}

// kos komutun geçip geçmediğini ve çıktısının son satırlarını verir.
func kos(dizin, komut string, yollar ...string) (bool, string, error) {
	ctx, iptal := context.WithTimeout(context.Background(), kirmiziSuresi)
	defer iptal()
	c := exec.CommandContext(ctx, "sh", "-c", komut)
	if runtime.GOOS == "windows" {
		c = exec.CommandContext(ctx, "cmd", "/C", komut)
	}
	c.Dir = dizin
	// Aynı saniyede aynı boyda geri alınan .py dosyasında Python eski derlemeyi koşuyordu.
	c.Env = append(os.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	if len(yollar) > 0 {
		if eski := os.Getenv("PYTHONPATH"); eski != "" {
			yollar = append(yollar, eski)
		}
		c.Env = append(c.Env, "PYTHONPATH="+strings.Join(yollar, string(os.PathListSeparator)))
	}
	c.WaitDelay = time.Second
	b, err := c.CombinedOutput()
	if ctx.Err() != nil {
		return false, "", errSure
	}
	var cikis *exec.ExitError
	if err != nil && !errors.As(err, &cikis) {
		return false, "", errors.New("Test komutu çalıştırılamadı.")
	}
	satirlar := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(satirlar) > 5 {
		satirlar = satirlar[len(satirlar)-5:]
	}
	son := strings.Join(satirlar, "\n")
	// Belirti son beş satırın üstünde kalabilir; onu da sona ekle.
	if m := kosamadi.FindString(string(b)); m != "" && !strings.Contains(son, m) {
		son = m + "\n" + son
	}
	return err == nil, son, nil
}

// pythonYollari: "düzenlenebilir" kurulu Python projesi asıl klasörün kodunu yükler;
// kopyanın kodu öne konmazsa düzeltme geri alınsa da test geçer (yanlış BOŞ TEST).
func pythonYollari(klasorler ...string) []string {
	var yollar []string
	for _, k := range klasorler {
		for _, ad := range []string{"pyproject.toml", "setup.py", "setup.cfg"} {
			if _, err := os.Stat(filepath.Join(k, ad)); err != nil {
				continue
			}
			if bilgi, err := os.Stat(filepath.Join(k, "src")); err == nil && bilgi.IsDir() {
				yollar = append(yollar, filepath.Join(k, "src"))
			}
			yollar = append(yollar, k)
			break
		}
	}
	return slices.Compact(yollar)
}

// kirmiziKanit: düzeltmeyle geçmeli, düzeltme dosyaları son kayda dönünce kalmalı.
func kirmiziKanit(dizin, komut, dosyalar string) (sonuc string, tamam bool, hata error) {
	basla := time.Now()
	sinanmadi := func() (string, bool, error) {
		return fmt.Sprintf("SINANMADI: test %s içinde bitmedi. İş kilitlenmiyor; “düzeldi” yerine “sınanmadı” yaz.", kirmiziSuresi), true, nil
	}
	b, err := git(dizin, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", false, errors.New("Git deposu içinde çalıştır.")
	}
	kok := filepath.FromSlash(strings.TrimSpace(string(b)))
	b, err = git(dizin, "rev-parse", "--show-prefix")
	if err != nil {
		return "", false, errors.New("Git klasörü okunamadı.")
	}
	alt := strings.TrimSpace(string(b))
	type eski struct {
		yol    string
		icerik []byte // nil: dosya düzeltmeyle birlikte eklendi
	}
	var liste []eski
	for _, ad := range strings.Split(dosyalar, ",") {
		ad = strings.TrimSpace(ad)
		yol := filepath.ToSlash(filepath.Clean(filepath.Join(alt, ad)))
		if ad == "" || filepath.IsAbs(ad) || yol == ".." || strings.HasPrefix(yol, "../") {
			return "", false, errors.New("--dosya depo içindeki dosyaları virgülle ayırarak alır.")
		}
		simdi, simdiHata := os.ReadFile(filepath.Join(kok, filepath.FromSlash(yol)))
		once, onceHata := git(kok, "show", "HEAD:"+yol)
		if onceHata != nil {
			once = nil
			if simdiHata != nil {
				return "", false, fmt.Errorf("%s bulunamadı.", ad)
			}
		} else if once == nil {
			once = []byte{}
		}
		if onceHata == nil && simdiHata == nil && string(once) == string(simdi) {
			return "", false, fmt.Errorf("%s son kayıttan farklı değil; geri alınacak düzeltme yok.", ad)
		}
		liste = append(liste, eski{yol, once})
	}
	gecici, err := os.MkdirTemp("", "mnemosyne-kirmizi-")
	if err != nil {
		return "", false, err
	}
	defer os.RemoveAll(gecici)
	if err := kopyala(kok, gecici); err != nil {
		return "", false, errors.New("Proje geçici klasöre kopyalanamadı.")
	}
	calisma := filepath.Join(gecici, filepath.FromSlash(alt))
	var eskiler [][]byte
	for _, e := range liste {
		eskiler = append(eskiler, []byte(e.yol), e.icerik)
	}
	// Önbellek yalnız hız içindir; okunamazsa test yeniden koşulur.
	sakli, sakliHata := kirmiziOnbellek(gecici, komut, alt+":"+dosyalar, eskiler...)
	if sakliHata == nil {
		if b, err := os.ReadFile(sakli); err == nil {
			return string(b) + "\n(Önceki kanıt kullanıldı: dosyalar değişmemiş.)", true, nil
		}
	}
	yollar := pythonYollari(gecici, calisma)
	gecti, cikti, err := kos(calisma, komut, yollar...)
	if errors.Is(err, errSure) {
		return sinanmadi()
	}
	if err != nil {
		return "", false, err
	}
	if !gecti {
		return "KANIT YOK: test düzeltmeyle de kalıyor.\n" + cikti, false, nil
	}
	for _, e := range liste {
		yol := filepath.Join(gecici, filepath.FromSlash(e.yol))
		// Bağlantı üzerinden asıl dosyaya yazmamak için önce kaldır.
		if err := os.Remove(yol); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", false, err
		}
		if e.icerik == nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(yol), 0o755); err != nil {
			return "", false, err
		}
		if err := os.WriteFile(yol, e.icerik, 0o644); err != nil {
			return "", false, err
		}
	}
	gecti, cikti, err = kos(calisma, komut, yollar...)
	if errors.Is(err, errSure) {
		return sinanmadi()
	}
	if err != nil {
		return "", false, err
	}
	if gecti {
		return "BOŞ TEST: düzeltme olmadan da geçiyor. “Düzeldi” deme.", false, nil
	}
	if kosamadi.MatchString(cikti) {
		return "KANIT SAYILMAZ: düzeltme olmadan test hiç koşamadı (derlenmedi ya da yüklenemedi). Yeni eklenen adı değil davranışı sına. Düzelttiğin şey derleme ya da yükleme hatasının kendisiyse bunu açıkça yaz.\n" + cikti, false, nil
	}
	sonuc = fmt.Sprintf("KANITLANDI: düzeltmeyle geçiyor, düzeltme olmadan kalıyor (%.1f sn). Kalma nedeninin aradığın hata olduğuna bak:\n%s", time.Since(basla).Seconds(), cikti)
	if sakliHata == nil && os.MkdirAll(filepath.Dir(sakli), 0o700) == nil {
		_ = os.WriteFile(sakli, []byte(sonuc), 0o600)
	}
	return sonuc, true, nil
}
