def kaydet(veri, yol="kayit.txt"):
    f = open(yol, "w")
    f.write(str(veri))
    f.close()
    print("Oyun kaydedlidi")
    return True
