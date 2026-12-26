"""Geliştirme kontrolleri. Denemeler gerçek ölçüm defterine yazılmaz."""
import json
import re
import subprocess
import sys
from pathlib import Path

import denetle as d

ALT_MODULLER = ("hatirla", "devret", "olc")


def dogrula(kosul, mesaj):
    if not kosul:
        raise ValueError(mesaj)


def reddedilmeli(islem, *args):
    try:
        islem(*args)
    except ValueError:
        return
    raise ValueError("Geçersiz örnek kabul edildi.")


def calistir(*args, metin="", kod=0):
    sonuc = subprocess.run(
        [sys.executable, "-B", str(Path(d.__file__).resolve()), *args],
        input=metin, capture_output=True, encoding="utf-8", timeout=10,
    )
    dogrula(sonuc.returncode == kod, sonuc.stderr.strip() or "Denetleyicinin sonucunu incele.")
    return sonuc.stdout


def devir_sonucu(gruplar):
    """Her derste son doğrulanmış devir, sıradaki incelemeyi belirler."""
    kayitlar, incele = [], []
    for kod, grup in gruplar.items():
        farkli = [k for k in grup if k["ajan"] == "farklı"]
        if not farkli:
            continue
        kayitlar.extend(farkli)
        if farkli[-1]["ihlal"] or farkli[-1]["uyari"]:
            incele.append(kod)
    return d.say(kayitlar), sorted(incele)


def denetle(alt=None):
    # Örnek gözlemler diske yazılmaz. Harita yalnız gerçek kayıtlardaki sayıları alır.
    sinir = None
    gruplar = None
    kararlar = {}
    emek = None

    def h1():
        aktif, _ = d.oku()
        for arama in ("D-006", "kisa yaz"):
            dogrula("D-006" in {k["no"] for k in d.bul(aktif, arama)}, "Kısa yazma dersi bulunamadı.")
        dogrula(len(d.bul(aktif, "D-006")) == 1, "Ders kodu benzersiz değil.")

    def h2():
        kaynak = (d.KOK / "DERSLER.md").read_text(encoding="utf-8")
        aktif, hatalar = d.dersleri_ayir(kaynak)
        dogrula(not hatalar, "DERSLER.md içindeki alanları kontrol et.")
        ilk = aktif[0]
        ornek = "\n## D-999 | aktif\n" + "\n".join(f"{k}: {ilk[k]}" for k in d.ALANLAR)
        _, sorunlar = d.dersleri_ayir(kaynak + ornek)
        dogrula(any("aynı kural" in e for e in sorunlar), "Yinelenen kural atlandı.")
        _, sorunlar = d.dersleri_ayir(kaynak + "\nkural: ek\n")
        dogrula(any("iki kez" in e for e in sorunlar), "Yinelenen alan atlandı.")

    def h3():
        nonlocal sinir
        aktif, _ = d.oku()
        dogrula(not d.hafiza_denetle(aktif), "Kısa not ve ders defterini karşılaştır.")
        metin = (d.KOK.parent / "HAFIZA.md").read_text(encoding="utf-8")
        limit = d.sinir_oku(d.bul(aktif, "D-006")[0]["kontrol"])
        farkli = re.sub(r"(\[D-006\].*?en çok )\d+", lambda m: m[1] + str(limit + 1), metin)
        hatalar = d.hafiza_kontrol(aktif, farkli)
        dogrula(any("satır sınırı" in e for e in hatalar), "Farklı sınır fark edilmedi.")
        sinir = limit
        for ders in aktif:
            if "karar" in ders:
                kararlar[ders["no"]] = d.ders_ozeti(ders)["karar"]["durum"]
        inceleme = [no for no, durum in kararlar.items() if durum != "aynı"]
        dogrula(not inceleme, "Kararın dayanağını yeniden incele • " + ", ".join(inceleme))

    def d1():
        aktif, _ = d.oku()
        d.devir_paketi(aktif)
        ornek = "## Günlük\n- 2026-01-01 | Ajan | İlk iş | Devam\n- 2026-01-02 | Ajan | Son iş | "
        reddedilmeli(d.gunlukten_devret, aktif, ornek)
        dogrula(d.gunlukten_devret(aktif, ornek + "Kontrol")["kalan"] == "Kontrol",
                "Son iş bulunamadı.")

    def d2():
        aktif, _ = d.oku()
        ornek = "## Günlük\n- 2026-01-01 | Ajan | D-006 | D-006 uygula"
        paket = d.gunlukten_devret(aktif, ornek)
        kural = d.bul(aktif, "D-006")[0]
        dogrula(len(paket["dersler"]) == 1 and kural["kapsam"] in d.devir_notu(paket),
                "Ders veya istisna eksik.")
        # Aynı derse hem arama hem de devir ile ulaşılsa da tek kez gönder.
        rapor = {"devir": paket, "dersler": [d.ders_ozeti(kural)]}
        notum = d.kisa_not(rapor)
        surum = notum.split()[-1]
        dogrula(notum.count(kural["kural"]) == 1 and kural["kapsam"] in notum
                and kural["kontrol"] in notum, "Kısa notta eksik veya çift ders var.")
        dogrula(d.kisa_not(rapor, surum) == "Değişmedi." and d.kisa_not(rapor) == notum,
                "Önceki notu olmayan ajan yeni notu almalı.")
        rapor["dersler"][0]["kapsam"] = "Değişen istisna"
        dogrula("Değişen istisna" in d.kisa_not(rapor, surum),
                "Yeni istisna eski sürüm yüzünden atlandı.")
        for ders in aktif:
            if "karar" not in ders:
                continue
            gunluk = f"## Günlük\n- 2026-01-01 | Ajan | {ders['no']} | Kontrol et"
            devir = d.gunlukten_devret(aktif, gunluk)
            kisa = d.kisa_not({"devir": devir})
            dogrula(ders["gerekce"] in kisa and ders["karar"] in d.devir_notu(devir),
                    "Karar veya gerekçesi devredilmedi.")
            dogrula("kanit" not in devir["dersler"][0] and "kaynak" not in devir["dersler"][0],
                    "Devir notuna ham kayıt eklendi.")
            if devir["dersler"][0]["karar"]["durum"] == "aynı":
                eski = d.ders_ozeti({**ders, "iz": "eski"})
                yeni = d.kisa_not({"devir": {**devir, "dersler": [eski]}}, kisa.split()[-1])
                dogrula("yeniden incele" in yeni, "Eski karar sürüm kontrolünden kaçtı.")

    def d3():
        paket = json.loads(calistir("--devir", "--json"))["devir"]
        dogrula(paket["kalan"] and all("kaynak" not in k for k in paket["dersler"]),
                "Devir paketi eksik.")
        kisa = calistir("--kisa")
        dogrula(paket["kalan"] in kisa and all(ders["kontrol"] in kisa for ders in paket["dersler"]),
                "Kısa devirde kalan iş veya kontrol atlandı.")

    def o1():
        nonlocal sinir
        if alt == "olc":
            aktif, hatalar = d.oku()
            dogrula(not hatalar and not d.hafiza_denetle(aktif), "Kayıtlı sınırı kontrol et.")
            sinir = d.sinir_oku(d.bul(aktif, "D-006")[0]["kontrol"])
        dogrula(sinir <= 1000, "Büyük bir örnek üretmeden önce satır sınırını kontrol et.")
        metin = "Örnek\n   \n" * sinir
        if sinir > 1:
            calistir("--yanit", "--bu-kez", str(sinir - 1), metin=metin, kod=1)
        # Tek işlik talimat sonraki kontrole taşınmamalı.
        calistir("--yanit", metin=metin)
        calistir("--yanit", metin=metin + "Ek", kod=1)
        calistir("--yanit", "--ayrinti", metin=metin + "Ek")

    def o2():
        nonlocal emek
        kayit, _ = d.olcum_satiri("", "D-003", 1, "ihlal var", "yok", "aynı")
        ek, ozet = d.olcum_satiri(kayit, "D-003", 2, "ihlal yok", "var", "farklı")
        dogrula(ozet["ihlal"] == ozet["uyari"] == 1 and
                ozet["farkli_ajan"] == {"toplam": 1, "ihlal": 0, "uyari": 1},
                "İhlal, uyarı ve devir ayrımı bozuk.")
        dogrula(devir_sonucu(d.gozlemler(kayit + ek))[1] == ["D-003"],
                "Uyarıdan sonra ilgili derse dönülmedi.")
        is_kodu = "0" * 16
        ilk, sayim = d.teslim_satiri("", is_kodu, "bilinmiyor", 0)
        dogrula(sayim["belirsiz"] == 1 and not sayim["ilk_kabul"], "Sessizlik kabul sayıldı.")
        ek, sayim = d.teslim_satiri(ilk, is_kodu, "hayır", 2)
        dogrula(sayim["toplam"] == sayim["tekrarli_is"] == 1 and sayim["aciklama"] == 2,
                "Açıklama sayısı iş sayısıyla karıştı.")
        reddedilmeli(d.teslim_satiri, ilk + ek, is_kodu, "hayır", 2)
        reddedilmeli(d.teslim_satiri, "", is_kodu, "evet", 1)
        emek = d.emek_ozeti(d.teslimler((d.KOK / "OLCUM.md").read_text(encoding="utf-8")))

    def o3():
        nonlocal gruplar
        gruplar = d.gozlemler((d.KOK / "OLCUM.md").read_text(encoding="utf-8"))
        kayit, _ = d.olcum_satiri("", "D-003", 1, "ihlal yok", "yok", "aynı")
        for no in (1, 3):
            reddedilmeli(d.olcum_satiri, kayit, "D-003", no, "ihlal yok", "yok", "aynı")

    def x1():
        # Okuyucu ve denetleyici ayrı süreçlerdir. Bunlar ikinci bir yapay zekâ değildir.
        rapor = json.loads(calistir("--bul", "D-006", "--devir", "--olcum", "--json"))
        paket = rapor["devir"]
        if not any(k["no"] == "D-006" for k in paket["dersler"]):
            # Son gerçek iş farklıysa günlüğe dokunmadan örnek bir devir kur.
            paket = d.gunlukten_devret(d.oku()[0], "## Günlük\n- 2026-01-01 | Ajan | D-006 | Yanıtı dene")
        ders = next(k for k in paket["dersler"] if k["no"] == "D-006")
        dogrula(ders == rapor["dersler"][0], "Devredilen ders güncel değil.")
        sinir = d.sinir_oku(ders["kontrol"])
        taslak = "Satır\n" * (sinir + 1)
        calistir("--yanit", metin=taslak, kod=1)
        calistir("--yanit", metin="\n".join(taslak.splitlines()[:-1]))
        dogrula(json.loads(calistir("--olcum", "--json"))["olcum"] == rapor["olcum"],
                "Taslak gerçek ölçüme karıştı.")

    hatlar = {
        "hatirla": {"H1": h1, "H2": h2, "H3": h3},
        "devret": {"D1": d1, "D2": d2, "D3": d3},
        "olc": {"Ö1": o1, "Ö2": o2, "Ö3": o3},
    }
    kontroller = hatlar[alt] if alt else {**hatlar["hatirla"], **hatlar["devret"],
                                         **hatlar["olc"], "X1": x1}
    durum, sorunlar = {}, {}
    for kod, kontrol in kontroller.items():
        if ((kod == "X1" and sorunlar) or (kod == "Ö1" and "H3" in sorunlar)
                or (kod == "D3" and any(k in sorunlar for k in ("H2", "H3", "D1", "D2")))):
            durum[kod] = "bekle"
            continue
        try:
            kontrol()
            durum[kod] = "geçti"
        except (ValueError, OSError, LookupError, subprocess.TimeoutExpired) as hata:
            durum[kod] = "durdu"
            sorunlar[kod] = str(hata)

    if alt:
        return {"alt": alt, "durum": durum, "siradaki": next(iter(sorunlar), None)}, sorunlar

    # Günlük ve hata metinleri haritaya girmez.
    kisa = devir = None
    incele = []
    if gruplar is not None:
        kisa = d.say(gruplar.get("D-006", []))
        devir, incele = devir_sonucu(gruplar)
    durum["X2"] = "gözlem" if devir and devir["toplam"] else "bekle"
    siradaki = next(iter(sorunlar), "X2")
    return {"durum": durum, "siradaki": siradaki, "sinir": sinir,
            "kisa": kisa, "devir": devir, "incele": incele,
            "kararlar": kararlar, "emek": emek}, sorunlar
