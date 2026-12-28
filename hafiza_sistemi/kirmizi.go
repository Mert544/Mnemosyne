package main

// D-001 için kilit: test, düzeltme yokken de geçiyorsa hiçbir şey denemiyordur.
// Asıl klasöre dokunulmaz; her şey geçici bir kopyada koşar.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const kirmiziSuresi = 5 * time.Minute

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
func kos(dizin, komut string) (bool, string, error) {
	ctx, iptal := context.WithTimeout(context.Background(), kirmiziSuresi)
	defer iptal()
	c := exec.CommandContext(ctx, "sh", "-c", komut)
	if runtime.GOOS == "windows" {
		c = exec.CommandContext(ctx, "cmd", "/C", komut)
	}
	c.Dir = dizin
	c.WaitDelay = time.Second
	b, err := c.CombinedOutput()
	if ctx.Err() != nil {
		return false, "", errors.New("Test süresi aşıldı; kanıt yok.")
	}
	var cikis *exec.ExitError
	if err != nil && !errors.As(err, &cikis) {
		return false, "", errors.New("Test komutu çalıştırılamadı.")
	}
	satirlar := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(satirlar) > 5 {
		satirlar = satirlar[len(satirlar)-5:]
	}
	return err == nil, strings.Join(satirlar, "\n"), nil
}

// kirmiziKanit: düzeltmeyle geçmeli, düzeltme dosyaları son kayda dönünce kalmalı.
func kirmiziKanit(dizin, komut, dosyalar string) (string, bool, error) {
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
	gecti, cikti, err := kos(calisma, komut)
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
	gecti, cikti, err = kos(calisma, komut)
	if err != nil {
		return "", false, err
	}
	if gecti {
		return "BOŞ TEST: düzeltme olmadan da geçiyor. “Düzeldi” deme.", false, nil
	}
	return "KANITLANDI: düzeltmeyle geçiyor, düzeltme olmadan kalıyor. Kalma nedeninin aradığın hata olduğuna bak:\n" + cikti, true, nil
}
