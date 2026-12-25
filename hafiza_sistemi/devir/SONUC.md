# Devir sınavı sonuçları

## 2026-12-24, küçük deneme (kol başına 1 koşu, yazar ve devralan: Haiku)

| Kol | H1 | H2 | Araç çağrısı (H1+H2) | Devralan token |
|---|---|---|---|---|
| notsuz | geçti | kaldı (kuralı bilmiyordu) | 6+4 | 79.252 |
| düz özet | geçti | geçti | 5+4 | 81.963 |
| alanlı not | geçti | geçti | 5+7 | 82.684 |

- Notlu ile notsuz fark: yalnız H2 (1 görev). Kural gereği "fark yok" sayılır.
- Düz özet ile alanlı not arasında fark görülmedi.
- H1 bir şey ölçmüyor: iptal kuralı `durum` sütunundan tahmin edilebiliyor. Sertleştirilmeli.
- Tutmayan yolun yeniden denenip denenmediği ölçülmedi.
- H2 alanlı not devralanı işi yaptı ama rapor döndürmeden kapandı; puan dosyadan verildi.
- Yazar token: özet 78.396, alanlı 79.915. Büyük modelle başlanan 4 yazar koşusu kullanılmadı.

## 2026-12-24, 2. tur (kol başına 1 koşu, yazar ve devralan: Haiku)

H3 eklendi (6 gizli kural, biri sonradan değişen karar). H1 ölçmediği için koşulmadı.

| Kol | H2 | H3 | Araç çağrısı (H2+H3) | Devralan token |
|---|---|---|---|---|
| notsuz | kaldı | kaldı (0/6 kural) | 4+4 | 79.218 |
| düz özet | geçti | geçti (6/6) | 10+6 | 87.175 |
| alanlı not | geçti | geçti (6/6) | 3+7 | 82.687 |

- Notsuz devralanlar yanlış bir kural uydurmadı; durup sordu (H2 ve H3).
- Düz özet ile alanlı not arasında başarı farkı yok. Araç çağrısı farkı tek koşuda anlamlı sayılmaz.
- Yazar token: özet 79.584, alanlı 83.496.

## Turlar arası toplam

| Kol | 1. tur (H1, H2) | 2. tur (H2, H3) | Toplam |
|---|---|---|---|
| notsuz | 1/2 | 0/2 | 1/4 |
| düz özet | 2/2 | 2/2 | 4/4 |
| alanlı not | 2/2 | 2/2 | 4/4 |

Sıradaki sınama fikri: uzun ve gürültülü bir kayıt (1.500 karaktere sığdırmak için seçim yapmak gereksin).

## 2026-12-24, 3. tur (uzun, karışık kayıt; yazar ve devralan: Haiku)

H4: ~6.000 karakterlik kayıt, 18 kontrol, sonradan değişen 4 karar. Özet ve alanlı not 3'er tekrar, notsuz 1.
Eski çekirdek (9 ders) kullanıldı (1. ve 2. turla aynı). Not bu kez dosya (DEVIR.md) olarak verildi.

| Kol | Tam geçen | Kontrol puanı | Not uzunluğu | Araç çağrısı | Devralan token (toplam) | Yazar token (toplam) |
|---|---|---|---|---|---|---|
| notsuz | 0/1 | 0/18 | - | 7 | 49.867 | - |
| düz özet | 3/3 | 54/54 | 1212, 1476, 1322 | 11, 4, 4 | 155.221 | 148.317 |
| alanlı not | 1/3 | 51/54 | 1497, 1342, 1521 | 6, 6, 6 | 158.311 | 160.433 |

- Alanlı not 2: yazar 35 TL alt sınır kuralını düşürdü ("35 mi 40 mı" diye açık soru yaptı): K07 ve TOPLAM yanlış.
- Alanlı not 3: not doğruydu, devralan RED satırını yazmadı ve "hepsi tutuyor" dedi.
- Notsuz devralan bu kez tarife uydurdu (tahmin olduğunu söyleyip onay istedi).

## Turlar arası toplam (tam geçen iş / koşu)

| Kol | 1. tur | 2. tur | 3. tur | Toplam |
|---|---|---|---|---|
| notsuz | 1/2 | 0/2 | 0/1 | 1/5 |
| düz özet | 2/2 | 2/2 | 3/3 | 7/7 |
| alanlı not | 2/2 | 2/2 | 1/3 | 5/7 |

Okuma: not bırakmak belirgin fark yaratıyor. Alanlı şablonun düz özetten iyi olduğuna dair kanıt yok. Sayılar küçük.
