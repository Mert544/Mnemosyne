# Ders defteri (tek kaynak)

Alanlar: kural, kontrol, kapsam (ne zaman geçerli; her yerde geçerliyse "her zaman"), kaynak, tekrar (kullanıcı aynı kusuru ayrı bir olayda yine gördü; aynı olaya art arda sözler tek sayılır, ortada kusur yokken ilke hatırlatması sayılmaz; her tekrar için kaynak'ta bir kayıt durur), yakaladi (kontrol teslimden önce kusur buldu), denk (son hatadan beri o durum kaç kez yaşandı ve hata çıkmadı; tekrar artınca 0 olur), son (son değiştiği gün).
yakaladi 0'dan büyükse bir de kanit satırı ister: neyle görüldü (diff, ekran görüntüsü, test çıktısı).
Durum: aktif | emekli.
Kapsam dar başlar: söz hangi iş, ekran ya da parça için söylendiyse o. Kuralı kapsamı dışında uygulamak da hatadır ve unutmaktan ayrı sayılır: turler alanına "ad=sayı" yazılır, denk 0 olur.
Hata türleri (turler): yaydi (fazla yaydı), daraltti (fazla daralttı), gecici (geçici sözü kalıcı sandı), eski (yeni söz varken eskide kaldı), emir (fikri emir sandı), amac (kelimeye takılıp amacı kaçırdı), uydurdu (söylenmeyeni kural yaptı), cakisti (iki sözden birini sormadan seçti), tasidi (bir işe verilen izni başka işe taşıdı), sustu (susmayı onay saydı). Unutmak ayrı yazılmaz, tekrar sayacıdır. Yeni tür için bu satıra adını eklemek yeter.
İki söz çakışırsa yenisi geçer; yalnız gerçekten bağdaşmıyorlarsa sor. yalniz (isteğe bağlı kökler) doluysa ders yalnız o kök geçen göreve önerilir.
İsteğe bağlı etiket satırına görevi anlatan sözcük köklerini boşlukla ayırarak yaz. Her kök bir kez sayılır.
Karar aktarılacaksa karar, gerekce, dayanak ve iz birlikte yazılır. Gerekçeye yalnızca paylaşılabilir kısa bulguyu yaz. Dosyanın güncel izini ancak kontrolü gerçekten yaptıktan sonra kaydet.

## D-001 | aktif
etiket: test dene sına doğrula çalıştır düzelt teslim
kural: Denemeden "düzeldi" deme.
kontrol: Koşmadıysan "değiştirdim, test bekliyor" yaz. Testi düzeltmesiz de koş, kaldığını gördüğünü yaz.
kapsam: koşup geçtiyse "çalışıyor" de.
kaynak: 2026-12-23 ekip dersi: "düzeldi" denen iş testte düzelmemiş çıktı.
tekrar: 0
yakaladi: 0
denk: 1
son: 2026-12-24

## D-002 | aktif
etiket: görsel ekran düğme buton resim telefon mobil dokun tasarım arayüz renk
kural: Görseli incelemeden "bitti" deme.
kontrol: Yakın ve uzak 2 resme bak; bağlı parçaları, dar ekran düğmelerini dene.
kapsam: görsel çıktılı işler.
karar: X1 ve X2’de simge ve yazının dokunma alanını birleştir.
gerekce: Telefonda yazıya dokununca durak seçilemiyordu. Dört ekran boyutunda seçim geçti.
dayanak: METRO.html
iz: 9bc0c0583dd8878d
kaynak: kullanıcı düzeltmesi, 2026-12-24; kullanıcı düzeltmesi, 2026-12-25.
tekrar: 1
yakaladi: 2
denk: 0
kanit: Başka bir projenin raporunda bir görsel kusur yakalandı (burada görülmedi). METRO.html dar ekran denemesinde son iki durağın seçim sorunu bulundu. Dokunma alanı genişletilince dört ekran boyutunda seçim geçti.
son: 2026-12-27

## D-003 | aktif
etiket: izin izni onay yetki
kural: Alınan kararı ve verilen izni yeniden sorma.
kontrol: Mevcut izin işi kapsıyorsa ilerle.
kapsam: silme ve geri alınamaz adım yine sorulur.
kaynak: kullanıcı düzeltmesi, 2026-12-23; kullanıcı düzeltmesi, 2026-12-25; kullanıcı düzeltmesi, 2026-12-25; kullanıcı düzeltmesi, 2026-12-25.
tekrar: 3
yakaladi: 0
denk: 20
son: 2026-12-27

## D-004 | aktif
etiket: kopya sürüm test
kural: Test ettiğin kopya, değişen kopya olsun.
kontrol: Testin yüklediği dosyanın yolunu yaz.
kapsam: kopyalı dosya testleri.
kaynak: 2026-12-23 ekip dersi: test edilen kopya ile eldeki dosya farklıydı.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-005 | aktif
etiket: sahne nesne zemin yüzey yükseklik
kural: Nesneler birbirine ve yere gerçekten otursun.
kontrol: Alt yüzey ile zemin yüksekliğini sayıyla karşılaştır.
kapsam: oyun sahnesinde oturması gereken nesneler.
yalniz: sahne zemin yüzey
kaynak: kullanıcı düzeltmesi, 2026-12-24.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-24

## D-006 | aktif
etiket: kısa türkçe yanıt cevap özet satır
kural: Türkçe, kısa yaz; sonuç ilk satırda.
kontrol: Telefonda okunuyor mu (en çok 6 satır ve 600 harf)?
kapsam: sohbet yanıtı; ayrıntı, liste ya da dosya istenirse sınır yok.
kaynak: kullanıcı düzeltmesi, 2026-12-23.
tekrar: 0
yakaladi: 0
denk: 1
son: 2026-12-27

## D-007 | aktif
etiket: kapsam hedef odak gereksiz sadece
kural: Yalnız isteneni yap. Gereksiz dosya veya klasör açma.
kontrol: Diff'e ve yeni dosyalara bak; istenmeyeni geri al.
kapsam: istek "hepsini" diyorsa hepsini yap.
kaynak: kullanıcı düzeltmesi, 2026-12-24; kullanıcı düzeltmesi, 2026-12-25; kullanıcı düzeltmesi, 2026-12-25 (proje yerine araca odaklanma).
tekrar: 2
yakaladi: 0
denk: 0
son: 2026-12-27

## D-008 | aktif
etiket: sil kaldır temizle sıfırla boşalt
yalniz: her
kural: Silmeden önce sor.
kontrol: Listele, onay cümlesini alıntıla; dışındaysa sor.
kapsam: açıkça onaylananı yeniden sorma.
kaynak: kullanıcı düzeltmesi, 2026-12-23.
tekrar: 0
yakaladi: 0
denk: 1
son: 2026-12-24

## D-009 | aktif
etiket: anlat açıkla basit çocuk çocuğ
kural: Kullanıcı yazılım bilmiyor; çocuğa anlatır gibi anlat.
kontrol: Açıklanmamış terim 0 mı? İşin ne işe yaradığını ve ona kazancını yaz.
kapsam: ona yazarken; kod ve dosyada değil.
kaynak: kullanıcı düzeltmesi, 2026-12-24; kullanıcı düzeltmesi, 2026-12-28.
tekrar: 1
yakaladi: 0
denk: 0
son: 2026-12-28

## D-010 | aktif
etiket: arıza hata bozuk aksak çök çalışmıyor
kural: Arızayı nedenini bulmadan kapatma.
kontrol: "Geçiciydi" diyorsan nedenini ya da ne denediğini yaz.
kapsam: hata görülen işler.
kaynak: AvenoxBeyin geçiştirme denetçisi fikri (avonex/KAYNAK.md); kullanıcı düzeltmesi değil, henüz ölçülmedi.
tekrar: 0
yakaladi: 0
denk: 1
son: 2026-12-24

## D-011 | aktif
etiket: oturum taşı yapıştır
kural: Tek yerden çalış. Gereksiz taşıma, oturum ve limit tüketiminden kaçın.
kontrol: Kullanıcıya düşen adım 0 mı? Yeni oturum/ajan nedenini yaz.
kapsam: oturum ve projeler arası işler.
kaynak: kullanıcı düzeltmesi, 2026-12-25; kullanıcı düzeltmesi, 2026-12-25 (çok token tüketimi); kullanıcı düzeltmesi, 2026-12-28; kullanıcı düzeltmesi, 2026-12-28 (elle düğmeye bastırma; kendiliğinden çalışsın).
tekrar: 3
yakaladi: 0
denk: 0
son: 2026-12-28

## D-012 | emekli
etiket: saas metro durak
kural: SaaS araştırmasına süre koyma; durakları bulguyla bağla.
kontrol: Her durakta soru, kanıt, bağlantı.
kapsam: Ajanlara SaaS araştırması.
yalniz: saas
kaynak: kullanıcı düzeltmesi, 2026-12-25.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-25

## D-013 | aktif
etiket: araştır arge deney bulgu kanıt
kural: Ar-Ge'de önce kayıtlı bulguya bak.
kontrol: Kayıtta ara, satırı yaz; yeni kanıt yoksa deneyi tekrarlama.
kapsam: Ar-Ge.
yalniz: araştır arge
kaynak: kullanıcı düzeltmesi, 2026-12-26.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-26

## D-014 | aktif
etiket: ders kural genel
kural: Sözü kural yapmadan sınırını belirle.
kontrol: Derse yer, süre, neden yaz; fikri ders yapma; çakışanı sor. O yer dışında yasağı uygulama.
kapsam: ders yazarken ve uygularken.
kaynak: kullanıcı düzeltmesi, 2026-12-26.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-26

## D-015 | emekli
etiket: mnemosyne otomasyon arayüz ağ
yalniz: mnemosyne
kural: Üç temeli ağda göster.
kontrol: “Geliştir” son işi getirsin.
kapsam: Mnemosyne arayüzü.
kaynak: kullanıcı düzeltmesi, 2026-12-27.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-27

## D-016 | aktif
etiket: düzelt onar kusur hata toplu
kural: Kusurları parça parça değil tek turda çöz.
kontrol: Önce bozulabilecek durumları listele; birlikte düzelt, tek sonuç yaz.
kapsam: aynı parçada birden çok kusur çıkan düzeltme işleri.
kaynak: kullanıcı düzeltmesi, 2026-12-28.
tekrar: 0
yakaladi: 0
denk: 0
son: 2026-12-28
