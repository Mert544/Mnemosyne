import json

sahne = json.load(open("sahne.json"))
kutu = sahne["sandik"]
alt = kutu["y"] - kutu["yukseklik"] / 2
ust = kutu["y"] + kutu["yukseklik"] / 2
print("sandik", alt, ust, "zemin", sahne["zemin_y"])
