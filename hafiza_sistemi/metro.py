"""Geliştirme ve performans modüllerini birbirinden bağımsız çalıştır."""
import argparse
import contextlib
import hashlib
import json
import os
import stat
import subprocess
import sys
import tempfile
import time

try:
    import fcntl
except ImportError:  # Windows'ta Go ile aynı yan kilit kullanılır.
    fcntl = None

import denetle as d
import gelistirme
import performans

HARITA = d.KOK.parent / "METRO.html"
MODULLER = {"gelistirme": gelistirme, "performans": performans}


def _metin_coz(ham):
    try:
        metin = ham.decode("utf-8")
    except UnicodeDecodeError as hata:
        raise ValueError("Geçersiz UTF-8 metni.") from hata
    return metin.replace("\r\n", "\n").replace("\r", "\n")


def _windows_gecici_dizin():
    import ctypes
    from ctypes import wintypes
    k = ctypes.WinDLL("kernel32", use_last_error=True)
    islev = getattr(k, "GetTempPath2W", None) or k.GetTempPathW
    islev.argtypes = [wintypes.DWORD, wintypes.LPWSTR]
    islev.restype = wintypes.DWORD
    n = 261
    while True:
        b = ctypes.create_unicode_buffer(n)
        m = islev(n, b)
        if not m:
            raise ctypes.WinError(ctypes.get_last_error())
        if m < n:
            yol = b.value
            if yol.endswith("\\") and not (len(yol) == 3 and yol[1:] == ":\\"):
                yol = yol[:-1]
            return yol
        n = int(m) + 1


@contextlib.contextmanager
def _windows_harita_kilidi():
    import ctypes
    from ctypes import wintypes
    mutlak = os.path.abspath(str(HARITA)).lower()
    ad = "mnemosyne-harita-" + hashlib.sha256(mutlak.encode("utf-8")).hexdigest()[:16] + ".kilit"
    kilit_yolu = os.path.join(_windows_gecici_dizin(), ad)
    k = ctypes.WinDLL("kernel32", use_last_error=True)
    olustur = k.CreateFileW
    olustur.argtypes = [wintypes.LPCWSTR, wintypes.DWORD, wintypes.DWORD,
                        wintypes.LPVOID, wintypes.DWORD, wintypes.DWORD, wintypes.HANDLE]
    olustur.restype = wintypes.HANDLE
    kapat = k.CloseHandle
    kapat.argtypes = [wintypes.HANDLE]
    kapat.restype = wintypes.BOOL
    gecersiz = ctypes.c_void_p(-1).value
    bekle = 0.001
    while True:
        h = olustur(kilit_yolu, 0xC0000000, 0, None, 4, 0x80, None)
        if h and h != gecersiz:
            break
        hata = ctypes.get_last_error()
        if hata != 32 or bekle > 0.512:
            raise ctypes.WinError(hata)
        time.sleep(bekle)
        bekle *= 2
    try:
        yield
    finally:
        kapat(h)


@contextlib.contextmanager
def _harita_oku_kilitli():
    """Kilidi alıp haritanın güncel metnini ve izinlerini ver; kilit dönüşte bırakılır."""
    if os.name == "nt":
        with _windows_harita_kilidi():
            bilgi = os.lstat(HARITA)
            if not stat.S_ISREG(bilgi.st_mode):
                raise ValueError("Harita doğrudan bir dosya olmalı.")
            with open(HARITA, "rb") as dosya:
                ham = dosya.read()
            yield _metin_coz(ham), stat.S_IMODE(bilgi.st_mode)
        return
    if fcntl is None:
        raise OSError("Harita kilidi bu platformda kullanılamıyor.")
    while True:
        fd = os.open(str(HARITA), os.O_RDWR | getattr(os, "O_APPEND", 0))
        try:
            while True:
                try:
                    fcntl.flock(fd, fcntl.LOCK_EX)
                    break
                except InterruptedError:
                    continue
            acik = os.fstat(fd)
            bilgi = os.lstat(HARITA)
            if not stat.S_ISREG(bilgi.st_mode):
                raise ValueError("Harita doğrudan bir dosya olmalı.")
            if not os.path.samestat(acik, bilgi):
                continue
            parcalar = []
            os.lseek(fd, 0, os.SEEK_SET)
            while True:
                parca = os.read(fd, 65536)
                if not parca:
                    break
                parcalar.append(parca)
            yield _metin_coz(b"".join(parcalar)), stat.S_IMODE(bilgi.st_mode)
            return
        finally:
            os.close(fd)


def _harita_tasi(eski, yeni):
    if os.name != "nt":
        os.replace(eski, yeni)
        return
    bekle = 0.005
    while True:
        try:
            os.replace(eski, yeni)
            return
        except OSError as hata:
            if getattr(hata, "winerror", None) not in (5, 32) or bekle > 0.320:
                raise
            time.sleep(bekle)
            bekle *= 2


def _harita_degistir(yeni, izin):
    dizin = os.path.dirname(os.path.abspath(str(HARITA))) or "."
    fd, gecici = tempfile.mkstemp(prefix=".metro-", suffix=".tmp", dir=dizin)
    try:
        with os.fdopen(fd, "wb") as dosya:
            dosya.write(yeni.encode("utf-8"))
        os.chmod(gecici, izin)
        _harita_tasi(gecici, str(HARITA))
    except BaseException:
        try:
            os.unlink(gecici)
        except OSError:
            pass
        raise


def harita_yaz(rapor, alan="veri"):
    bas, son = f'<script id="{alan}" type="application/json">', '</script>'
    with _harita_oku_kilitli() as (metin, izin):
        if metin.count(bas) != 1:
            raise ValueError("Haritanın veri alanı bulunamadı.")
        once, sonra = metin.split(bas)
        _, ayrac, kalan = sonra.partition(son)
        if not ayrac:
            raise ValueError("Haritanın veri alanı kapanmamış.")
        veri = json.dumps(rapor, ensure_ascii=False).replace("<", "\\u003c")
        yeni = once + bas + veri + son + kalan
        if yeni != metin:
            _harita_degistir(yeni, izin)


def gelistirme_yaz(rapor, sorunlar):
    for kod, sonuc in rapor["durum"].items():
        print(kod, sonuc, sorunlar.get(kod, ""))
    if rapor["siradaki"]:
        print("Sıradaki durak", rapor["siradaki"])
    if sorunlar:
        print("Önce bu durağı düzelt, sonra aynı komutla tekrar denetle.")
    elif "devir" in rapor:
        print("Farklı ajanla doğrulanan gözlem sayısı", rapor["devir"]["toplam"])
        if rapor["incele"]:
            print("Son devirde sorun görülen dersler", *rapor["incele"])
        elif rapor["devir"]["toplam"]:
            print("Aynı dersin benzer işlerde tekrarını izle.")
        else:
            print("Gerçek devirde dersi ve istisnasını aktar. Sonucu gördüğünde bir kez kaydet.")


def performans_yaz(rapor):
    if "boyut" in rapor:
        b = rapor["boyut"]
        print(f"Not boyutu • normal {b['normal']}, kısa {b['kisa']} {rapor['birim']}.")
    if "tekrar" in rapor:
        print(f"Tekrar • değişmeyen notun yanıtı {rapor['tekrar']['ayni']} {rapor['birim']}. "
              "Yeni iş örneğinde tam not geldi.")
    if "hiz" in rapor:
        h = rapor["hiz"]
        print(f"Yerel hız • {h['tur']} ölçümün ortancası. "
              f"Normal {h['normal_ms']} ms, kısa {h['kisa_ms']} ms. "
              f"Python ve modül açılışı {h['acilis_ms']} ms. Açık Python ile kısa not {h['hazir_ms']} ms.")


def main():
    cli = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    cli.add_argument("--modul", choices=MODULLER, default="gelistirme")
    cli.add_argument("--alt", help="Geliştirme için hatirla, devret, olc. Performans için boyut, tekrar, hiz.")
    cli.add_argument("--guncelle", action="store_true", help="seçilen modülün haritasını yenile")
    cli.add_argument("--json", action="store_true", help="yalnız raporu ver")
    ayar = cli.parse_args()
    if ayar.alt is not None:
        if ayar.alt not in MODULLER[ayar.modul].ALT_MODULLER:
            cli.error("Bu modülde geçerli seçenekler " + ", ".join(MODULLER[ayar.modul].ALT_MODULLER))
        if ayar.guncelle:
            cli.error("Harita için tüm modülü --alt vermeden çalıştır. Tek bölüm diğer sonuçları yenilemez.")
    sorunlar = {}
    alan = "veri" if ayar.modul == "gelistirme" else "performansVeri"
    if ayar.modul == "gelistirme":
        rapor, sorunlar = gelistirme.denetle(ayar.alt)
    else:
        try:
            rapor = performans.olc(ayar.alt)
        except (OSError, ValueError, subprocess.TimeoutExpired) as hata:
            sorunlar["performans"] = str(hata)
            rapor = {"durum": "durdu"}
    if ayar.guncelle:
        harita_yaz(rapor, alan)
    if ayar.json:
        print(json.dumps(rapor, ensure_ascii=False))
    elif ayar.modul == "gelistirme":
        gelistirme_yaz(rapor, sorunlar)
    elif sorunlar:
        print(sorunlar["performans"], file=sys.stderr)
    else:
        performans_yaz(rapor)
    return int(bool(sorunlar))


if __name__ == "__main__":
    sys.exit(main())
