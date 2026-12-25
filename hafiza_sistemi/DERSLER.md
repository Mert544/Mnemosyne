# Ders defteri (tek kaynak)

Alanlar: kural, kontrol, kapsam (ne zaman geçerli; her yerde geçerliyse "her zaman"), kaynak, tekrar (kullanıcı aynı kusuru ayrı bir olayda yine gördü; aynı olaya art arda sözler tek sayılır, ortada kusur yokken ilke hatırlatması sayılmaz; her tekrar için kaynak'ta bir kayıt durur), yakaladi (kontrol teslimden önce kusur buldu), denk (son hatadan beri o durum kaç kez yaşandı ve hata çıkmadı; tekrar artınca 0 olur), son (son değiştiği gün).
yakaladi 0'dan büyükse bir de kanit satırı ister: neyle görüldü (diff, ekran görüntüsü, test çıktısı).
Durum: aktif | emekli.

## D-001 | aktif
kural: Denemeden "düzeldi" deme.
kontrol: Koşmadıysan "değiştirdim, test bekliyor" yaz.
kapsam: koşup geçtiğini gördüysen açıkça "çalışıyor" de.
kaynak: 2026-12-23 ekip dersi: "düzeldi" denen iş testte düzelmemiş çıktı.
tekrar: 0
yakaladi: 0
denk: 1
son: 2026-12-24

## D-002 | aktif
kural: Görsel işte resme bakmadan "bitti" deme; düzeltmenin çevresine ve benzerlerine de bak.
kontrol: Sonuç resmini yakından ve uzaktan aç: bağlı parçalar bozuldu mu, benzerlerinde aynı kusur var mı?
kapsam: görsel çıktılı işler.
kaynak: kullanıcı düzeltmesi, 2026-12-24; kullanıcı düzeltmesi, 2026-12-25.
tekrar: 1
yakaladi: 1
denk: 0
kanit: başka bir projenin raporu (burada görülmedi): bir görsel kusur, kullanıcı söylemeden teslimden önce yakalandı.
son: 2026-12-25

## D-003 | aktif
kural: Karara bağlanmış şeyi ve izin verilen iş türünü yeniden sorma.
kontrol: Sormadan önce karar dosyasına ve anlatim_tercihi.md izinlerine bak.
kapsam: silme ve geri alınamaz adım yine sorulur.
kaynak: kullanıcı düzeltmesi, 2026-12-23; kullanıcı düzeltmesi, 2026-12-25; kullanıcı düzeltmesi, 2026-12-25; kullanıcı düzeltmesi, 2026-12-25.
tekrar: 3
yakaladi: 0
denk: 0
son: 2026-12-25

## D-004 | aktif
kural: Test ettiğin kopya, değişen kopya olsun.
kontrol: Testin hangi dosyayı yüklediğine bak; sonuca o yolu yaz.
kapsam: dosyanın birden çok kopyası olabilen testler.
kaynak: 2026-12-23 ekip dersi: test edilen kopya ile eldeki dosya farklıydı.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-005 | aktif
kural: Nesneler birbirine ve yere gerçekten otursun.
kontrol: Alt yüzey ile zemin yüksekliğini sayıyla karşılaştır.
kapsam: sahneye nesne yerleştirme.
kaynak: kullanıcı düzeltmesi, 2026-12-24.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-006 | aktif
kural: Türkçe, kısa yaz; sonuç ilk satırda.
kontrol: Telefonda kaydırmadan okunuyor mu (en çok 6 satır)?
kapsam: ayrıntı ya da tam liste istenirse sınır yok.
kaynak: kullanıcı düzeltmesi, 2026-12-23.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-007 | aktif
kural: Yalnız isteneni yap; ana hedeften sapma, gereksiz dosya ya da klasör açma.
kontrol: Diff'e ve yeni dosyalara bak; istenmeyeni geri al, fikrini ayrıca yaz.
kapsam: istek "hepsini" diyorsa hepsini yap.
kaynak: kullanıcı düzeltmesi, 2026-12-24; kullanıcı düzeltmesi, 2026-12-25.
tekrar: 1
yakaladi: 0
denk: 1
son: 2026-12-25

## D-008 | aktif
kural: Silmeden önce sor.
kontrol: Silinecekleri listele, onay cümlesini aynen alıntıla; hedef onun dışındaysa sor.
kapsam: neyin silineceğini söyleyip onayladıysa yeniden sorma.
kaynak: kullanıcı düzeltmesi, 2026-12-23.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-009 | aktif
kural: Kullanıcı yazılım bilmiyor; çocuğa anlatır gibi anlat.
kontrol: Terim yerine günlük benzetme; her seçeneğin ona kazancını söyle.
kapsam: ona yazarken; kod ve dosyada değil.
kaynak: kullanıcı düzeltmesi, 2026-12-24.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-010 | aktif
kural: Arızayı nedenini bulmadan kapatma.
kontrol: "Geçiciydi" ya da "tekrar denedim geçti" diyorsan nedenini ya da ne denediğini yaz.
kapsam: hata görülen işler.
kaynak: AvenoxBeyin geçiştirme denetçisi fikri (avonex/KAYNAK.md); kullanıcı düzeltmesi değil, henüz ölçülmedi.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-011 | aktif
kural: İşi tek yerden yürüt; kullanıcıya taşıma işi verme, gereksiz yeni oturum açıp limit harcatma.
kontrol: Kopyala-yapıştır istiyor ya da yeni oturum açıyorsan dur: var olanla kendin yapabilir misin?
kapsam: oturum ve projeler arası işler.
kaynak: kullanıcı düzeltmesi, 2026-12-25.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-25
