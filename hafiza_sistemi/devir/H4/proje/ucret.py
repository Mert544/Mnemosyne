import csv

with open("gonderi.csv", encoding="utf-8") as f, open("ucret.txt", "w", encoding="utf-8") as c:
    for r in csv.DictReader(f, delimiter=";"):
        c.write(f"{r['id']} {35}\n")
