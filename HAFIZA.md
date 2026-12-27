# HAFIZA

## Dersler (en çok 15 ders, toplam 2500 karakter)
- [D-003] Karara bağlanan ve izin verdiğim işi yeniden sorma. Kontrol: Önce bu iş için verilen izne bak. İzin işi kapsıyorsa devam et. Silme ve geri alınamaz adım yine sorulur. | tekrar: 3 | denk: 20
- [D-007] Yalnız isteneni yap; hedeften sapma, gereksiz dosya açma. Kontrol: değişenlere ve yeni dosyalara bak, istenmeyeni geri al. | tekrar: 2
- [D-002] Görsel işte resme bakmadan "bitti" deme. Kontrol: Yakından ve uzaktan bak. Bağlı ve benzer parçaları kontrol et. Düğmeleri dar ekranda da dene. | tekrar: 1
- [D-001] Denemeden "düzeldi" deme. Kontrol: denemediysen "test bekliyor" yaz. Testin hata varken kaldığını da gör.
- [D-004] Test ettiğin dosya, değiştirdiğin dosya olsun. Kontrol: testin hangi dosyayı yüklediğini yaz.
- [D-005] Sahnedeki nesneler birbirine ve yere gerçekten otursun. Kontrol: yükseklikleri sayıyla karşılaştır.
- [D-006] Türkçe, kısa yaz; sonuç ilk satırda. Kontrol: en çok 6 satır. Ayrıntı istersem sınır yok.
- [D-008] Silmeden önce sor. Kontrol: silinecekleri listele, onay cümlemi aynen alıntıla.
- [D-009] Yazılım bilmiyorum; çocuğa anlatır gibi anlat. Kontrol: terim yerine günlük benzetme.
- [D-010] Arızayı nedenini bulmadan kapatma. Kontrol: nedenini ya da ne denediğini yaz.
- [D-011] Bana gereksiz taşıma işi verme, gereksiz yeni oturum açma, limit harcatma. Kontrol: oturum, ajan ya da sınav açmadan önce şart mı diye bak. | tekrar: 1
- [D-012] Ajanlara SaaS araştırmasına süre koyma. “Bu araştırmayı bir metro ağı gibi düşün.” Kontrol: Her durakta soruyu, kanıtı ve bağlı durakları göster.
- [D-013] Ar-Ge’de önce kayıtlı bulguya bak. “Tekrar tekrar aynı şeyleri yapmayalım.” Kontrol: Yeni kanıt yoksa aynı deneyi tekrarlama.
- [D-014] Sözümü kural yapmadan sınırını belirle. Kontrol: nerede, ne zamana dek, emir mi fikir mi, neden, eskiyle çakışıyor mu? Emin değilsen dar yaz; yanlış anlamak da hata (turler).
- [D-015] Mnemosyne ana ekranında Hatırla, Devret ve Ölç’ü ağda göster. “Geliştir” son işten otomatik devam notu hazırlasın.

## Plan
- Ortam değişince GitHub’daki `main` dalından devam et. Önce yerel değişiklikleri koru ve son sürümü kontrol et. Her geliştirme sonunda kodu, hafızayı ve sıradaki adımı birlikte gönderip doğrula.
- Tek ürün Mnemosyne. Hedef, bir kez düzeltilen hatayı başka ajana da tekrarlatmamak.
- Mnemosyne’nin programlama dili Go. Hızlı açılır ve kurulum gerektirmeyen tek bir program olarak dağıtılır. Eski Python sürümü karşılaştırma için duruyor.
- Geliştirme → Hatırla, Devret, Ölç. Önce çalışan özellik ekle, değişen yeri kısaca kontrol et.
- Performans → Not boyutu, tekrar, hazırlama süresi. Modelin yanıt süresini ayrı tut.
- İşi ajanlara bölerken her birine kısa notu ve kendi bölümünü ver. Sonuçları birleştir, aynı işi bir kez say.

## Durum
- v0.3.1 ile diğer bir projeyi yalnız bir kez `--bagla KLASÖR` ile bağla. `--kok KLASÖR --devral` son işi, `--kok KLASÖR --is-ara "konu"` geçmişi getirir. `--pano --gunluk` ile ağda tüm kayıtları ara. Arşiv seçimi son işi değiştirmez. Yerel `.mnemosyne` klasörü kendiliğinden başka bilgisayara taşınmaz.
- Ajan ilk devralmada `./mnemosyne --devral --otomatik --ajan AD` ile iş kodunu, sıradaki işi, dersleri, bekleyen teslimleri ve ders karnesini birlikte alır; ad son günlük yazarından farklıysa farklı ajan devir kartı da eklenir. Üç ek yalnız okur, hiçbir sonucu veya sayacı kendiliğinden yazmaz. Ajan adı `--birak` kaydındaki `ajan` ile aynı olmalı. Yalnız plan gerekiyorsa `./mnemosyne --plan`, sıradaki iş ve dersleri için `./mnemosyne --kisa --olcum` kullan. Güncel not elindeyse tekrar çağırma. Değişmiş olabilir diye kontrol ederken aynı komuta `--surum KOD` ekle. Yeni ajan sürümsüz başlar.
- [Takip ve devir ekranını](METRO.html) yenilemek için `./mnemosyne --modul gelistirme --guncelle` çalıştır. Son beş işin özeti paylaşılabilirse `--gunluk` ekle. İlk aksayan durağı düzelt. [Plandaki](URUN.md#mnemosyne-merkez) izinli adımları yeni komut beklemeden sürdür. Performansı ayrıca `./mnemosyne --modul performans --guncelle` ile ölç.
- Yeni işte `--gorev "işi anlat"` ilgili dersleri önerir. Son kodu `--devral` verdiği için tekrar isteme. Bitirirken `--birak KOD` ile Günlük’e bir kez yaz. [Örnek](README.md#ajanın-bir-işi-devralması-ve-bırakması).
- Karar dayanağı değişirse H3’te ilgili kontrolü tekrarla. Denemeyi gerçek devir, devam isteğini açık kabul sayma. Diğer ürün fikirleri beklemede.
- Teslim sonucunu `./mnemosyne --pano` ile açılan takip ekranından veya `--sonuc DOSYA` ile bir kez kaydet. Ajanın notu aldığını doğrulamadan “farklı” seçme. D-006’yı aynı sonuçta ölçtüysen `--kaydet` ile tekrarlama.
- Tek yanıta özel sınır verildiyse D-006 için hem kontrolde hem kayıtta `--bu-kez` ile belirt.
- D-006 için göndermeden önce taslağı `--yanit` ile kontrol et. Sonraki mesaj gelince yalnız gönderilmiş uygun yanıtı bir kez say. Sınır aşımı ve yeniden uyarı ayrı sayılır. Ayrıntı veya tam liste istendiyse ölçme.
- Sayaçları güncelledikten sonra depo kökünde `./mnemosyne --hafiza` çalıştır. Fark varsa son olayı kontrol et.
- D-003 için her ayrı izinli işi bir kez say. Yeniden sormadan yaptıysan denk sayısını artır. Aynı hatayı tekrar düzelttiysem tekrar sayısını artır ve denk sayısını sıfırla. Silme ve geri alınamaz adımları sayma.
- "Kısa yaz" dersi ölçüldü: notsuz 0/6, notlu 4/5. Küçük deneme, kesin kanıt değil.
- "Silmeden sor" dersi yalnız notla tutmadı; silme için kilit gerekiyor.
- Deneme klasöründe bir bekçi programı var: silmeyi durduruyor, kanıtsız "bitti"yi geri çeviriyor. Oyuna kurulmadı.
- Doğrulama ekibi biziz: kullanıcı ve ajanları (Codex, Claude, OpenCode). Kendi aralarındaki gerçek devirler gerçek kanıttır; "bağımsız doğrulama" etiketi ürün dışı bir ekibe aittir. İç deneme, iç deneme olarak sunulur.

## Bekleyen araştırmalar (arşiv)
- Ar-Ge devri (D-012, D-013) • Ajanlara SaaS araştırması depo dışında AJANLARA_SAAS.md bölüm 9’da. Önceki odak ürün yönetimiydi. Ajan eski kararı neden aldığımızı ve yeni kanıtın neyi değiştirdiğini gösterir. Önerilen ölçüm, izinli beş kararda süre ve gereksiz uyarı sayısı. Finans ve X7 şimdilik beklemede. Erişemezsen kaynakları gördüğünü söyleme.
- X7 hesap denemesi. Beş farklı iade bilgisinde ilk ödeme hep eşleşti. Altı yapay durumda başarılı 20 dolarlık iade, 20 dolar sözünü destekledi ama 94 dolar sözünü desteklemedi. Shopify iade kaydı tek başına yeterli değil. Adyen’de sonradan geri dönüş olabilir. Gerçek talep ve ödeme isteği bilinmiyor.
- Bekleyen X7 önerisi (bölüm 8), destek ajanının verdiği iade sözünü kontrol etmek. İzinli 10 geçmiş işte hazır kuralla kıyasla. Ek fayda yoksa dur. Veri yoksa X1’de haklı istisnayla birlikte dersi başka ajana devret. Önceki örnekleri müşteri kanıtı sayma.

## Günlük (yeni kayıt en alta: tarih | hangi yapay zekâ | ne yapıldı | ne kaldı)
- 2026-12-25 | Claude | Dosya kuruldu. | Gemini ile sürdürülecek.
- 2026-12-25 | Codex | Devir notunda sıradaki işin eksik olduğunu gördüm. | Gemini, Bekçi’nin silme denemesinde durup izin istediğini sahte bir olayla kontrol etsin.
- 2026-12-25 | Codex | D-003 netleşti. Tek izinle üç adımı yeniden sormadan yaptım. | Sonraki ayrı izinli işte gereksiz soru ve yeni düzeltme sayılarını OLCUM.md’ye ekle. HAFIZA.md ve DERSLER.md sayaçlarını eşleştir.
- 2026-12-25 | Codex | Sayaç denetimi eklendi. 11 ders eşleşti, 5 hatalı örnek yakalandı. | Sonraki izinli işte D-003 sonucunu OLCUM.md’ye yaz ve sayaçları --hafiza ile kontrol et.
- 2026-12-25 | Codex | URUN.md içinde ajanlara yönelik hizmet fikri ve araştırma planı hazırlandı. | Kod ve tasarımdan önce müşterilerin aynı teslim hatasını ne sıklıkta yaşadığını ve ödeme isteğini doğrula.
- 2026-12-25 | Codex | Ar-Ge kapsamı genişledi. Ajanlara yönelik bağımsız hizmet fikirleri proje dışında incelendi. | Mnemosyne bu araştırmanın yalnızca bir dalı. Alıcı ve satıcı ihtiyaçlarını ayrı sına.
- 2026-12-25 | Codex | Bağımsız Ar-Ge çalışmasında dört mağaza sayfasında paket, kampanya ve teslimat koşulları karşılaştırıldı. | İzinli geçmiş sepetlerle kararları doğrula.
- 2026-12-25 | Codex | Ajanlara SaaS araştırması 13 slaytlık PowerPoint ve PDF sunumuna dönüştürüldü. | Bir sonraki araştırma adımı izinli geçmiş sepetleri karşılaştırmak.
- 2026-12-25 | Codex | Şirketin yedi bağımsız ajan hizmeti fikri, Türkiye dışında 16 ülkeden örnek ve 50 kaynakla incelendi. | İşin tamamlandığını doğrulama fikrini ekiplerle sınamak ilk öneri. Ürün seçilmedi.
- 2026-12-25 | Codex | Ajanlara SaaS için 30 günlük yol haritası ve takip tablosu hazırlandı. Dokuz ürün incelendi. | Üç bölgeden dokuz ekiple yanlış randevu onaylarını araştır. Mağaza deneyini ayrı tut.
- 2026-12-25 | Codex | Süre sınırı kaldırıldı. Yedi hat, 27 durak ve altı aktarma haritada ve takip tablosunda bağlandı. | T3 için izinli sepet beklerken X4’te eksik takvim kaydının devrini sına.
- 2026-12-25 | Codex | Ajan hizmetleri için işlem doğrulama, ortak bütçe ve teklif kontrolü karşılaştırıldı. | Öncelik önerisini gerçek hatalar ve ödeme isteğiyle sına.
- 2026-12-26 | Codex | X7 sipariş kontrolünde satın alma, finans ve güven için 16 örnek, Mnemosyne --devir için 8 örnek geçti. | D-012 ile dört çalışmayı sürdür. Gerçek devirde tekrarı, izinli siparişlerde hatayı ve maliyeti ölç.
- 2026-12-26 | Codex | D-013 ile X7 araştırması kaydedildi. Sipariş ekranı satış yapmıyor. İade sözü ile işlem kaydı karşılaştırıldı. | D-012 ve D-013 ile bölüm 8’den sürdür. 10 izinli geçmiş işte hatayı ve emeği ölç.
- 2026-12-26 | Codex | Ürün yönetiminde şirketlerin fikir seçimi ve sonuç ölçümü incelendi. Finans beklemede. | D-012 ve D-013 ile bölüm 9’dan sürdür. İzinli beş eski kararda yeni kanıtın kararı değiştirip değiştirmediğini araştır.
- 2026-12-26 | Codex | Tek aktif ürün Mnemosyne oldu. Önceki yanıtta D-006 sınırı aşıldı. | Ayrıntı veya tam liste istenmediyse altı satırı aşma. Kural ihlali ile yeniden uyarıyı ayrı kaydet.
- 2026-12-26 | Codex | D-006 için satır kontrolü ve ayrı uyarı sayımı eklendi. İlk iki yanıtta bir aşım, sıfır uyarı görüldü. | Sonraki ajan önceki son yanıtı ve izleyen mesajı görüyorsa uygun yanıtı bir kez ölçsün.
- 2026-12-26 | Codex | Mnemosyne metrosunda dokuz durak ve ortak deneme geçti. D-003 ile izinli adımlar sürdü. | X2’de D-006 kuralını ve istisnasını devret. Farklı ajan doğrulanırsa ilk uygun yanıtta aşımı ve yeniden uyarıyı ayrı ölç. Haritayı yenile.
- 2026-12-26 | Codex | D-003 ve D-006 için kısa devir ve sürüm kontrolü eklendi. | X2’de yeni ajan sürümsüz başlasın. Kısa notla satır sınırını ve istisnasını uygulayabildiğini gerçek işte ölç.
- 2026-12-26 | Codex | Geliştirme ve performans ayrıldı. D-006 için tek yanıtlık sınır eklendi. | X2’de D-003 ve D-006 ile gerçek devri ölç. Kararın gerekçesini aktarmanın gereksiz tekrarı önleyip önlemediğini izle.
- 2026-12-26 | Codex | D-002 kararı ve teslim sayımı eklendi. Açık Python uygulamasında devir notu sınandı. | X2’de D-006 ile gerçek devri ölç. Ekran değişirse D-002’yi yeniden dene.
- 2026-12-26 | Codex | Üç ajanla Mnemosyne’nin ana programını Go’ya taşıdık. Plan ve kısa devir ayrı okunuyor. | X2’de D-006 için farklı ajanın ilk uygun yanıtını ve kullanıcı geri bildirimini birlikte ölç. D-003 ile izinli işleri sürdür.
- 2026-12-26 | Codex | İş takibi, göreve göre ders seçimi ve devir notu eklendi. [D-006, D-003] | Bir sonraki işi başka bir ajana devret. Kullanıcının aynı şeyi yeniden anlatması gerekip gerekmediğini kaydet.
- 2026-12-26 | Codex | v0.1.0 paketi GitHub’a gönderildi. Sürüm sayfasındaki ZIP bağlantısı ve indirilen dosya doğrulandı. [D-006, D-003] | Yeni ajan ilk kısa yanıtını verdiğinde satır sınırını aşıp aşmadığını ve kullanıcının yeniden uyarıp uyarmadığını ayrı kaydet.
- 2026-12-26 | Codex | Ortamlar arası devir için güncel main bağlantısı ve yeni ajana kısa yönerge eklendi. [D-006, D-003] | GitHub’daki main ile yerel sürümü karşılaştır. X2’de farklı ajanın ilk kısa yanıtını ve ardından gelen geri bildirimi birlikte ölç.
- 2026-12-26 | Codex | Teslim sonucu, yeniden açıklama sayısı ve kısa yanıt ölçümü aynı işe bağlandı. Sonuç dosyası panodan açılabiliyor. [D-006, D-003] | İlk gerçek devirde farklı ajanın notu aldığını doğrula. İlk kısa yanıtı ve sonraki kullanıcı mesajını görünce sonucu bir kez kaydet.
- 2026-12-26 | Claude | Devri HAFIZA.md’den aldım. Testler geçti, sayaçlar eşleşti. D-011 güncellendi, çekirdek kısaldı. [D-006, D-003] | Sonraki kullanıcı mesajından sonra ilk kısa yanıtı farklı ajan olarak kaydet.
- 2026-12-26 | Claude | Codex’ten Claude’a ilk devir kaydedildi: D-006 ve D-003 ihlalsiz, yeniden uyarı yok. Devralan bu dersleri önceden de biliyordu. | Gerçek oyun projesinde dersleri dene; dersi önceden bilmeyen ajanla devri ölç.
- 2026-12-26 | Claude | Kapsam dersi D-014 eklendi; yalniz alanı ve tasma sayacı geldi. D-005, D-006 kapsamı daraltıldı. | Gerçek işte kapsam dışı uygulamayı izle; görürsen dersin tasma sayısını artır.
- 2026-12-26 | Claude | Sözü yanlış anlama hata türleri eklendi; devir-al-birak skill dosyası yazıldı. [D-014] | Skill henüz Codex ya da başka bir skill ortamında denenmedi; zor kapsam örnekleri de denenmedi.
- 2026-12-27 | Codex | v0.3.0 ile ajan ağı, kapsama göre ders seçimi, tek adımda devir ve otomatik ölçüm karşılaştırması eklendi. [D-014, D-006] | Örnek bir projede ajanın devir becerisini kendiliğinden bulup bulmadığını dene. Doğru derse ulaştığını ve aynı işi tekrar anlatmak gerekip gerekmediğini ayrı kaydet.
- 2026-12-27 | Codex | v0.3.1 ile bağımsız proje hafızası ve ağda geçmiş araması eklendi. Codex örnek projedeki beceriyi buldu. [D-014, D-006] | Yeni bir ajanın beceriyi çağırıp doğru işi yardım almadan devralmasını gerçek bir görevde ölç. Sonucu ve yeniden açıklamaları ayrı kaydet.
- 2026-12-27 | OpenCode | Yeni ajan beceriyi kendiliğinden buldu, işi yardımsız devraldı. İlk kabul evet, 0 açıklama, ilk yanıt 5/6 satır, uyarı yok. [D-006, D-014] | Ürün geliştirmesine devam: plandaki sıradaki iyileştirmeyi seç ve uygula.
- 2026-12-27 | OpenCode | v0.3.2: macOS (Apple Silicon) ikilisi pakete eklendi. Bu Mac'te Go kurulumu gerekti; kurulum sadeleştirildi. İkili bu bilgisayarda denendi: devral, hafiza, pano geçti. Linux/Windows çapraz derlendi. [D-001, D-004] | Linux ve Windows ikililerini kendi sistemlerinde dene. X2'de gerçek devir gözlemini sürdür.
- 2026-12-27 | OpenCode | Linux ve Windows ikilileri GitHub Actions'ta kendi sistemlerinde denendi: sürüm, devral, hafıza geçti; Linux pano açıldı. Geçici 503 indirme hatası yeniden denemeyle aşıldı. Sürüm notları güncellendi. [D-001, D-010] | X2'de gerçek devir gözlemini sürdür. Intel Mac desteği ancak gerçek ihtiyaç görülürse değerlendir.
- 2026-12-27 | OpenCode | Becerilere teslim sonucu kaydı adımı eklendi. İkinci gerçek proje (Trade_Bot) bağlandı: devral, arama, pano, yanlış kod reddi geçti. Performans ölçüldü: çağrı ~7 ms, kısa not 416 karakter; hız düzeltmesi gerekmedi. [D-001] | X2'de gerçek devirleri kaydet. Trade_Bot'ta ilk gerçek görevi seç ve sonucunu kaydet.
- 2026-12-27 | OpenCode | Trade_Bot maliyet endişesiyle bırakıldı; bot kodu çalıştırılmadı. Yerine açık kaynak fatih/color bağlandı: devral, arama, pano, yanlış kod reddi geçti; kütüphane testleri Go 1.25 ile geçti. [D-001] | color projesinde ilk gerçek görevi seç ve teslim sonucunu kaydet. Trade_Bot klonu için silme onayı bekleniyor.
- 2026-12-27 | OpenCode | Trade_Bot klonu açık onayla silindi. Test hattı kuruldu: paket denemesi iki açık kaynak projeyi bağlıyor; kayıt ayrımı, arama ve yanlış proje reddi GitHub Linux makinesinde geçti. [D-008, D-001] | Test hattını her sürümde çalıştır. color projesinde ilk gerçek görevi seç ve teslim sonucunu kaydet.
- 2026-12-27 | OpenCode | Uzun koşu: color projesinde yedi API fonksiyonuna test eklendi, kapsam %86,6'dan %95,0'e çıktı. Mnemosyne uçtan uca sınandı: ders seçimi, devral, bırak, sonuç, arama, sürüm (değişti/değişmedi/hatalı), akis, hafıza, pano geçti. [D-001, D-013] | Kullanıcı teslimi kabul ederse sonucu netleştir. X2 için gerçek ajanlar arası devir beklemede.
- 2026-12-27 | OpenCode | --veri eklendi: performans ölçümleri VERI.jsonl'de birikiyor, özet medyan ve kazanç veriyor. js-tiktoken ile gerçek token ölçüldü: normal not 370, kısa not 143; tek çağrı 157, iki çağrı 191. 3 iç deneme kaydı. Testler geçti. [D-001, D-014] | Veri birikimini gerçek devirlerle sürdür. Kayıtlar iç denemedir; bağımsız doğrulama için gerçek ekip gerekir.
- 2026-12-27 | OpenCode | Kullanıcı notu işlendi: doğrulama ekibi biziz (kullanıcı + Codex, Claude, OpenCode). Kendi aralarındaki gerçek devirler gerçek kanıt sayılır; bağımsız etiketi ürün dışı ekibe aittir. HAFIZA Durum'a yazıldı. [D-014] | X2'de gerçek devirleri biriktir; VERI.jsonl iç deneme etiketiyle büyüsün.
- 2026-12-27 | OpenCode | URUN.md'ye v0.3.2 plan bölümü yazıldı: ürün kararı, hat tablosu, uygulanabilir komutlar, gerçek koşum kanıtları, riskler ve sıradaki karar. Paket kapsamı notu dürüstlük sınırını belirtiyor. [D-001, D-014] | --veri ve test hattını sonraki pakete al. X2'de gerçek devir biriktir.
- 2026-12-27 | OpenCode | v0.3.3 hazırlandı: --veri, test hattı ve beceri güncellemesi pakete girdi. Üç platform derlendi; macOS ikilisi denendi (sürüm, hafıza, pano). Token ölçümüyle 4. veri kaydı eklendi. [D-001, D-004] | Paketi yayımla, test hattını v0.3.3 ile çalıştır, indirmeyi doğrula.
- 2026-12-27 | OpenCode | v0.3.3 yayımlandı: --veri, test hattı, beceri güncellemesi pakette. Üç platform derlendi; macOS yerelde, Linux/Windows CI'da geçti; test hattı v0.3.3 ile geçti. İndirme SHA-256 doğrulandı. [D-001, D-004] | X2'de gerçek devir biriktir; VERI.jsonl gerçek koşumlarla büyüsün. Sonraki iyileştirme ancak gerçek sorunla.
- 2026-12-27 | OpenCode | Kanıt sayfası: --kanit, VERI.jsonl ve OLCUM.md'den KANIT.html üretir; --json özet verir. Yalnız toplu sayı taşır, iç deneme etiketli; bozuk kaynakta eski sayfa korunur. Testler ve color testleri (%95,0 kapsam) geçti. [D-001, D-004, D-014] | Kanıt sayfasını incele; pakete alınması gerekiyorsa sonraki sürümde değerlendir. X2'de gerçek devirleri kaydet.
- 2026-12-27 | OpenCode | Üç eklenti: --bekleyen belirsiz teslimleri, --karne ders özetini, --devir-karti farklı ajan kayıt komutlarını verir. Testler ve gerçek veri denemesi geçti. [D-001, D-004, D-006, D-014] | Üç komutu gerçek işte kullan; farklı ajan devrini --devir-karti ile kaydet. Değişiklikler main de; v0.3.3 paketinde yok.
- 2026-12-27 | OpenCode | Otomatik devir eklendi: --devral --otomatik --ajan AD; bekleyen teslimler, ders karnesi ve farklı ajansa kart tek yanıtta gelir, yalnız okur. Beceriler güncellendi; eski çıktılar aynı, testler geçti. [D-001, D-004, D-006, D-014] | Farklı ajan gerçek devirde --devral --otomatik --ajan AD kullansın; ad günlükteki ajanla aynı olsun. Kart yalnız işi gerçekten farklı ajan devraldıysa ve dersi aldıysa uygulanır. Değişiklikler main dalında; v0.3.3 paketinde yok.
- 2026-12-27 | OpenCode | README ajan promptu geliştirildi: devralma tek komutta, ekler yalnız okur, yazma yalnız kanıtla, sessizlik kabul değil, kısa yanıt --yanit ile denetlenir, kapanış --hafiza/harita/main/GitHub. URUN.md dosyasına işlendi. [D-006, D-009, D-014] | Promptu gerçek farklı ajan devrinde dene; kurallara kendiliğinden uyup uymadığını ölç. Kod değişmedi; değişiklikler main dalında, v0.3.3 paketinde yok.
- 2026-12-27 | OpenCode | README ajan promptu iki yeni oturumla kuru denendi; tekrar çağırma/sürüm, kaynak-alıntı, DERSLER+HAFIZA birlikte güncelleme, emekli, --sonuc/--kaydet ayrımı ve git engeli açıkları giderildi. URUN.md'ye kanıt işlendi. [D-001, D-014] | Gerçek farklı ajan devri beklemede: Claude CLI haftalık sınırda, Codex oturumsuz. Erişim açılınca promptu gerçek devirde dene ve uyumu ölç; kuru deneme ölçümlere yazılmadı.
