#!/usr/bin/env python3
"""Dersleri denetler, çekirdeği üretir ve son işin devir notunu gösterir."""
import argparse
import datetime
import hashlib
import json
import pathlib
import re
import sys
import unicodedata

try:
    import fcntl
except ImportError:  # Windows'ta aynı dosyaya tek ajan yazmalı.
    fcntl = None

KOK = pathlib.Path(__file__).resolve().parent
EN_COK_DERS = 15
EN_COK_KARAKTER = 2500
ALANLAR = ("kural", "kontrol", "kapsam", "kaynak", "tekrar", "yakaladi", "denk", "son")
KARAR_ALANLARI = ("karar", "gerekce", "dayanak", "iz")
DAYANAKLAR = {"METRO.html"} | {
    "hafiza_sistemi/" + ad for ad in (
        "main.go", "defter.go", "devir.go", "olcum.go", "metro.go", "pano.go", "performans.go",
        "kilit_unix.go", "kilit_windows.go", "denetle.py", "metro.py", "gelistirme.py", "performans.py"
    )
}


def dosya_izi(ad):
    """Yalnız ürün dosyalarını izle. Haritanın iki ölçüm alanı kod değişikliği sayılmaz."""
    if ad not in DAYANAKLAR:
        raise ValueError("Kararın dayanağı tanınmıyor.")
    dosya = KOK.parent / ad
    try:
        if dosya.resolve() != dosya:
            return None
        metin = dosya.read_text(encoding="utf-8")
    except (OSError, UnicodeError, RuntimeError):
        return None
    if ad == "METRO.html":
        for alan in ("veri", "performansVeri"):
            etiket = f'<script id="{alan}" type="application/json">'
            bas, var, devam = metin.partition(etiket)
            _, kapat, son = devam.partition("</script>")
            if not var or not kapat or etiket in son:
                return None
            metin = bas + etiket + kapat + son
    return hashlib.sha256(metin.encode("utf-8")).hexdigest()[:16]


def kelimeler(metin):
    # Türkçe harfleri Türkçe tuş takımı olmadan da bul.
    sade = unicodedata.normalize("NFD", metin.casefold().replace("ı", "i"))
    return re.findall(r"[a-z0-9]+", "".join(c for c in sade if not unicodedata.combining(c)))


def bul(aktif, sorgu):
    sorgu = sorgu.strip()
    if re.fullmatch(r"D-[0-9]{3}", sorgu, re.I):
        return [d for d in aktif if d["no"] == sorgu.upper()]
    aranan = kelimeler(sorgu)
    if not aranan:
        raise ValueError("Bir ders kodu veya sözcük yaz.")
    bulunan = []
    for d in aktif:
        metin = " ".join(d.get(k, "") for k in ("kural", "kontrol", "kapsam", "karar", "gerekce"))
        sozler = kelimeler(metin)
        if all(any(s.startswith(a) for s in sozler) for a in aranan):
            bulunan.append(d)
    return bulunan


def oku():
    return dersleri_ayir((KOK / "DERSLER.md").read_text(encoding="utf-8"))


def dersleri_ayir(metin):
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
            if ayrac and ad.strip() in (*ALANLAR, *KARAR_ALANLARI, "kanit", "turler"):
                if ad.strip() in ders:
                    hatalar.append(f"{ders['no']}: '{ad.strip()}' iki kez yazılmış")
                ders[ad.strip()] = deger.strip()
        alanlar = ALANLAR
        if any(ad in ders for ad in KARAR_ALANLARI):
            alanlar += KARAR_ALANLARI
            if ders.get("dayanak") not in DAYANAKLAR:
                hatalar.append(f"{ders['no']}: geçersiz karar dayanağı")
            if not re.fullmatch("[0-9a-f]{16}", ders.get("iz", "")):
                hatalar.append(f"{ders['no']}: geçersiz karar izi")
        for alan in alanlar:
            if not ders.get(alan):
                hatalar.append(f"{ders['no']}: '{alan}' boş")
        if ders.get("yakaladi", "").isdecimal() and int(ders["yakaladi"]) > 0 and not ders.get("kanit"):
            hatalar.append(f"{ders['no']}: 'yakaladi' için 'kanit' satırı gerekli")
        for alan in ("tekrar", "yakaladi", "denk"):
            if ders.get(alan) and not ders[alan].isdecimal():
                hatalar.append(f"{ders['no']}: '{alan}' sayı değil")
        if ders.get("tekrar", "").isdecimal():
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
    gorulen = {}
    for d in aktif:
        # Ayrı kapsamda geçerli kurallar aynı metni taşıyabilir.
        kimlik = tuple(" ".join(d.get(k, "").casefold().split()) for k in ("kural", "kapsam"))
        if kimlik in gorulen:
            hatalar.append(f"{d['no']} ve {gorulen[kimlik]} aynı kural ve kapsamı taşıyor")
        gorulen[kimlik] = d["no"]
    if not aktif:
        hatalar.append("Etkin ders bulunamadı.")
    if len(aktif) > EN_COK_DERS:
        hatalar.append(f"{len(aktif)} aktif ders var, sınır {EN_COK_DERS}")
    return aktif, hatalar


def hafiza_denetle(aktif):
    yol = KOK.parent / "HAFIZA.md"
    if not yol.is_file():
        return ["HAFIZA.md bulunamadı"]
    return hafiza_kontrol(aktif, yol.read_text(encoding="utf-8"))


def hafiza_kontrol(aktif, metin):
    bolum = re.search(r"^## Dersler\b(.*?)(?=^## |\Z)", metin, re.M | re.S)
    if not bolum:
        return ["HAFIZA.md içinde Dersler bölümü bulunamadı"]

    hatalar = []
    kayitlar = re.findall(r"^- \[(D-\d{3})\]", bolum[1], re.M)
    for no in sorted(set(kayitlar) - {d["no"] for d in aktif}):
        hatalar.append(f"HAFIZA.md: {no} aktif dersler arasında yok")
    if len(bolum[1].strip()) > EN_COK_KARAKTER:
        hatalar.append(f"HAFIZA.md: Dersler bölümü {EN_COK_KARAKTER} karakteri aşıyor")
    for ders in aktif:
        no = ders["no"]
        satirlar = re.findall(rf"^- \[{no}\] (.*)$", bolum[1], re.M)
        if len(satirlar) != 1:
            hatalar.append(f"HAFIZA.md: {no} bir kez yer almalı, bulunan {len(satirlar)}")
            continue
        if no == "D-006":
            try:
                if sinir_oku(satirlar[0]) != sinir_oku(ders["kontrol"]):
                    hatalar.append("D-006 satır sınırı HAFIZA.md ve DERSLER.md içinde farklı.")
            except ValueError as hata:
                hatalar.append(str(hata))
        alanlar = [alan.strip() for alan in satirlar[0].split("|")[1:]]
        for ad in ("tekrar", "denk"):
            kayitlar = [alan for alan in alanlar if alan.startswith(ad)]
            # Kısa listede sıfır tekrar yazılmayabilir. Denk takibi D-003 ile başladı.
            if not kayitlar and ad == "denk" and no != "D-003":
                continue
            if not kayitlar and ad == "tekrar" and ders[ad] == "0":
                continue
            beklenen = f"{ad}: {ders[ad]}"
            if kayitlar != [beklenen]:
                bulunan = ", ".join(kayitlar) or "eksik"
                hatalar.append(f"{no} {ad} uyuşmuyor. HAFIZA.md ({bulunan}), DERSLER.md ({beklenen})")
    return hatalar


def gozlemler(metin):
    """Eski kısa yanıt kayıtları da okunur. Bilinmeyen ajanı tahmin etme."""
    gruplar = {}
    for i, satir in enumerate(metin.splitlines(), 1):
        if not re.match(r"^\s*-\s*\[D-[0-9]+/", satir):
            continue
        kayit = re.fullmatch(
            r"- \[(D-[0-9]{3})/([1-9][0-9]*)\] "
            r"(?:([1-9][0-9]*) dolu satır, sınır ([1-9][0-9]*)|ihlal (var|yok)), "
            r"yeniden uyarı (var|yok)(?:, ajan (aynı|farklı|bilinmiyor))?\.",
            satir,
        )
        if not kayit:
            raise ValueError(f"OLCUM.md satır {i} bozuk. Numaralı kaydı kontrol et.")
        kod, no, adet, sinir, ihlal, uyari, ajan = kayit.groups()
        if (kod == "D-006") != (adet is not None):
            raise ValueError(f"OLCUM.md satır {i} için yanlış ölçüm türü.")
        grup = gruplar.setdefault(kod, [])
        if int(no) != len(grup) + 1:
            raise ValueError(f"OLCUM.md satır {i} için beklenen sıra {len(grup) + 1}.")
        grup.append({
            "ihlal": int(adet) > int(sinir) if adet else ihlal == "var",
            "uyari": uyari == "var",
            "ajan": ajan or "bilinmiyor",
        })
    return gruplar


def say(kayitlar):
    return {"toplam": len(kayitlar),
            "ihlal": sum(k["ihlal"] for k in kayitlar),
            "uyari": sum(k["uyari"] for k in kayitlar)}


def ozetler(gruplar):
    return {kod: {**say(grup), "farkli_ajan": say([k for k in grup if k["ajan"] == "farklı"])}
            for kod, grup in gruplar.items()}


def olcum_ozeti(kod, ozet):
    birim = "yanıt" if kod == "D-006" else "iş"
    tur = "sınır aşımı" if kod == "D-006" else "ihlal"
    devir = ozet["farkli_ajan"]
    farkli = (f"Farklı ajanla {devir['toplam']} işte {devir['ihlal']} ihlal, "
              f"{devir['uyari']} uyarı.") if devir["toplam"] else "Farklı ajan kaydı yok."
    return (f"{kod} • {ozet['toplam']} {birim}, {ozet['ihlal']} {tur}, "
            f"{ozet['uyari']} yeniden uyarı. {farkli} Sıradaki kayıt {ozet['toplam'] + 1}.")


def sinir_oku(kontrol):
    sinirlar = re.findall(r"\ben çok ([1-9][0-9]*) (?:dolu )?satır\b", kontrol)
    if len(sinirlar) != 1:
        raise ValueError("D-006 için tek bir etkin satır sınırı bulunamadı.")
    return int(sinirlar[0])


def satir_say(satirlar):
    adet = sum(bool(satir.strip()) for satir in satirlar)
    if not adet:
        raise ValueError("Yanıt boş. Ölçüm yapılmadı.")
    return adet


def olcum_satiri(metin, kod, no, sonuc, uyari, ajan):
    beklenen = len(gozlemler(metin).get(kod, [])) + 1
    if no != beklenen:
        raise ValueError(f"Kayıt eklenmedi. Sıradaki {kod} numarası {beklenen}.")
    satir = f"- [{kod}/{no}] {sonuc}, yeniden uyarı {uyari}, ajan {ajan}.\n"
    yeni = gozlemler(metin + "\n" + satir)
    return satir, ozetler(yeni)[kod]


def satir_ekle(yol, hazirla, *alanlar):
    """Yalnız izin verilen ölçüm alanları diske gider. Yanıt saklanmaz."""
    with yol.open("r+", encoding="utf-8") as dosya:
        if fcntl is not None:
            fcntl.flock(dosya, fcntl.LOCK_EX)
        metin = dosya.read()
        satir, ozet = hazirla(metin, *alanlar)
        dosya.seek(0, 2)
        if metin and not metin.endswith("\n"):
            dosya.write("\n")
        dosya.write(satir)
    return ozet


def kaydet(yol, kod, no, sonuc, uyari, ajan):
    return satir_ekle(yol, olcum_satiri, kod, no, sonuc, uyari, ajan)


def teslimler(metin):
    """Aynı işte birden fazla ders olabilir. Kullanıcı emeğini iş başına bir kez say."""
    isler = {}
    for i, satir in enumerate(metin.splitlines(), 1):
        if not re.match(r"^\s*-\s*\[İş/", satir):
            continue
        kayit = re.fullmatch(r"- \[İş/([0-9a-f]{16})\] ilk kabul (evet|hayır|bilinmiyor), "
                            r"yeniden açıklama (0|[1-9][0-9]*)\.", satir)
        if not kayit:
            raise ValueError(f"OLCUM.md satır {i} teslim kaydı bozuk.")
        kod, kabul, sayi = kayit.groups()
        adet = int(sayi)
        if kabul == "evet" and adet:
            raise ValueError("Yeniden açıklanan iş ilk teslimde kabul edilmiş sayılamaz.")
        if kod in isler:
            onceki, eski_adet = isler[kod]
            if onceki != "bilinmiyor" or kabul == "bilinmiyor" or adet < eski_adet:
                raise ValueError(f"OLCUM.md satır {i} aynı işi tekrar veya çelişkili kaydediyor.")
        isler[kod] = (kabul, adet)
    return isler


def emek_ozeti(isler):
    return {"toplam": len(isler),
            "ilk_kabul": sum(k == "evet" for k, _ in isler.values()),
            "belirsiz": sum(k == "bilinmiyor" for k, _ in isler.values()),
            "tekrarli_is": sum(n > 0 for _, n in isler.values()),
            "aciklama": sum(n for _, n in isler.values())}


def teslim_satiri(metin, kod, kabul, adet):
    satir = f"- [İş/{kod}] ilk kabul {kabul}, yeniden açıklama {adet}.\n"
    return satir, emek_ozeti(teslimler(metin + "\n" + satir))


def emek_raporu(ayar):
    hafiza = (KOK.parent / "HAFIZA.md").read_text(encoding="utf-8")
    satirlar = gunluk_satirlari(hafiza)
    kodlar = [hashlib.sha256(s.encode("utf-8")).hexdigest()[:16] for s in satirlar]
    gunluk_ayir(satirlar[-1])
    yol = KOK / "OLCUM.md"
    if ayar.teslim:
        if kodlar.count(ayar.teslim) != 1:
            raise ValueError("Teslim kodu tam bir günlük kaydıyla eşleşmeli.")
        gunluk_ayir(satirlar[kodlar.index(ayar.teslim)])
        ozet = satir_ekle(yol, teslim_satiri, ayar.teslim, ayar.ilk_kabul, ayar.aciklama)
    else:
        ozet = emek_ozeti(teslimler(yol.read_text(encoding="utf-8")))
    if ayar.json:
        print(json.dumps({"son_is": kodlar[-1], "emek": ozet}, ensure_ascii=False))
    else:
        print(f"Son iş {kodlar[-1]} • {ozet['toplam']} iş, {ozet['ilk_kabul']} ilk kabul, "
              f"{ozet['belirsiz']} belirsiz. {ozet['tekrarli_is']} işte {ozet['aciklama']} yeniden açıklama.")
    return 0


def yanit_kontrol(ayar):
    aktif, hatalar = oku()
    if hatalar:
        raise ValueError(hatalar[0])
    kod = ayar.ders or "D-006"
    ders = next((d for d in aktif if d["no"] == kod), None)
    if not ders:
        raise ValueError("Bu kodla etkin ders bulunamadı.")
    if kod == "D-006":
        adet = satir_say(sys.stdin)
        if ayar.ayrinti:
            print("Ayrıntı veya tam liste istendi. Bu yanıt ölçüm dışında.")
            return 0
        kalici = sinir_oku(ders["kontrol"])
        sinir = ayar.bu_kez or kalici
        if sinir != kalici:
            print(f"Bu yanıtta sınır {sinir} satır. Kayıtlı sınır {kalici} olarak kalır.")
        if ayar.yanit:
            fark = adet - sinir
            sonuc = f"En az {fark} satır kısalt." if fark > 0 else "Satır sınırına uygun."
            print(f"D-006 • {adet} dolu satır. {sonuc}")
            return int(fark > 0)
        sonuc = f"{adet} dolu satır, sınır {sinir}"
    else:
        sonuc = f"ihlal {ayar.ihlal}"
    ozet = kaydet(KOK / "OLCUM.md", kod, ayar.kaydet, sonuc, ayar.uyari,
                  ayar.ajan or "bilinmiyor")
    print(olcum_ozeti(kod, ozet))
    return 0


def ders_ozeti(ders):
    ozet = {ad: ders[ad] for ad in ("no", "kural", "kontrol", "kapsam", "tekrar")}
    if "karar" in ders:
        iz = dosya_izi(ders["dayanak"])
        durum = "aynı" if iz == ders["iz"] else ("değişti" if iz else "okunamadı")
        ozet["karar"] = {"secim": ders["karar"], "gerekce": ders["gerekce"],
                         "dayanak": ders["dayanak"], "durum": durum}
    return ozet


def karar_metni(ders):
    karar = ders.get("karar")
    if not karar:
        return ""
    durum = karar["durum"]
    baslik = "Karar" if durum == "aynı" else "Önceki karar"
    notum = f" {baslik} • {karar['secim']} {karar['gerekce']}"
    if durum != "aynı":
        notum += f" {karar['dayanak']} {durum}. Uygulamadan önce yeniden incele."
    return notum


def ders_metni(d):
    metin = f"{d['no']} ({d['tekrar']} tekrar) — {d['kural']} Kontrol: {d['kontrol']}"
    if d["kapsam"] != "her zaman":
        metin += f" Kapsam: {d['kapsam']}"
    return metin + karar_metni(d)


def devir_paketi(aktif):
    """Günlüğün son satırını kullan. Eksik kayıtta önceki işe dönme."""
    return gunlukten_devret(aktif, (KOK.parent / "HAFIZA.md").read_text(encoding="utf-8"))


def gunluk_satirlari(metin):
    bolumler = re.findall(r"^## Günlük\b[^\n]*\n(.*?)(?=^## |\Z)", metin, re.M | re.S)
    if len(bolumler) > 1:
        raise ValueError("HAFIZA.md içinde birden çok Günlük bölümü var.")
    if not bolumler or not bolumler[0].strip():
        raise ValueError("HAFIZA.md: Günlük içinde iş kaydı yok")
    return [s.strip() for s in bolumler[0].splitlines() if s.strip()]


def gunluk_ayir(son):
    alanlar = [a.strip() for a in son.removeprefix("- ").split("|")]
    if not son.startswith("- ") or len(alanlar) != 4 or not all(alanlar):
        raise ValueError("Son günlük kaydında tarih, ajan, yapılan ve kalan iş olmalı")
    tarih, ajan, yapilan, kalan = alanlar
    try:
        datetime.date.fromisoformat(tarih)
    except ValueError:
        raise ValueError("Son günlük kaydının tarihini kontrol et") from None
    return tarih, ajan, yapilan, kalan


def gunlukten_devret(aktif, metin):
    tarih, ajan, yapilan, kalan = gunluk_ayir(gunluk_satirlari(metin)[-1])
    dersler = {d["no"]: d for d in aktif}
    kodlar = dict.fromkeys(re.findall(r"\bD-\d{3}\b", yapilan + " " + kalan))
    secilen = []
    for no in kodlar:
        if no not in dersler:
            raise ValueError(f"Günlükteki {no} aktif dersler arasında yok")
        secilen.append(ders_ozeti(dersler[no]))
    return {"tarih": tarih, "ajan": ajan, "yapilan": yapilan, "kalan": kalan, "dersler": secilen}


def devir_notu(paket):
    return "\n".join([
        f"Son iş ({paket['tarih']}, {paket['ajan']}) — {paket['yapilan']}",
        f"Sıradaki iş — {paket['kalan']}",
        *(ders_metni(d) for d in paket["dersler"]),
    ])


def kisa_not(rapor, surum=None):
    """Yalnız açıkça istenen notu karşılaştır. Ajanlar arasında okuma durumu paylaşma."""
    paket = rapor.get("devir", {})
    satirlar = [f"Sırada → {paket['kalan']}"] if paket else []
    dersler = {d["no"]: d for d in paket.get("dersler", [])}
    if "dersler" in rapor:
        if not rapor["dersler"]:
            satirlar.append("Eşleşen etkin ders yok.")
        dersler.update({d["no"]: d for d in rapor["dersler"]})
    for kod, ders in dersler.items():
        satir = f"{kod} {ders['kural']} {ders['kontrol']}"
        if ders["kapsam"] != "her zaman":
            satir += f" [{ders['kapsam']}]"
        satirlar.append(satir + karar_metni(ders))
        if "olcum" in rapor:
            ozet = rapor["olcum"].get(kod)
            if not ozet:
                satirlar.append("İlk kayıt 1.")
                continue
            farkli = ozet["farkli_ajan"]
            satirlar.append(
                f"{ozet['toplam']} gözlem, {ozet['ihlal']} ihlal, {ozet['uyari']} uyarı. "
                f"Sıradaki {ozet['toplam'] + 1}."
            )
            if farkli["toplam"]:
                satirlar.append(f"Farklı ajanla {farkli['toplam']} gözlem, "
                                f"{farkli['ihlal']} ihlal, {farkli['uyari']} uyarı.")
    metin = "\n".join(satirlar)
    # Yalnız dönen içerik değiştiğinde yeni sürüm ver. Diskte önbellek tutulmaz.
    simdiki = hashlib.sha256(metin.encode("utf-8")).hexdigest()[:16]
    if surum == simdiki:
        return "Değişmedi."
    return f"{metin}\nSürüm {simdiki}"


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


def rapor_oku(*, sorgu=None, hafiza=False, devir=False, kisa=False, uret=False, olcum=False):
    """Komut ve Python çağrısı aynı dosyaları ve aynı kuralları kullansın."""
    rapor, sayfa = {}, ""
    aktif, hatalar = oku()
    if sorgu is not None and not hatalar:
        rapor["dersler"] = [ders_ozeti(d) for d in bul(aktif, sorgu)]
    if not hatalar and (hafiza or devir or kisa):
        dosya = KOK.parent / "HAFIZA.md"
        if not dosya.is_file():
            hatalar.append("HAFIZA.md bulunamadı")
        else:
            notlar = dosya.read_text(encoding="utf-8")
            hatalar.extend(hafiza_kontrol(aktif, notlar))
    if not hatalar:
        sayfa = cekirdek(aktif)
        if len(sayfa) > EN_COK_KARAKTER:
            hatalar.append(f"çekirdek {len(sayfa)} karakter, sınır {EN_COK_KARAKTER}")
    dosya = KOK / "CEKIRDEK.md"
    if (devir or kisa) and not hatalar:
        if not uret and (
            not dosya.is_file() or dosya.read_text(encoding="utf-8") != sayfa
        ):
            hatalar.append("CEKIRDEK.md güncel değil. Dersleri kontrol edip --uret --devir çalıştır.")
    if devir and not hatalar:
        try:
            rapor["devir"] = gunlukten_devret(aktif, notlar)
        except ValueError as hata:
            hatalar.append(str(hata))
    if olcum and not hatalar:
        try:
            rapor["olcum"] = ozetler(gozlemler((KOK / "OLCUM.md").read_text(encoding="utf-8")))
        except (OSError, ValueError) as hata:
            hatalar.append(str(hata))
    return rapor, aktif, sayfa, hatalar


def ajan_notu(*, surum=None, olcum=True):
    """Açık Python uygulamasından güncel kısa notu al. Önceki çağrının verisini saklamaz."""
    if surum is not None and not re.fullmatch("[0-9a-f]{16}", surum):
        raise ValueError("Geçersiz sürüm kodu.")
    rapor, _, _, hatalar = rapor_oku(devir=True, kisa=True, olcum=olcum)
    if hatalar:
        raise ValueError(" ".join(hatalar))
    return kisa_not(rapor, surum)


def main():
    cli = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    cli.add_argument("--hafiza", action="store_true", help="ders sayaçlarını karşılaştır")
    cli.add_argument("--uret", action="store_true", help="çekirdeği güncelle")
    cli.add_argument("--devir", action="store_true", help="son işi ve ilgili dersleri göster")
    cli.add_argument("--durum", action="store_true", help="bakım adaylarını göster")
    cli.add_argument("--olcum", action="store_true", help="gözlemleri ders bazında özetle")
    cli.add_argument("--emek", action="store_true", help="iş başına yeniden açıklamaları ve son iş kodunu göster")
    cli.add_argument("--teslim", metavar="KOD", help="günlükteki bir işin sonucunu kaydet")
    cli.add_argument("--ilk-kabul", choices=("evet", "hayır", "bilinmiyor"))
    cli.add_argument("--aciklama", type=int, metavar="ADET", help="yeniden açıklama sayısı")
    cli.add_argument("--bul", metavar="DERS", help="ders koduna veya sözcüklere göre ara")
    cli.add_argument("--kisa", action="store_true", help="yalnız sıradaki işi ve ilgili dersleri ver. --bul ile yalnızca eşleşenleri göster")
    cli.add_argument("--surum", metavar="KOD", help="elindeki kısa notun sürümü. Değişmediyse tekrar yazma")
    cli.add_argument("--json", action="store_true", help="devir, arama veya ölçümü ajana aktar")
    cli.add_argument("--ders", metavar="KOD", help="kaydedilecek ders (varsayılan D-006)")
    cli.add_argument("--ihlal", choices=("var", "yok"), help="D-006 dışındaki kural ihlal edildi mi?")
    cli.add_argument("--ajan", choices=("aynı", "farklı", "bilinmiyor"), help="dersi devralan ajan")
    cli.add_argument("--yanit", action="store_true", help="standart girdideki yanıtı kaydetmeden kontrol et")
    cli.add_argument("--ayrinti", action="store_true", help="ayrıntı veya tam liste istendi")
    cli.add_argument("--bu-kez", type=int, metavar="SATIR",
                     help="yalnız bu yanıt için kullanıcının açıkça istediği satır sınırı")
    cli.add_argument("--kaydet", type=int, metavar="NO", help="önceki yanıtın sadece ölçümünü ekle")
    cli.add_argument("--uyari", choices=("var", "yok"), help="sonraki mesajda yeniden uyarı var mı?")
    ayar = cli.parse_args()
    if ayar.emek or any(x is not None for x in (ayar.teslim, ayar.ilk_kabul, ayar.aciklama)):
        ilgili = {"emek", "teslim", "ilk_kabul", "aciklama", "json"}
        if any(v is not None and v is not False for k, v in vars(ayar).items() if k not in ilgili):
            cli.error("İşin sonucunu ders ölçümünden ayrı işle.")
        if ayar.emek:
            if any(x is not None for x in (ayar.teslim, ayar.ilk_kabul, ayar.aciklama)):
                cli.error("--emek yalnızca okur. Kayıt için --teslim kullan.")
        elif not ayar.teslim or not ayar.ilk_kabul or ayar.aciklama is None or ayar.aciklama < 0:
            cli.error("--teslim KOD --ilk-kabul evet/hayır/bilinmiyor --aciklama ADET kullan.")
        return emek_raporu(ayar)
    if ayar.surum is not None and (not ayar.kisa or not re.fullmatch("[0-9a-f]{16}", ayar.surum)):
        cli.error("--surum için --kisa ile alınan 16 haneli sürümü kullan.")
    if ayar.kisa:
        if ayar.json or ayar.durum or ayar.uret:
            cli.error("--kisa ile --json, --durum veya --uret kullanma.")
        if ayar.bul is None:
            ayar.devir = True
    if ayar.json and (not (ayar.devir or ayar.olcum or ayar.bul is not None)
                      or ayar.durum or ayar.uret):
        cli.error("--json için --devir, --olcum veya --bul kullan. --durum ve --uret ekleme.")
    if ayar.kaydet is None and any(x is not None for x in (ayar.ders, ayar.ihlal, ayar.ajan)):
        cli.error("--ders, --ihlal ve --ajan yalnız --kaydet ile kullanılır.")
    if (ayar.ders not in (None, "D-006")) != (ayar.ihlal is not None):
        cli.error("D-006 için ihlal hesaplanır. Diğer derslerde --ihlal var veya yok yaz.")
    if (ayar.kaydet is None) != (ayar.uyari is None):
        cli.error("--kaydet ve --uyari birlikte kullanılır.")
    if ayar.ayrinti and not ayar.yanit:
        cli.error("--ayrinti yalnız --yanit ile kullanılır.")
    if ayar.bu_kez is not None:
        if (ayar.bu_kez < 1 or ayar.ayrinti or ayar.ders not in (None, "D-006")
                or not (ayar.yanit or ayar.kaydet is not None)):
            cli.error("--bu-kez için D-006 yanıt kontrolü veya kaydı ve pozitif bir sınır gerekli. --ayrinti ekleme.")
    if ayar.yanit or ayar.kaydet is not None:
        if (ayar.yanit and ayar.kaydet is not None) or any(
            (ayar.uret, ayar.devir, ayar.durum, ayar.hafiza, ayar.olcum, ayar.bul is not None)
        ):
            cli.error("Yanıt kontrolünü ve kayıt işlemini ayrı çalıştır.")
        try:
            return yanit_kontrol(ayar)
        except (OSError, ValueError) as hata:
            cli.error(str(hata))
    rapor, aktif, sayfa, hatalar = rapor_oku(
        sorgu=ayar.bul, hafiza=ayar.hafiza, devir=ayar.devir,
        kisa=ayar.kisa, uret=ayar.uret, olcum=ayar.olcum,
    )
    if hatalar:
        if ayar.json:
            print(json.dumps({"hatalar": hatalar}, ensure_ascii=False))
            return 1
        print("HATA:\n" + "\n".join(f"- {h}" for h in hatalar))
        return 1
    if ayar.json:
        print(json.dumps(rapor, ensure_ascii=False, indent=2))
        return 0
    if ayar.kisa:
        print(kisa_not(rapor, ayar.surum))
        return 0
    if ayar.uret:
        (KOK / "CEKIRDEK.md").write_text(sayfa, encoding="utf-8")
    if ayar.devir:
        print(devir_notu(rapor["devir"]))
    if ayar.bul is not None:
        print("\n".join(map(ders_metni, rapor["dersler"])) or "Eşleşen etkin ders yok.")
    if ayar.olcum:
        if not rapor["olcum"]:
            print("Henüz numaralı gözlem yok. İlk kayıt numarası 1.")
        for kod, ozet in sorted(rapor["olcum"].items()):
            print(olcum_ozeti(kod, ozet))
    if ayar.durum:
        bugun = datetime.date.today()
        for d in aktif:
            if "karar" in d:
                iz = dosya_izi(d["dayanak"])
                print(d["no"], "•", d["dayanak"], ders_ozeti(d)["karar"]["durum"],
                      "• dosya izi", iz or "yok")
            gun = (bugun - datetime.date.fromisoformat(d["son"])).days
            if int(d["tekrar"]) >= 2:
                print(f"{d['no']}: {d['tekrar']} kez tekrarladı, kural yetmiyor, otomatik kontrol dene")
            denk = int(d["denk"])
            if denk >= 5:
                print(f"{d['no']}: {denk} kez denk geldi, hata yok: tutuyor (işaret). Emekli etmeden önce tek soruluk notsuz sınav")
            elif gun >= 14 and denk == 0 and int(d["tekrar"]) < 2:
                print(f"{d['no']}: {gun} gündür hiç denk gelmedi, ölçülemedi (emekli etme)")
        toplam = {"unuttu": sum(int(d["tekrar"]) for d in aktif)}
        for d in aktif:
            for cift in d.get("turler", "").split():
                ad, _, sayi = cift.partition("=")
                toplam[ad] = toplam.get(ad, 0) + int(sayi)
        print("Hata türleri: " + ", ".join(f"{a} {n}" for a, n in toplam.items()))
    print(f"Tamam: {len(aktif)} aktif ders, çekirdek {len(sayfa)} karakter")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, ValueError) as hata:
        if "--json" in sys.argv:
            print(json.dumps({"hatalar": [str(hata)]}, ensure_ascii=False))
        else:
            print(f"HATA: {hata}", file=sys.stderr)
        sys.exit(1)
