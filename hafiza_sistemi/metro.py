"""Geliştirme ve performans modüllerini birbirinden bağımsız çalıştır."""
import argparse
import json
import subprocess
import sys

import denetle as d
import gelistirme
import performans

HARITA = d.KOK.parent / "METRO.html"
MODULLER = {"gelistirme": gelistirme, "performans": performans}


def harita_yaz(rapor, alan="veri"):
    metin = HARITA.read_text(encoding="utf-8")
    bas, son = f'<script id="{alan}" type="application/json">', '</script>'
    if metin.count(bas) != 1:
        raise ValueError("Haritanın veri alanı bulunamadı.")
    once, sonra = metin.split(bas)
    _, ayrac, kalan = sonra.partition(son)
    if not ayrac:
        raise ValueError("Haritanın veri alanı kapanmamış.")
    veri = json.dumps(rapor, ensure_ascii=False).replace("<", "\\u003c")
    yeni = once + bas + veri + son + kalan
    if yeni != metin:
        HARITA.write_text(yeni, encoding="utf-8")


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
