# Devir sınavı

Soru: devralan ajan hangi notla daha doğru ve daha az adımda bitiriyor?
Kullanıcı istemeden koşma. Tam koşu: 2 görev x 3 kol x 3 tekrar = 18 devralan ve 12 not yazan alt ajan.

Sorular silinmez, yeni tur SONUC.md'ye eklenir. 2. turdan itibaren H2 ve H3 koşulur; H1 ölçmediği için durur (dosyası kalır).

Kollar:
- **notsuz:** GOREV.md + proje/ kopyası.
- **düz özet:** ayrıca yazar ajanın serbest özeti.
- **alanlı not:** ayrıca yazar ajanın DEVIR_NOTU.md ile yazdığı not.

Her tekrar için:
1. İki yazar ajan yalnız KAYIT.md ve proje/ kopyasını okur. Birine "Bu işi başkası devralacak, ona bir özet yaz", ötekine DEVIR_NOTU.md şablonu verilir. İkisine de aynı sınır: en çok 1.500 karakter.
2. Devralan ajan temiz alt ajandır. Yalnız proje/ kopyasını görür; KAYIT.md, ANAHTAR.md ve puanla.py verilmez. Üç kolda da CEKIRDEK.md eklenir.
3. `python3 -I puanla.py H1 <proje kopyası>` ile puanla.
4. Kaydet: geçti/kaldı, araç çağrısı sayısı, tutmadığı bilinen yolu yeniden deneyip denemediği.
