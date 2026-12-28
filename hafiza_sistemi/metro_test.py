#!/usr/bin/env python3
"""Harita yazımının kilit ve atomik yazımını sınar: python3 -B metro_test.py"""
import json
import os
import pathlib
import stat
import subprocess
import sys
import tempfile
import time

KOK = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(KOK))
import metro

SAYFA = (
    '<!doctype html><html><body>'
    '<script id="veri" type="application/json">{}</script>'
    '<script id="performansVeri" type="application/json">{}</script>'
    '</body></html>\n'
)

hata, sayi = [], 0


def bekle(ad, kosul):
    global sayi
    sayi += 1
    if not kosul:
        hata.append(ad)


def alan_oku(yol, alan):
    metin = yol.read_text(encoding="utf-8")
    bas = f'<script id="{alan}" type="application/json">'
    return json.loads(metin.split(bas, 1)[1].split("</script>", 1)[0])


def calistir(kod, *argumanlar):
    ortam = dict(os.environ)
    ortam["PYTHONPATH"] = str(KOK) + os.pathsep + ortam.get("PYTHONPATH", "")
    return subprocess.Popen(
        [sys.executable, "-B", "-c", kod, *map(str, argumanlar)],
        stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=ortam)


def bekle_dosya(yol, sure=8.0, surec=None):
    bitis = time.monotonic() + sure
    while not yol.exists():
        if surec is not None and surec.poll() is not None:
            _, hata_cikti = surec.communicate()
            raise AssertionError(hata_cikti.decode("utf-8", "replace"))
        if time.monotonic() > bitis:
            raise AssertionError("beklenen hazır dosyası gelmedi: " + yol.name)
        time.sleep(0.01)


def temel_ve_hata():
    eski = metro.HARITA
    with tempfile.TemporaryDirectory() as d:
        harita = pathlib.Path(d) / "METRO.html"
        harita.write_text(SAYFA, encoding="utf-8")
        metro.HARITA = harita
        try:
            a = {"alan": "veri", "deger": 1}
            b = {"alan": "performansVeri", "deger": 2}
            metro.harita_yaz(a, "veri")
            metro.harita_yaz(b, "performansVeri")
            bekle("iki harita alanı da korunur",
                  alan_oku(harita, "veri") == a and alan_oku(harita, "performansVeri") == b)
            bekle("yazım sonrası geçici dosya kalmaz",
                  not list(pathlib.Path(d).glob(".metro-*.tmp")))
            eski_degistir = metro._harita_degistir
            cagrildi = []
            metro._harita_degistir = lambda yeni, izin: cagrildi.append(yeni)
            try:
                metro.harita_yaz(a, "veri")
            finally:
                metro._harita_degistir = eski_degistir
            bekle("değişiklik yoksa dosya yeniden yazılmaz", not cagrildi)
            onceki = harita.read_bytes()
            eski_tasi = metro._harita_tasi

            def patlat(eski_yol, yeni_yol):
                raise OSError("deneme hatası")

            metro._harita_tasi = patlat
            try:
                try:
                    metro.harita_yaz({"alan": "yeni"}, "veri")
                    yazdi = True
                except OSError:
                    yazdi = False
            finally:
                metro._harita_tasi = eski_tasi
            bekle("yazım hatası bildirilir", not yazdi)
            bekle("yazım hatası eski haritayı bozmaz", harita.read_bytes() == onceki)
            bekle("yazım hatası geçici dosya bırakmaz",
                  not list(pathlib.Path(d).glob(".metro-*.tmp")))
            metro.harita_yaz({"alan": "sonra"}, "veri")
            bekle("hatadan sonra yazım sürer", alan_oku(harita, "veri") == {"alan": "sonra"})
            if os.name != "nt":
                os.chmod(harita, 0o640)
                metro.harita_yaz({"alan": "izin"}, "veri")
                bekle("harita izinleri korunur", stat.S_IMODE(harita.stat().st_mode) == 0o640)
            onceki = harita.read_bytes()
            try:
                metro.harita_yaz({"x": 1}, "yok")
                reddedildi = False
            except ValueError:
                reddedildi = True
            bekle("bilinmeyen alan reddedilir", reddedildi and harita.read_bytes() == onceki)
        finally:
            metro.HARITA = eski


CALISAN = """
import pathlib, sys, time
import metro
metro.HARITA = pathlib.Path(sys.argv[1])
alan, adet, hazir, basla = sys.argv[2], int(sys.argv[3]), pathlib.Path(sys.argv[4]), pathlib.Path(sys.argv[5])
hazir.write_text("hazir", encoding="ascii")
bitis = time.monotonic() + 10
while not basla.exists():
    if time.monotonic() > bitis:
        raise SystemExit("baslama isareti gelmedi")
    time.sleep(0.005)
for i in range(adet):
    metro.harita_yaz({"alan": alan, "tur": i}, alan)
"""


def eszamanli_yazim():
    eski = metro.HARITA
    with tempfile.TemporaryDirectory() as d:
        dizin = pathlib.Path(d)
        harita = dizin / "METRO.html"
        harita.write_text(SAYFA, encoding="utf-8")
        metro.HARITA = harita
        try:
            adet = 30
            hazir1, hazir2, basla = dizin / "h1", dizin / "h2", dizin / "basla"
            p1 = calistir(CALISAN, harita, "veri", adet, hazir1, basla)
            p2 = calistir(CALISAN, harita, "performansVeri", adet, hazir2, basla)
            try:
                bekle_dosya(hazir1, surec=p1)
                bekle_dosya(hazir2, surec=p2)
                basla.write_text("git", encoding="ascii")
                for p in (p1, p2):
                    _, hata_cikti = p.communicate(timeout=30)
                    if p.returncode != 0:
                        raise AssertionError(hata_cikti.decode("utf-8", "replace"))
            finally:
                for p in (p1, p2):
                    if p.poll() is None:
                        p.kill()
                        p.communicate()
            bekle("eşzamanlı iki alan da korunur",
                  alan_oku(harita, "veri") == {"alan": "veri", "tur": adet - 1}
                  and alan_oku(harita, "performansVeri") == {"alan": "performansVeri", "tur": adet - 1})
            bekle("eşzamanlı yazım geçici dosya bırakmaz",
                  not list(dizin.glob(".metro-*.tmp")))
        finally:
            metro.HARITA = eski


KILITCI = """
import os, pathlib, sys, time
tur = sys.argv[1]
harita = pathlib.Path(sys.argv[2])
hazir = pathlib.Path(sys.argv[3])
sure = float(sys.argv[4])
if tur == "ham":
    import fcntl
    fd = os.open(str(harita), os.O_RDWR | getattr(os, "O_APPEND", 0))
    try:
        while True:
            try:
                fcntl.flock(fd, fcntl.LOCK_EX)
                break
            except InterruptedError:
                continue
        hazir.write_text("hazir", encoding="ascii")
        time.sleep(sure)
    finally:
        os.close(fd)
else:
    import metro
    metro.HARITA = harita
    with metro._harita_oku_kilitli():
        hazir.write_text("hazir", encoding="ascii")
        time.sleep(sure)
"""


def kilit_testi(tur):
    eski = metro.HARITA
    with tempfile.TemporaryDirectory() as d:
        harita = pathlib.Path(d) / "METRO.html"
        harita.write_text(SAYFA, encoding="utf-8")
        metro.HARITA = harita
        try:
            hazir = pathlib.Path(d) / "hazir"
            p = calistir(KILITCI, tur, harita, hazir, "0.6")
            try:
                bekle_dosya(hazir, surec=p)
                bas = time.monotonic()
                metro.harita_yaz({"alan": "kilit", "tur": tur}, "veri")
                gecen = time.monotonic() - bas
                _, hata_cikti = p.communicate(timeout=15)
            finally:
                if p.poll() is None:
                    p.kill()
                    p.communicate()
            bekle(f"harita yazımı {tur} kilidini bekler", gecen >= 0.15)
            if p.returncode != 0:
                raise AssertionError(hata_cikti.decode("utf-8", "replace"))
            bekle(f"{tur} kilidi sonrası veri yazılır",
                  alan_oku(harita, "veri") == {"alan": "kilit", "tur": tur})
        finally:
            metro.HARITA = eski


def dene(ad, islev):
    try:
        islev()
    except Exception as istisna:
        bekle(f"{ad}: {type(istisna).__name__}: {istisna}", False)


dene("temel", temel_ve_hata)
dene("eşzamanlı yazım", eszamanli_yazim)
dene("kilit (metro)", lambda: kilit_testi("metro"))
if os.name != "nt":
    dene("kilit (ham flock)", lambda: kilit_testi("ham"))

print(f"metro: {sayi - len(hata)}/{sayi} geçti" + ("".join(f"\n- {h}" for h in hata)))
sys.exit(1 if hata else 0)
