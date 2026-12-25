# Başka projeye taşıma (kullanıcı isteyince)

1. Sınavda işe yaradığı görülen dersleri al; o projeye uymayanları bırak.
2. Claude projesinde: CEKIRDEK.md içeriğini proje hafızasındaki MEMORY.md'nin başına koy.
3. Bilgisayardaki klasörde: CEKIRDEK.md'yi klasöre koy ve CLAUDE.md'ye tek satır ekle: `@yol/CEKIRDEK.md`
   - Bu satır dosyayı oturum açılırken kendiliğinden yükler; "önce şunu oku" cümlesinden sağlamdır.
   - Yolda ters bölü değil `/` kullan.
4. Yine de atlanan kontrol olursa: Claude Code "Stop" hook'u, kontrol yapılmadan bitirmeyi engelleyebilir. Windows'ta önce küçük bir denemeyle doğrula.

Kaynak: https://code.claude.com/docs/en/memory ve https://code.claude.com/docs/en/hooks

## Düzen neden böyle (kaynaklar)
- "Ders işe yarıyor" demek yetmez, ölçmek gerekir: https://arxiv.org/html/2610.18427
- Dersleri baştan yazmak yerine tek tek eklemek ayrıntı kaybını önler: https://www.alphaxiv.org/abs/2510.04618
