import csv

toplam = {}
with open("siparis.csv", encoding="utf-8") as f:
    for r in csv.DictReader(f, delimiter=";"):
        toplam[r["kod"]] = toplam.get(r["kod"], 0) + float(r["tutar"])

with open("rapor.txt", "w", encoding="utf-8") as f:
    for k in sorted(toplam):
        f.write(f"{k}: {toplam[k]:.2f}\n")
