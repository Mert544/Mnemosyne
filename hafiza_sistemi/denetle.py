#!/usr/bin/env python3
"""DERSLER.md'yi denetler, CEKIRDEK.md üretir, bakım adaylarını gösterir."""
import datetime
import pathlib
import re
import sys

KOK = pathlib.Path(__file__).resolve().parent
EN_COK_DERS = 15
EN_COK_KARAKTER = 2500
ALANLAR = ("kural", "kontrol", "kapsam", "kaynak", "tekrar", "yakaladi", "denk", "son")


def oku():
    metin = (KOK / "DERSLER.md").read_text(encoding="utf-8")
    dersler, hatalar = [], []
    for parca in re.split(r"^(?=## )", metin, flags=re.M):
        if not parca.startswith("## "):
            continue
        satirlar = parca.strip().splitlines()
        baslik = re.fullmatch(r"## (D-\d{3}) \| (aktif|emekli)", satirlar[0].strip())
        if not baslik:
            hatalar.append(f"başlık bozuk: {satirlar[0]}")
            continue
        ders = {"no": baslik[1], "durum": baslik[2]}
        for satir in satirlar[1:]:
            ad, ayrac, deger = satir.partition(":")
            if ayrac and ad.strip() in (*ALANLAR, "kanit"):
                ders[ad.strip()] = deger.strip()
        for alan in ALANLAR:
            if not ders.get(alan):
                hatalar.append(f"{ders['no']}: '{alan}' boş")
        if ders.get("yakaladi", "").isdigit() and int(ders["yakaladi"]) > 0 and not ders.get("kanit"):
            hatalar.append(f"{ders['no']}: 'yakaladi' için 'kanit' satırı gerekli")
        for alan in ("tekrar", "yakaladi", "denk"):
            if ders.get(alan) and not ders[alan].isdigit():
                hatalar.append(f"{ders['no']}: '{alan}' sayı değil")
        if ders.get("tekrar", "").isdigit():
            soz = len(re.findall(r'"[^"]+"|kullanıcı düzeltmesi', ders.get("kaynak", "")))
            if int(ders["tekrar"]) > soz:
                hatalar.append(f"{ders['no']}: tekrar {ders['tekrar']} ama kaynak'ta {soz} kullanıcı kaydı var")
        if ders.get("son"):
            try:
                datetime.date.fromisoformat(ders["son"])
            except ValueError:
                hatalar.append(f"{ders['no']}: 'son' tarihi YYYY-AA-GG olmalı")
        dersler.append(ders)
    numaralar = [d["no"] for d in dersler]
    for no in sorted({n for n in numaralar if numaralar.count(n) > 1}):
        hatalar.append(f"{no}: numara iki kez kullanılmış")
    aktif = [d for d in dersler if d["durum"] == "aktif"]
    if len(aktif) > EN_COK_DERS:
        hatalar.append(f"{len(aktif)} aktif ders var, sınır {EN_COK_DERS}")
    return aktif, hatalar


def cekirdek(aktif):
    # En çok tekrarlanan ders en üstte durur.
    sirali = sorted(aktif, key=lambda d: (-int(d["tekrar"]), d["no"]))
    satirlar = [
        "# Çekirdek (üretilen dosya, elle düzenleme)",
        "Teslimden önce her maddeyi uygula. Kullanıcı bir şeyi düzeltirse DERSLER.md'ye işle.",
        "",
    ]
    for d in sirali:
        satir = f"- [{d['no']}] {d['kural']} Kontrol: {d['kontrol']}"
        if d["kapsam"] != "her zaman":
            satir += f" Kapsam: {d['kapsam']}"
        satirlar.append(satir)
    return "\n".join(satirlar) + "\n"


def main():
    aktif, hatalar = oku()
    if not hatalar:
        sayfa = cekirdek(aktif)
        if len(sayfa) > EN_COK_KARAKTER:
            hatalar.append(f"çekirdek {len(sayfa)} karakter, sınır {EN_COK_KARAKTER}")
    if hatalar:
        print("HATA:\n" + "\n".join(f"- {h}" for h in hatalar))
        return 1
    if "--uret" in sys.argv:
        (KOK / "CEKIRDEK.md").write_text(sayfa, encoding="utf-8")
    if "--durum" in sys.argv:
        bugun = datetime.date.today()
        for d in aktif:
            gun = (bugun - datetime.date.fromisoformat(d["son"])).days
            if int(d["tekrar"]) >= 2:
                print(f"{d['no']}: {d['tekrar']} kez tekrarladı, kural yetmiyor, otomatik kontrol dene")
            denk = int(d["denk"])
            if denk >= 5:
                print(f"{d['no']}: {denk} kez denk geldi, hata yok: tutuyor (işaret). Emekli etmeden önce tek soruluk notsuz sınav")
            elif gun >= 14 and denk == 0 and int(d["tekrar"]) < 2:
                print(f"{d['no']}: {gun} gündür hiç denk gelmedi, ölçülemedi (emekli etme)")
    print(f"Tamam: {len(aktif)} aktif ders, çekirdek {len(sayfa)} karakter")
    return 0


if __name__ == "__main__":
    sys.exit(main())
