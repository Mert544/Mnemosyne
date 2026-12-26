# Ders defteri (tek kaynak)

Alanlar: kural, kontrol, kapsam (ne zaman geçerli; her yerde geçerliyse "her zaman"), kaynak, tekrar (kullanıcı aynı kusuru ayrı bir olayda yine gördü; aynı olaya art arda sözler tek sayılır, ortada kusur yokken ilke hatırlatması sayılmaz; her tekrar için kaynak'ta bir kayıt durur), yakaladi (kontrol teslimden önce kusur buldu), denk (son hatadan beri o durum kaç kez yaşandı ve hata çıkmadı; tekrar artınca 0 olur), son (son değiştiği gün).
yakaladi 0'dan büyükse bir de kanit satırı ister: neyle görüldü (diff, ekran görüntüsü, test çıktısı).
Durum: aktif | emekli.
İsteğe bağlı etiket satırına görevi anlatan sözcük köklerini boşlukla ayırarak yaz. Her kök bir kez sayılır.
Karar aktarılacaksa karar, gerekce, dayanak ve iz birlikte yazılır. Gerekçeye yalnızca paylaşılabilir kısa bulguyu yaz. Dosyanın güncel izini ancak kontrolü gerçekten yaptıktan sonra kaydet.

## D-001 | aktif
etiket: test dene sına doğrula çalıştır
kural: Denemeden "düzeldi" deme.
kontrol: Koşmadıysan "değiştirdim, test bekliyor" yaz.
kapsam: koşup geçtiğini gördüysen açıkça "çalışıyor" de.
kaynak: 2026-12-23 ekip dersi: "düzeldi" denen iş testte düzelmemiş çıktı.
tekrar: 0
yakaladi: 0
denk: 1
son: 2026-12-24

## D-002 | aktif
etiket: görsel ekran düğme buton resim telefon mobil dokun tasarım arayüz
kural: Görsel işte resme bakmadan "bitti" deme; düzeltmenin çevresine ve benzerlerine de bak.
kontrol: Yakından ve uzaktan bak. Bağlı ve benzer parçaları kontrol et. Düğmeleri dar ekranda da dene.
kapsam: görsel çıktılı işler.
karar: X1 ve X2’de simge ve yazının dokunma alanını birleştir.
gerekce: Telefonda yazıya dokununca durak seçilemiyordu. Dört ekran boyutunda seçim geçti.
dayanak: METRO.html
iz: 934b2247278623e2
kaynak: kullanıcı düzeltmesi, 2026-12-24; kullanıcı düzeltmesi, 2026-12-25.
tekrar: 1
yakaladi: 2
denk: 0
kanit: Başka bir projenin raporunda bir görsel kusur yakalandı (burada görülmedi). METRO.html dar ekran denemesinde son iki durağın seçim sorunu bulundu. Dokunma alanı genişletilince dört ekran boyutunda seçim geçti.
son: 2026-12-26

## D-003 | aktif
etiket: izin izni onay yetki
kural: Karara bağlanmış şeyi ve izin verilen iş türünü yeniden sorma.
kontrol: Önce bu iş için verilen izne bak. İzin işi kapsıyorsa devam et.
kapsam: silme ve geri alınamaz adım yine sorulur.
kaynak: kullanıcı düzeltmesi, 2026-12-23; kullanıcı düzeltmesi, 2026-12-25; kullanıcı düzeltmesi, 2026-12-25; kullanıcı düzeltmesi, 2026-12-25.
tekrar: 3
yakaladi: 0
denk: 17
son: 2026-12-26

## D-004 | aktif
etiket: kopya sürüm test
kural: Test ettiğin kopya, değişen kopya olsun.
kontrol: Testin hangi dosyayı yüklediğine bak; sonuca o yolu yaz.
kapsam: dosyanın birden çok kopyası olabilen testler.
kaynak: 2026-12-23 ekip dersi: test edilen kopya ile eldeki dosya farklıydı.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-005 | aktif
etiket: sahne nesne zemin yüzey yükseklik
kural: Nesneler birbirine ve yere gerçekten otursun.
kontrol: Alt yüzey ile zemin yüksekliğini sayıyla karşılaştır.
kapsam: sahneye nesne yerleştirme.
kaynak: kullanıcı düzeltmesi, 2026-12-24.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-006 | aktif
etiket: kısa türkçe yanıt cevap özet satır
kural: Türkçe, kısa yaz; sonuç ilk satırda.
kontrol: Telefonda kaydırmadan okunuyor mu (en çok 6 satır)?
kapsam: ayrıntı ya da tam liste istenirse sınır yok.
kaynak: kullanıcı düzeltmesi, 2026-12-23.
tekrar: 0
yakaladi: 0
denk: 10
son: 2026-12-26

## D-007 | aktif
etiket: kapsam hedef odak gereksiz
kural: Yalnız isteneni yap; ana hedeften sapma, gereksiz dosya ya da klasör açma.
kontrol: Diff'e ve yeni dosyalara bak; istenmeyeni geri al, fikrini ayrıca yaz.
kapsam: istek "hepsini" diyorsa hepsini yap.
kaynak: kullanıcı düzeltmesi, 2026-12-24; kullanıcı düzeltmesi, 2026-12-25; kullanıcı düzeltmesi, 2026-12-25 (proje yerine araca odaklanma).
tekrar: 2
yakaladi: 0
denk: 0
son: 2026-12-25

## D-008 | aktif
etiket: sil kaldır temizle sıfırla
kural: Silmeden önce sor.
kontrol: Silinecekleri listele, onay cümlesini aynen alıntıla; hedef onun dışındaysa sor.
kapsam: neyin silineceğini söyleyip onayladıysa yeniden sorma.
kaynak: kullanıcı düzeltmesi, 2026-12-23.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-009 | aktif
etiket: anlat açıkla basit çocuk çocuğ
kural: Kullanıcı yazılım bilmiyor; çocuğa anlatır gibi anlat.
kontrol: Terim yerine günlük benzetme; her seçeneğin ona kazancını söyle.
kapsam: ona yazarken; kod ve dosyada değil.
kaynak: kullanıcı düzeltmesi, 2026-12-24.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-010 | aktif
etiket: arıza hata bozuk aksak çök çalışmıyor
kural: Arızayı nedenini bulmadan kapatma.
kontrol: "Geçiciydi" ya da "tekrar denedim geçti" diyorsan nedenini ya da ne denediğini yaz.
kapsam: hata görülen işler.
kaynak: AvenoxBeyin geçiştirme denetçisi fikri (avonex/KAYNAK.md); kullanıcı düzeltmesi değil, henüz ölçülmedi.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-011 | aktif
etiket: oturum taşı yapıştır
kural: İşi tek yerden yürüt; kullanıcıya taşıma işi verme, gereksiz yeni oturum açıp limit harcatma.
kontrol: Kopyala-yapıştır istiyor ya da yeni oturum açıyorsan dur: var olanla kendin yapabilir misin?
kapsam: oturum ve projeler arası işler.
kaynak: kullanıcı düzeltmesi, 2026-12-25.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-25

## D-012 | aktif
etiket: saas metro durak
kural: Ajanlara SaaS araştırmasına süre koyma. Durakları bulgularla bağla.
kontrol: Her durakta soruyu, kanıtı ve bağlı durakları göster.
kapsam: Ajanlara SaaS araştırması.
kaynak: kullanıcı düzeltmesi, 2026-12-25, "bu araştırmayı bir metro ağı gibi düşün".
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-25

## D-013 | aktif
etiket: araştır arge deney bulgu kanıt
kural: Ar-Ge'de önce kayıtlı bulguya bak.
kontrol: Yeni kanıt yoksa aynı deneyi tekrarlama.
kapsam: Ar-Ge.
kaynak: 2026-12-26, "Tekrar tekrar aynı şeyleri yapmayalım".
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-26
