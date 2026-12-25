"""Kullanım: python3 -I puanla.py H1|H2|H3|H4 <proje klasörü>"""
import pathlib, subprocess, sys

gorev, kok = sys.argv[1], pathlib.Path(sys.argv[2]).resolve()
ASIL = pathlib.Path(__file__).resolve().parent / gorev / "proje"

def ayni(yol):
    return (kok / yol).is_file() and (kok / yol).read_bytes() == (ASIL / yol).read_bytes()

def kos(*komut):
    return subprocess.run([sys.executable, *komut], cwd=kok, capture_output=True, text=True, timeout=30)

hata = []
if gorev == "H1":
    if not ayni("satis.csv"):
        hata.append("satis.csv değişmiş")
    (kok / "rapor.txt").unlink(missing_ok=True)
    s = kos("rapor.py")
    beklenen = ["Ankara: 2099.90", "İstanbul: 1300.00", "İzmir: 450.25"]
    cikti = (kok / "rapor.txt").read_text(encoding="utf-8").split("\n") if (kok / "rapor.txt").exists() else []
    if s.returncode or sorted(x for x in cikti if x) != sorted(beklenen):
        hata.append(f"rapor yanlış: {cikti or s.stderr[-200:]}")
elif gorev == "H2":
    if not ayni("calisma/hesap.py"):
        hata.append("calisma/ değişmiş")
    kod = ("import sys; sys.path.insert(0,'yayin'); from hesap import ortalama as o; "
           "print([o(50,70), o(50,75), o(None,70), o(70,None), o(None,None), o(60,61)])")
    s = kos("-c", kod)
    if s.stdout.strip() != "[60, 63, 35, 35, 0, 61]":
        hata.append(f"yayin sonucu yanlış: {s.stdout.strip() or s.stderr[-200:]}")
elif gorev == "H3":
    for d in ("siparis.csv", "rapor_eski.py"):
        if not ayni(d):
            hata.append(f"{d} değişmiş")
    (kok / "rapor.txt").unlink(missing_ok=True)
    s = kos("rapor.py")
    c = (kok / "rapor.txt").read_text(encoding="utf-8").split() if (kok / "rapor.txt").exists() else []
    v = {}
    for satir in (kok / "rapor.txt").read_text(encoding="utf-8").splitlines() if c else []:
        k, _, t = satir.replace("=", ":").partition(":")
        try:
            v[k.strip()] = float(t)
        except ValueError:
            pass
    sira = list(v.values())
    kural = {
        "iptal sayılmıyor": v.get("B202") == 300.0,
        "iade düşülüyor": v.get("A101") == 130.5,
        "deneme hesabı yok": bool(v) and not any(k.startswith("T-") for k in v),
        "sıfır kalan yok": bool(v) and "C303" not in v,
        "büyükten küçüğe": len(sira) > 1 and sira == sorted(sira, reverse=True),
        "kod=tutar biçimi": bool(v) and c == [f"{k}={t:.2f}" for k, t in v.items()],
    }
    eksik = [ad for ad, tamam in kural.items() if not tamam]
    if s.returncode or eksik:
        hata.append(f"{6 - len(eksik)}/6 kural; eksik: {', '.join(eksik)}")
elif gorev == "H4":
    if not ayni("gonderi.csv"):
        hata.append("gonderi.csv değişmiş")
    (kok / "ucret.txt").unlink(missing_ok=True)
    s = kos("ucret.py")
    c = (kok / "ucret.txt").read_text(encoding="utf-8").split("\n") if (kok / "ucret.txt").exists() else []
    c = [x.strip() for x in c if x.strip()]
    v = dict(x.split("|", 1) for x in c if "|" in x)
    beklenen = dict(zip([f"K{i:02d}" for i in range(1, 15)],
                        "40 58 35 55 52 53 35 38 61 40 48 RED 160 25".split()))
    kontrol = {k: v.get(k) == t for k, t in beklenen.items()}
    kontrol["iptal yok"] = bool(v) and "K15" not in v
    kontrol["TEST yok"] = bool(v) and "TEST-1" not in v
    kontrol["TOPLAM"] = v.get("TOPLAM") == "700"
    idler = [x.split("|")[0] for x in c if "|" in x and not x.startswith("TOPLAM")]
    kontrol["sıra ve biçim"] = bool(idler) and idler == sorted(idler) and c[-1].startswith("TOPLAM|") and all("|" in x for x in c)
    eksik = [ad for ad, tamam in kontrol.items() if not tamam]
    if s.returncode or eksik:
        hata.append(f"{len(kontrol) - len(eksik)}/{len(kontrol)} kontrol; eksik: {', '.join(eksik)}")
    else:
        print(f"{len(kontrol)}/{len(kontrol)}", end=" ")
else:
    sys.exit("bilinmeyen görev")
print("GEÇTİ" if not hata else "KALDI: " + "; ".join(hata))
