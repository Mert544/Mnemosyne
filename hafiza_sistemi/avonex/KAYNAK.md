# AvenoxBeyin'den alınanlar (2026-12-24)

Depo: https://github.com/avenoxai/avenoxbeyin (MIT, Copyright (c) 2026 Avenox)
İncelenen hal: 9943e8c0 (sürüm 3.33.0). Kod kopyalanmadı ve çalıştırılmadı; yalnız fikir alındı.
İncelenen: README, başlangıç şablonu, açılış kancası, ek paketlerin açıklamaları. Betiklerin tamamı denetlenmedi.

## Alınan
- Silme kapısı: silmeden önce kullanıcının cümlesini alıntıla (D-008 kontrolü).
- Kanıt denetçisi: "yakaladim" demek için kanıt şart (denetle.py, `kanit` satırı).
- Geçiştirme denetçisi: arızayı nedensiz kapatma (D-010).

## Alınmayan
- Motorun tamamı (Obsidian klasörü + Python): kullanıcının bilgisayarında kurulur; bizim düzen proje hafızasında yaşıyor.
- Kanca betikleri (silme kapısı, kesin sınırlar): yalnız bilgisayardaki Claude Code'da çalışır. Aynı hata iki kez tekrarlanırsa yeniden bak.

## İkinci bakış (2026-12-25, a82a6bc, sürüm 3.34.0)
Yalnız okundu: README, 3.34.0 sürüm notu, kanıt denetçisi, şablon CLAUDE.md ve beyin skill'inin düzeltme kısımları, RUNTIME.md "düzeltme sinyali", GLOBAL-BRIDGE ve Kapı girişleri. Kod çalıştırılmadı.

Onlarda olup bizde olmayan (ana hedefe göre):
1. Kaçan düzeltme sinyali: kullanıcının "hayır", "öyle değil", "bundan sonra" gibi sözünü kanca not eder; kural dosyası değişmediyse sonraki oturum uyarılır (RUNTIME.md).
2. Kapı / global köprü: aynı hafıza başka proje klasörlerine ve istemcilere de açılır. Bizim çekirdek yalnız bu projede kendiliğinden yüklenir; temiz alt ajan almıyor (ölçüldü).
3. Kanıt denetçisi: "yapılması unutulan" işi iş bitiminde kanıt arayarak yakalar. Yalnız bilgisayardaki istemcide çalışır.

Bizde olup incelenen dosyalarda görülmeyen: derslerin notlu/notsuz sınavı ve zarar soruları, tekrar sayacı, 15 ders / 2500 karakter sınırı ve emeklilik, kurulum gerektirmemesi.

Öneri sırası: (1) günlük bakıma kaçan düzeltme taraması, (2) çekirdeği devir metnine ve değişince gerçek projeye ulaştırmak, (3) kanıt denetçisi, yalnız gerçek bilgisayar projesinde aynı hata sürerse. Hiçbiri kurulmadı.
