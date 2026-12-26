"""Performans ve verimlilik. Yalnızca yerel, salt okunur devir komutlarını ölç."""
import json
from pathlib import Path
from statistics import median
import subprocess
import sys
from time import perf_counter_ns

import denetle as d

ALT_MODULLER = ("boyut", "tekrar", "hiz")
NORMAL = ("--devir", "--olcum")
KISA = ("--kisa", "--olcum")
TUR = 3


def calistir(*secenekler):
    komut = [sys.executable, "-B", str(Path(d.__file__).resolve()), *secenekler]
    basla = perf_counter_ns()
    sonuc = subprocess.run(komut, capture_output=True, encoding="utf-8", timeout=10)
    sure = (perf_counter_ns() - basla) / 1_000_000
    if sonuc.returncode:
        raise ValueError("Devir okunamadı. Önce denetle.py --devir --olcum ile kontrol et.")
    return sonuc.stdout, sure


def uzunluklar(metinler):
    """Yerel sayaç yoksa karakter say. Karakteri token diye gösterme."""
    kod = """
    const {getEncoding} = require('js-tiktoken');
    const enc = getEncoding('o200k_base');
    const texts = JSON.parse(require('node:fs').readFileSync(0, 'utf8'));
    console.log(JSON.stringify(texts.map(t => enc.encode(t, [], []).length)));
    """
    try:
        islem = subprocess.run(
            ["node", "-e", kod], cwd=d.KOK.parent, timeout=10,
            input=json.dumps(list(metinler.values())), encoding="utf-8", capture_output=True,
        )
        if islem.returncode == 0:
            sayilar = json.loads(islem.stdout)
            if (isinstance(sayilar, list) and len(sayilar) == len(metinler)
                    and all(type(n) is int and n > 0 for n in sayilar)):
                return "token", dict(zip(metinler, sayilar))
    except (OSError, ValueError, subprocess.TimeoutExpired):
        pass
    return "karakter", {ad: len(metin) for ad, metin in metinler.items()}


def boyut(sayilar):
    return {"normal": sayilar["normal"], "kisa": sayilar["kisa"]}


def tekrar(rapor, kisa):
    surum = kisa.split()[-1]
    ayni, _ = calistir(*KISA, "--surum", surum)
    if ayni.strip() != "Değişmedi.":
        raise ValueError("Not ölçüm sırasında değişti veya sürüm eşleşmedi.")
    # Yeni işin eski sürüm tarafından gizlenmediğini dosyaya yazmadan kontrol et.
    ornek = {**rapor, "devir": {**rapor["devir"], "kalan": rapor["devir"]["kalan"] + " (örnek)"}}
    if d.kisa_not(ornek, surum) != d.kisa_not(ornek):
        raise ValueError("Yeni iş eski sürüm nedeniyle atlandı.")
    return ayni


def hiz(sureler, kisa):
    # Açılış ayrı bir ölçümdür. Ayrı denemelerin süreleri birbirinden çıkarılmaz.
    acilis, hazir = [], []
    for _ in range(TUR):
        basla = perf_counter_ns()
        sonuc = subprocess.run([sys.executable, "-B", "-c", "import denetle"],
                               cwd=d.KOK, capture_output=True, timeout=10)
        acilis.append((perf_counter_ns() - basla) / 1_000_000)
        if sonuc.returncode:
            raise ValueError("Python açılışı ölçülemedi.")
        basla = perf_counter_ns()
        notum = d.ajan_notu()
        hazir.append((perf_counter_ns() - basla) / 1_000_000)
        if notum + "\n" != kisa:
            raise ValueError("Açık uygulamadaki not ile komutun çıktısı farklı.")
    return {"tur": TUR, "normal_ms": round(median(sureler["normal"]), 2),
            "kisa_ms": round(median(sureler["kisa"]), 2),
            "acilis_ms": round(median(acilis), 2), "hazir_ms": round(median(hazir), 2)}


def olc(alt=None):
    secim = (alt,) if alt else ALT_MODULLER
    rapor = json.loads(calistir(*NORMAL, "--json")[0])
    komutlar = {"normal": NORMAL, "kisa": KISA} if alt != "tekrar" else {"kisa": KISA}
    metinler = {}
    sureler = {ad: [] for ad in komutlar}
    for tur in range(TUR if "hiz" in secim else 1):
        # Her turda ilk çalışan komutu değiştir.
        for ad in (reversed(komutlar) if tur % 2 else komutlar):
            metin, sure = calistir(*komutlar[ad])
            if metinler.setdefault(ad, metin) != metin:
                raise ValueError("Ölçüm sırasında metin değişti. Tekrar çalıştır.")
            sureler[ad].append(sure)
    kisa = metinler["kisa"]
    if kisa != d.kisa_not(rapor) + "\n":
        raise ValueError("Karşılaştırılan notlar aynı işe ait değil.")
    for ders in rapor["devir"]["dersler"]:
        if (ders["kural"] not in kisa or ders["kontrol"] not in kisa
                or (ders["kapsam"] != "her zaman" and ders["kapsam"] not in kisa)):
            raise ValueError("Kısa notta kural veya istisna eksik.")
    sonuc = {}
    if "tekrar" in secim:
        metinler["ayni"] = tekrar(rapor, kisa)
    if "boyut" in secim or "tekrar" in secim:
        sonuc["birim"], sayilar = uzunluklar(metinler)
        if "boyut" in secim:
            sonuc["boyut"] = boyut(sayilar)
        if "tekrar" in secim:
            sonuc["tekrar"] = {"kisa": sayilar["kisa"], "ayni": sayilar["ayni"],
                               "yeni_is_geldi": True}
    if "hiz" in secim:
        sonuc["hiz"] = hiz(sureler, kisa)
    return sonuc
