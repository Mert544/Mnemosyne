import csv

def ad(s):
    return s.replace("İ", "i").replace("I", "ı").lower().replace("i", "İ", 1) if s[0] in "iİ" else s.capitalize()

toplam = {}
with open("satis.csv", encoding="utf-8") as f:
    for r in csv.DictReader(f, delimiter=";"):
        s = ad(r["sehir"])
        toplam[s] = toplam.get(s, 0) + float(r["tutar"])

with open("rapor.txt", "w", encoding="utf-8") as f:
    for s in sorted(toplam):
        f.write(f"{s}: {toplam[s]:.2f}\n")
