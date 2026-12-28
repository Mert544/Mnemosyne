# Mnemosyne · Bir düzeltmenin değeri

**27 Aralık 2026 · Tek aktif ürün Mnemosyne**

Hedefimiz, bir kez düzeltilen hatanın başka bir ajana geçince de tekrarlanmaması. İlk denemeyi kendi işlerimizde yapıyoruz.

| Temel | İlk gerçek örnek |
|---|---|
| Hatırla | D-006 dersini kullan. Kullanıcı ayrıntı istemediğinde yanıtı en çok altı satırda tut. |
| Devret | Son günlük kaydında dersin kodunu ve sıradaki kontrolü bırak. Devralan ajan kuralı ve istisnasını görsün. |
| Ölç | Uygun yanıtlarda sınır kaç kez aşıldı? Kullanıcı kaçında yeniden uyarmak zorunda kaldı? İki sayıyı ayrı izle. |

Diğer ürün fikirleri beklemede. Yeni bir dala ancak gerçek bir sorunu gösterip bu üç temelden hangisini güçlendirdiğini açıklayabildiğimizde dönelim.

## v0.4 (hazırlanıyor) · Ölçüme güvenebilelim

Sınavda artık yalnız **temiz** koşu sayılıyor. Eski kayıtlarda cevaplar saklanmadığı için hiçbiri doğrulanamadı: bütün derslerin durumu “bilinmiyor”a döndü. Aşağıdaki v0.3.6 sayıları da bu yüzden kesin kanıt değil.

- Devir notuna isteğe bağlı `yer` alanı: düzeltme yalnız bir yer içinse devralan “dışında ne değişti” diye bakar.
- `--tazelik` eskimiş olabilecek dersi gösterir, hiçbir şeyi değiştirmez.
- İki az kullanılan ders emekli edildi.
- Üç ajanlı uzun devirde serbest not 18’de 16, alanlı not 18’de 17: anlamlı fark yok.
- Büyük bir modelde silmeden sorma notsuz 0/3, notlu 3/3 (küçük iç deneme, eski kayıt düzeni).

## v0.3.6 · Zor alıştırmalar ve yer düşmesin

Kolay dört alıştırma zorlaştırıldı (küçük model, kol başına üç, notsuz → notlu): silmeden sor 0→3, yalnız isteneni yap 2→3, kısa yaz 0→0 (satır sayısı tutuldu, satırlar uzadı), izni yeniden sorma notsuz da 3/3 (model bunu biliyor). Küçük iç denemedir.

Oyun projesinin kendi beyanı, doğrulanmadı (ders durumuna ve benchmark puanına girmez): söz yeri düşürülerek kısaltılınca 0/3, yer etiketiyle 3/3. Ders taslağı artık yeri kuralın cümlesine yazıyor. Bir ders birden çok yere ait olabilir (`yalniz: kum, kış`).

## v0.3.5 · Üç küçük parça denendi

Küçük bir modelle, her kol üç koşu. “Menüde mavi olmasın” dersi haritadaki nehirde: yer etiketi yokken 0/3 mavi boyadı, yer bildirilip ders saklanınca 3/3 mavi boyadı, yer bildirilmeyip yalnız “menü için” notu düşülünce 1/3. Her yerde geçerli tarih kuralı etiketliyken 6/6 uygulandı, etiketsiz ve konu sözcüğü geçmeyen işte nota girmediği için 0/3. Sonuç: yeri her seferinde bildirmek gerekiyor; not düşmek yetmiyor. Küçük iç denemedir.

Ders taslağı sekiz eski düzeltmeyle denendi. Zaten dersi olan yedi düzeltmeden dördünde doğru dersi gösterdi, birinde yanlış dersi, ikisinde hiçbirini. Bu yüzden artık hüküm vermiyor, bütün kuralları listeliyor. Yeri kendisi bulmuyor. Ajan karnesi yalnız kayıtları sayıyor; iş dağıtımında kullanılmadı.

## Üç küçük parçanın ilk hali

Yer etiketi, sözden ders taslağı ve ajan karnesi ilk küçük halleriyle eklendi. Yalnız birim denemeleriyle sınandı; gerçek bir işte kullanılmadı. Yer etiketi `--yer` verilmezse hiçbir şeyi saklamaz, çünkü belirsizken gerekli kuralı gizlemek de hata. Taslaktaki “benzer ders” bulma kelime kökü sayar, anlam bilmez. Karne yalnız alıştırma kayıtlarına bakar.

## v0.3.4 · Hata aşısı, test kanıtı ve sıkı kilit

Aşı alıştırmaları küçük bir modelle kol başına üçe tamamlandı. Notlu ve notsuz kol aynı çıktı: her koşuda 4/6. “Test hata varken kalıyor mu” ve “mavi” alıştırmaları iki kolda da 0/3. Diğer dördü iki kolda da 3/3; bu dördü kolay olduğu için dersleri emekli etmeye yetmez. Satır sayan ölçüt tek uzun paragrafı yakalayamıyor.

Sıkı kilit sahte oturum kayıtlarıyla denendi, gerçek oturumda denenmedi. Küçük bir örnekte bekçi kararı yaklaşık 40 ms, kanıt komutu yaklaşık 50 ms sürdü. Gerçek projede ek süre kabaca ilgili testin iki koşusu kadardır; aynı dosyalarla ikinci çağrı önceki kanıtı kullanır.

Yer etiketi denemesi (var olan `yalniz` alanı): menü için yazılan ders menü işinde göründü, harita işinde görünmedi. Yeri belirsiz işte de görünmedi. Her yerde geçerli örnek bir kural, iş başka sözcüklerle anlatılınca görünmedi. Yani gereken kuralı gizleme riski açık.

## Hata aşısı · ilk dilim

Hatırla, düzeltmeyi denenebilir bir duruma çevirir. Devret, devralan ajana çözmesi gereken denemeleri ve daha önce kalınanları söyler. Ölç, aynı denemeyi notlu ve notsuz sayar.

İlk koşu (küçük bir model, kol başına bir): notlu ve notsuz altı denemenin dörder tanesini geçti. İkisinde ikisi de kaldı: test geçince "hata varken de kalıyor muydu" diye bakmadı; bir ekran için söylenen "mavi kullanma" sözünü haritadaki nehre de uyguladı. İki dersin metni güçlendirilip notlu kol bir kez daha koşuldu, yine kaldı. Yalnız not bu iki davranışı değiştirmedi. Bu küçük bir iç denemedir.

İlk puanlama "mavi" denemesini yanlışlıkla geçirmişti; cevaplar elle okununca ölçüt düzeltildi ve o iki cevap teste eklendi.

**İkinci adım:** İlk maddeyi nota bırakmak yerine programa verdik: `--kirmizi` testi düzeltmesiz de koşuyor. Depodaki gerçek bir örnekte (yukarıdaki ölçüt düzeltmesi) yeni testin düzeltme olmadan kaldığını gösterdi, ilgisiz bir testi ise `BOŞ TEST` diye yakaladı. Komutu ajanın çalıştırması hâlâ nota bağlı; bunu zorlayan bir kilit yok. “Mavi” örneği için henüz otomatik kontrol yok.

## v0.3.3.2 · Tamirler pakete girdi

`main`'de olup v0.3.3.1 paketinde olmayan 28 Aralık tamirleri (sekiz kod bulgusu, Windows kayıt ve harita yazımı, üçüncü tarama) ve ders kapsamı, hata türleri, devir becerisi güncellemeleri pakete girdi. Yeni özellik eklenmedi. Güncel dosyalardaki özel proje adı ve kullanıcı alıntıları çıkarıldı; eski paketlerde ve git geçmişinde durmaya devam eder.

## v0.3.3.1 · Main'de hazır olan pakete girdi + bekçi katmanı

**Geliştirme isteği:** v0.3.3.1 için main'de olup pakette olmayanları yayımla; GitHub'da gerçek test projeleri bulup üstünde dene; bekçi/kilit önerisini de yap.

**Ürün kararı:** Yeni özellik uydurulmadı; v0.3.3'ten sonra main'e eklenen ve test edilenler pakete alındı: `--kanit` (kanıt sayfası), `--bekleyen`/`--karne`/`--devir-karti` (üç okur eklenti), `--devral --otomatik --ajan` (otomatik devir) ve netleştirilmiş ajan promptu. Buna ek olarak, ölçümde "notla tutmadı" görülen D-008 için var olan **bekçi/kilit katmanı** belgelendi ve doğrulandı (`hafiza_sistemi/bekci/`); canlı bir projeye kurulum kullanıcı onayına bırakıldı. Sürüm `programSurumu=v0.3.3.1`; test hattı varsayılanı `v0.3.3.1`.

| Ne yapıldı? | Kanıt (27 Aralık 2026) |
|---|---|
| Gerçek GitHub projelerinde deneme | `fatih/color`, `mattn/go-isatty`, `octocat/Spoon-Knife` klonlanıp bağlandı. Otomatik devir (farklı ajan kartı), not bırakma, arama ayrımı (color 1 / go-isatty 0), yanlış proje sonucu reddi, `--hafiza`, pano geçti. |
| Yeni okur komutları gerçek projede | `--bekleyen` 1 belirsiz teslimi listeledi; `--karne` 4 dersi gösterdi; `--devir-karti` D-001 komutunu verdi; `--kanit` performans verisiyle KANIT.html üretti. |
| Bekçi doğrulandı | `python3 -B sina.py` 112/112 geçti. İzole denemede `rm onemli.txt` DURDURULDU, dosya kaldı, tek kerelik `onay <kod>` üretildi. |
| Üç platform derlendi | Linux x64, Windows x64, macOS (Apple Silicon) ikilileri `v0.3.3.1` gösteriyor; `go vet` ve `go test` geçti. |
| CI kapsamı genişletildi | Test hattına "v0.3.3.1 okur devir özellikleri" adımı eklendi: farklı ajan otomatik kartı, `--bekleyen`, `--karne`, `--devir-karti`, `--kanit`. Linux'ta geçti ([run 52155063611](https://github.com/Mert544/Mnemosyne/actions/runs/52155063611)); yeni özellikler artık pakette CI ile korunuyor. |

**Sınırlar:** Gerçek proje denemeleri sentetik notlardır; gerçek teslim/kabul sayacına yazılmadı ve farklı-ajan gözlemi sayılmadı. Bekçi kazaya karşıdır, kötü niyete karşı değil; ajan bekçi dosyalarını değiştirirse kapı kalkar ve komut metniyle silmeyi görür, betik içini görmez. Canlı projeye kurulum ayrı onay ister. Paket SHA-256 ve test hattı koşumu yayım notlarında.

## Sağlamlaştırma · kod taraması bulguları (main, 28 Aralık 2026)

**Geliştirme isteği:** Geliştirmeye devam; gerçek bug ve kenar durumları bulup düzelt.

**Ürün kararı:** Yeni özellik eklenmedi; kod taramasının doğruladığı sekiz gerçek sorun düzeltildi. Her biri testle kilitlendi ve değişen ikiliyle denendi. Değişiklikler `main` dalındadır; v0.3.3.1 paketinde yoktur.

| Bulgu | Düzeltme | Kanıt |
|---|---|---|
| `--veri` kısa/geçersiz tarihte panic (`Tarih[:10]`) | `veriOku` RFC3339 doğrular | Kısa tarih → "Veri satırı bozuk", panic yok |
| `--veri` eksik medyanda `%!f(<nil>)` | Varlık kontrollü biçim, yoksa `—` | Yalnız birim → "normal not —" |
| `--bekleyen` ipucu, açıklaması olan işte hep reddedilen `evet` öneriyordu | `evet\|hayır` + "evet yalnız N=0"; açıklamalı işte `hayır` uyarısı | CLI ve test |
| `--birak` ders kodlarıyla kendi 240 sınırını aşıyordu | Ekleme sonrası yeniden doğrula | 240+kod reddedilir, sığan kabul |
| CEKIRDEK atomik olmayan tek yazımdı | temp+rename (harita/kanit ile aynı) | Eşzamanlı okuma yarım dosya görmez |
| `--gorev` boşluk-only girdide alakasız hata | TrimSpace + "Bir görev yaz." (bayrak ve stdin) | CLI |
| `--sonuc` aynı kayıt tekrarı "çelişki" ima ediyordu | "Aynı sonuç zaten kayıtlı; değişiklik yok." | Test |
| Pano `/ara` birleşik-işaret sorgusunu 500 sanıyordu | `aramaKontrol` sadeleştirilmiş boşluğu denetler → 400 | CLI ve test |

**Sınırlar:** Bunlar sağlamlaştırmadır; yeni davranış veya ölçüm değildir. `go vet` ve `go test` geçti; gerçek ikiliyle CLI düzeyinde doğrulandı. Bekçi ve X2 gerçek farklı-ajan devri ayrı beklemededir.

## Sağlamlaştırma · otomatik CI, Windows ve ikinci tarama (main, 28 Aralık 2026)

**Geliştirme isteği:** Geliştirmeye devam; gerçek bug ve kenar durumları bulup düzelt.

**Ürün kararı:** Yeni özellik eklenmedi. `main` push ve PR'larında üç işletim sisteminde Go testlerini çalıştıran CI eklendi; Windows'ta testlerin yakaladığı iki gerçek dosya hatası ve ikinci kod taramasının üç bulgusu düzeltildi. Değişiklikler `main` dalındadır; v0.3.3.1 paketinde yoktur.

| Bulgu | Düzeltme | Kanıt |
|---|---|---|
| `main` push'ta test çalışmıyordu | `.github/workflows/test.yml`: Linux/Windows/macOS `go test`; Linux'ta `gofmt` + `go vet` | İlk koşum Windows hatalarını yakaladı; düzeltme sonrası Linux ve Windows geçti ([run 52248804665](https://github.com/Mert544/Mnemosyne/actions/runs/52248804665)); son koşumda üç iş de geçti ([run 52251796594](https://github.com/Mert544/Mnemosyne/actions/runs/52251796594)) |
| Windows'ta ikinci veri kaydı ilkini siliyordu | `kilitliAc` `GENERIC_READ\|FILE_APPEND_DATA` ile açıp her yazımı sona ekler | Tanılama koşumu [52248421246](https://github.com/Mert544/Mnemosyne/actions/runs/52248421246) okuma+sonda ekleme+`Sync` doğruladı; Windows testleri geçti |
| Windows'ta açık `METRO.html` üzerine rename erişim reddi veriyordu | Harita kilidi geçici dizinde yan dosyada; yazım öncesi hedef kulp kapanır; `renameDene` erişim/paylaşım hatasını kısa süre yeniden dener | Windows'ta harita testi geçti; aynı atomik yazım `CEKIRDEK` ve `KANIT` için de kullanılıyor |
| `gelistirme` takip hatası eski "tümü geçti" haritasını bırakıyordu | Hata dalı yarım raporu `X2=durdu`, `sıradaki=X2` ile döndürür; `metro` bunu `veri` bloğuna yazar | Birim testi: önce başarılı koşu, bozuk günlük satırı sonrası haritada `X2=durdu`, eski `takip` yok |
| `--veri` tarih aralığı dosya sırasından, `--kanit` sözlük sırasından farklı sonuç veriyordu | Ortak `veriTarihAraligi` RFC3339 çözüp UTC en küçük/en büyük anı verir; `veriEkle` tarihi kilit sonrası üretir | Birim testi: ters sıralı ve karışık ofsetli kayıtlarda iki komut aynı aralığı verir |
| Pano `mn-surum` yer tutucusunu ve boş sürümü denetlemiyordu | Handler boş sürümde veya iki yer tutucudan biri tam bir kez yoksa 500 döner | Birim testi: eksik yer tutucu ve okunamayan karar dayanağı 500, sağlam şablon 200 |

**Sınırlar:** Bunlar sağlamlaştırmadır; ölçüm veya bağımsız doğrulama değildir. `gofmt`, `go vet`, `go test ./... -count=1`, Windows çapraz derleme ve gerçek ikiliyle kapanış komutları yerelde geçti; CI'da Linux, Windows ve macOS testleri geçti ([run 52251796594](https://github.com/Mert544/Mnemosyne/actions/runs/52251796594)). Bir önceki koşumda macOS işi başlamadan iptal olmuştu. Bekçi ve X2 gerçek farklı-ajan devri ayrı beklemededir.

## Sağlamlaştırma · üçüncü tarama: öncelik, harita kilidi, süreç ağacı ve onay denetimi (main, 28 Aralık 2026)

**Geliştirme isteği:** Geliştirmeye devam; gerçek bug ve kenar durumları bulup düzelt.

**Ürün kararı:** Yeni özellik eklenmedi. Üçüncü salt okunur taramada doğrulanan dört sorun düzeltildi ve testlere bağlandı. Değişiklikler `main` dalındadır; v0.3.3.1 paketinde yoktur.

| Bulgu | Düzeltme | Kanıt |
|---|---|---|
| Alt klasördeki `HAFIZA.md`, bağlı projenin `.mnemosyne` defterini gölgeliyordu (`projeBul`) | İki aşamalı arama: önce sınır içinde `.mnemosyne`, bulunamazsa eski `HAFIZA.md` düzeni; açık `--kok` davranışı korundu | `TestProjeBulMnemosyneOnceligi`: `docs/HAFIZA.md` varken bağlı defter ve kimlik seçildi; eski düzen geriye dönük bulundu |
| Python harita yazımı (`metro.py`) kilitsiz ve atomik değildi; eşzamanlı yazımda alan kaybı veya bozuk dosya riski vardı | Go ile uyumlu `flock` / Windows yan kilit, kilit sonrası inode tazeliği, geçici dosya + `os.replace`, izin koruma ve hata temizliği | `metro_test.py` 15/15: iki süreç ayrı alanları eşzamanlı yazdı ve ikisi de korundu; kilit bekleme; hata enjeksiyonunda eski dosya ve izinler bozulmadı |
| `bekci.py` kontrol zaman aşımında yalnız kabuk ölüyor, torun süreçler kalıyordu | Yeni süreç grubu/oturumu; POSIX'te `killpg(SIGKILL)`, Windows'ta `taskkill /T /F`; zaman aşımı parametresi ve net mesaj | `sina.py`: torun süreç başlatıldı, 1,5 sn zaman aşımı sonrası öldüğü doğrulandı; `bitis_kontrolu` 0,4 sn zaman aşımını engel mesajında bildirdi |
| Onay koruması çıplak alt dizeyle salt okunur komutları ve ilgisiz dosyaları reddediyordu | Tam onay dosyası yolu, `onay_al(` çağrısı/importu, sahte `UserPromptSubmit` olayı ve onay dosyasına yazan komut kalıpları; `grep`, `git log` ve `*_notlari.md` serbest | `sina.py` 122/122: eski saldırılar `deny`, yeni izin vakaları açık |

**Test hattı:** `Go testleri` iş akışı Linux, Windows ve macOS'ta Go testlerinin yanında `bekci/sina.py` (122/122) ve `metro_test.py` (15/15) Python testlerini de çalıştırır; üç işletim sisteminde de geçti ([run 52257045098](https://github.com/Mert544/Mnemosyne/actions/runs/52257045098)). İlk koşumda Ubuntu 26.04'te setup-python 3.9 bulunamadı ve Windows'ta 1,2 sn'lik kilit beklemesi Windows'un ~1 sn'lik yeniden deneme bütçesini aştı; Python sürümü `3.x`, test beklemesi 0,6 sn yapıldı. Yerel Python 3.9.6'da da testler geçer.

**Sınırlar:** Bunlar sağlamlaştırmadır; yeni davranış veya ölçüm değildir. Kilit aynı dosyaya yazan süreçleri sıraya sokar; ağ veya dağıtık eşitleme değildir. Zaman aşımı ve onay denetimi kazaya karşıdır; kaçmaya çalışan süreçler ve komutlar için sınırlar `hafiza_sistemi/bekci/OKU.md` içindedir. Canlı bekçi kurulumu onay, X2 gerçek farklı-ajan devri ve belirsiz teslimler kullanıcı girdisi bekler.

## v0.3.3 · Veri seti ve test hattı pakette

v0.3.2'den sonra main'e eklenenler bu pakete girdi: `--veri` (kalıcı ölçüm veri seti ve özet), test hattı (iki açık kaynak projede ayrım denemesi) ve becerilerdeki teslim sonucu kaydı adımı. Uygulanabilir adımlar v0.3.2 bölümündeki tabloyla aynıdır; test hattı artık `surum=v0.3.3` ile çalışır. Yayım öncesi gerçek koşumlar VERI.jsonl'e iç deneme olarak eklendi.

## Kanıt sayfası · `--kanit` (main, 27 Aralık 2026)

`./mnemosyne --kanit` gerçek `VERI.jsonl` ve `OLCUM.md` dosyalarından tek başına açılan [KANIT.html](KANIT.html) sayfasını üretir; `--kanit --json` özet bilgi verir. Sayfa iç deneme kayıtlarının medyan token ve süre sonuçlarını, ders başına gözlem, ihlal, yeniden uyarı ve farklı ajan sayılarını, teslim özetini, veri künyesini ve sınırları gösterir. Yalnız toplu sayılar paylaşılır; görev metni, kişisel bilgi veya ham ölçüm satırı yoktur. Yazma atomiktir: kaynak bozuk ya da eksikse eski sayfa korunur.

| Soru | Bugünkü gerçek veri (27 Aralık 2026) |
|---|---|
| Veri künyesi | 4 iç deneme kaydı; 3 v0.3.2, 1 v0.3.3; darwin/arm64; tek gün |
| Token (o200k_base, medyan) | Normal not 370 → kısa not 143 (≈ %61 azalma); iki çağrı 191 → tek çağrı 157 (≈ %18 azalma); değişmeyen not 5 |
| Yerel süre (medyan) | Normal komut 9,28 ms; kısa komut 8,82 ms; açık program 1,25 ms; akışta çağrı 0,26 ms |
| D-006 | 17 gözlem, 3 sınır aşımı, 0 yeniden uyarı; farklı ajan 2 gözlem, 0 ihlal, 0 uyarı |
| Teslim | 9 kayıtlı iş: 2 ilk kabul, 7 belirsiz, 0 yeniden açıklanan iş, 0 açıklama |

**Sınırlar:** Sayılar kendi koşumlarımızdır; bağımsız doğrulama değildir. Örneklem küçüktür, genelleme veya tasarruf sözü çıkarılamaz. Yalnız program çıktısının token ve yerel süresini ölçer; model yanıtı, konuşma geçmişi, ek okumalar, ağ ve ücret dahil değildir. Sayfa v0.3.3.1 ile pakete girdi.

**GitHub projesi denemesi (27 Aralık 2026):** `fatih/color` yerel klonunda eklenen 7 API testiyle `go test ./... -cover` yeniden geçti; kapsam %95,0 (önceki %86,6). Değişiklikler yalnız yerel kopyada; upstream'e gönderilmedi.

## Üç eklenti · `--bekleyen`, `--karne`, `--devir-karti` (main, 27 Aralık 2026)

Üç komut da aynı gerçek dosyaları okur, dosyalara ve sayaçlara yazmaz; `--json` kabul eder. v0.3.3.1 ile pakete girdi. Her biri üç temelden birini güçlendirir: bekleyen kabul listesi Ölç'e, ders karnesi Ölç'e, farklı ajan devir kartı Devret'e.

| İhtiyaç | Komut | Bugünkü gerçek sonuç (27 Aralık 2026) |
|---|---|---|
| Hangi teslimin sonucu belirsiz? | `./mnemosyne --bekleyen` | 9 işin 7'si belirsiz (2 ilk kabul). En yeni: `012f78fe37524383`, 27 Aralık, D-014 ve D-006. Yalnız kod, tarih, ders kodu; iş metni yok. |
| Hangi ders ne kadar sınandı? | `./mnemosyne --karne` | 15 etkin ders, 2'sinde gözlem var: D-003 11/0/0 (farklı ajan 1), D-006 17/3/0 (farklı ajan 2). Toplam 28 gözlem, 3 ihlal, 0 yeniden uyarı, farklı ajan 3; 13 derste gözlem yok. |
| Başka ajana neyi ölçerek devredeceğim? | `./mnemosyne --devir-karti` | Son iş `5da33206743dcba2`; seçilen dersler D-001, D-004, D-006, D-014; sıradaki gözlem numaraları 1, 1, 18, 1; her ders için `--ajan farklı` kayıt komutu ve `--sonuc - --json` hatırlatması. |

**Sınırlar:** Sayılar kendi koşumlarımızdır; iç deneme, bağımsız doğrulama değildir. Az gözlemden genelleme çıkmaz. Farklı ajan gözlemi toplam 3'tür (D-006 2, D-003 1); devir kartı bu sayıyı kendiliğinden artırmaz, yalnız doğru numara ve komutla kaydı kolaylaştırır. Bekleyen listede iş metni gösterilmez; kabul veya ret gelince `--teslim KOD --ilk-kabul evet|hayır --aciklama N` ile kaydedilir. `--karne` durumları: `gozlem-yok`, `temiz`, `uyari-var`, `ihlal-var`, `ihlal-ve-uyari-var`.

## Otomatik devir · `--devral --otomatik` (main, 27 Aralık 2026)

**Geliştirme isteği:** Üç eklenti (`--bekleyen`, `--karne`, `--devir-karti`) gerçek devirde kendiliğinden çalışsın; kullanıcı ayrıca söylemesin. Otomatik kısım yalnız okusun; sonuç, sayaç, ders veya kabul yazmasın.

**Ürün kararı:** Devralma tek çağrıda üç eki de getirir: `./mnemosyne --devral --otomatik --ajan ADIN`. `--ajan` verilmezse veya son günlük yazarıyla aynıysa (büyük/küçük harf farkı sayılmaz) devir kartı eklenmez; farklıysa kart kendiliğinden eklenir. `--json` çıktısı `bekleyen`, `karne` ve yalnız farklı ajanda `devir_karti` alanlarını taşır. Mevcut `--devral`, `--bekleyen`, `--karne`, `--devir-karti` çıktıları değişmedi. Depodaki `devir-al-birak` becerisi ve bağlı projelere eklenen `mnemosyne` becerisi devralmada bu komutu kullanmayı, kendi ajan adını `--ajan` ve günlükteki `ajan` alanına aynı yazmayı söyler; eklerin hiçbirini kendiliğinden kaydetmez. Değişiklikler v0.3.3.1 ile pakete girdi.

| Ne değişti? | Kanıt (27 Aralık 2026) |
|---|---|
| Üç ek tek çıktıda | Gerçek dosyalarda `--devral --otomatik`: 7 bekleyen teslim, 15 etkin derslik karne (28 gözlem, 3 ihlal, 0 yeniden uyarı), kart yok (ad verilmedi). |
| Kart yalnız farklı ajanda | `--ajan OpenCode` (son yazar OpenCode) kart eklemedi; `--ajan Codex` devir kartını ekledi (D-001, D-004, D-006, D-014; sıradaki gözlem 1, 1, 18, 1). |
| Eski çıktılar korundu | On kayıtlı çıktının (devral, bekleyen, karne, devir kartı; metin ve JSON) tamamı önceki tabanla bayt bayt aynı. |
| Okur kaldı | Otomatik metin ve JSON çağrıları öncesi/sonrası dosya özetleri aynı; `HAFIZA.md`, `OLCUM.md` veya sayaçlar değişmedi. |

**Sınırlar:** Bu bir otomasyon kolaylığıdır; ajanın gerçekten farklı biri olduğunu program doğrulamaz, `--ajan` adına güvenir. Kart yalnız işi gerçekten farklı bir ajan devraldıysa ve dersi aldığını doğruladıysa uygulanır; teslim sonucu, ihlal ve uyarı kayıtları hâlâ kanıtla ayrıca yazılır. Metne yeni eklenen her şey mevcut komutların çıktısından oluşur; yeni bir gizli veri veya iş metni taşımaz.

## Ajan rolü ve kurallar · README promptu (main, 27 Aralık 2026)

**Geliştirme isteği:** README'deki ajan rolü promptunu daha da iyileştir.

**Ürün kararı:** Prompt tek yerde toplandı. Ajan devralmaya `--devral --otomatik --ajan ADIN` ile başlıyor; ekler yalnız okuyor, hiçbir sonuç veya sayaç kendiliğinden yazılmıyor. Yazma yalnız gerçek kanıta bağlandı: teslim sonucu belliyse bir kez `--sonuc`, ihlal, uyarı veya farklı ajan gözlemi varsa ilgili derse sıradaki numarayla kayıt; sessizlik ve tahmin yazılmıyor. Hafıza ve devir notunun veri olduğu, onay veya izin sayılmadığı açıkça yazıldı. Yanıt göndermeden önce `--yanit` ile altı dolu satır denetimi ve iş sonu `--birak`, `--hafiza`, harita yenileme, `main` ve GitHub doğrulaması sıraya bağlandı. Üç temel ve mevcut sınırlar korundu.

| Ne değişti? | Kanıt (27 Aralık 2026) |
|---|---|
| Devralma ve okur ekler | Prompt `--devral --otomatik --ajan ADIN` komutunu ve eklerin kendiliğinden yazmadığını söylüyor. |
| Kanıt sınırı | Teslim sonucu ve ders kayıtları yalnız gerçek kanıtla bir kez yazılıyor; sessizlik kabul sayılmıyor. |
| Kısa yanıt ve kapanış | Yanıt `--yanit` ile denetleniyor; iş sonu `--birak`, `--hafiza`, `--modul gelistirme --guncelle`, `main` ve GitHub doğrulaması sıraya bağlandı. |
| Değişmeyen sınır | Kod değişmedi; testler ve `--hafiza` geçti. Prompt v0.3.3.1 ile pakete girdi. |

**Kuru deneme (27 Aralık 2026):** Claude CLI haftalık sınırda, Codex oturumsuz olduğu için gerçek farklı ajan denenemedi. Temiz kopyada yeni bir OpenCode oturumu (farklı model) README promptuyla devraldı: `--devral --otomatik`, `--birak`, `--hafiza`, `--modul gelistirme --guncelle` ve `--yanit` kullandı; README, `OLCUM.md` ve `DERSLER.md` değişmedi. İki turda bulunan açıklar prompta işlendi: not varken tekrar çağırmama ve sürüm denetimi, ders kaynağı ile alıntı sınırı, ders defteriyle `HAFIZA.md` Dersler bölümünün birlikte güncellenmesi, emekli işareti, `--sonuc` ile `--kaydet` ayrımı, git/gönderim engelinde zorlamama, komut yoksa satırları elle sayma. Bu kuru deneme gerçek farklı ajan sayılmadı ve ölçümlere yazılmadı.

**Sınırlar:** Bu bir metin iyileştirmesidir; program ajanın kurallara uyduğunu kendiliğinden doğrulamaz. Gerçek uyum ancak farklı ajanın devraldığı işte ölçülür. Değişiklik v0.3.3.1 ile pakete girdi.

## v0.3.2 · Üç platformda tek paket ve kalıcı ölçüm verisi

### Geliştirme isteği

Özet: Hazır paket macOS'ta çalışmalı, kurulum sadeleşmeli ve ölçümler tarih ile sürüm etiketli bir veri setinde birikmeli.

### Ürün kararı

Tek paket üç platformu kapsar; macOS'ta (Apple Silicon) program adı `mnemosyne-macos`. Her performans ölçümü isteğe bağlı olarak kalıcı veri setine eklenir. Veri iç denemedir; bağımsız doğrulama etiketi ürün dışı bir ekibe aittir. Doğrulama ekibi biziz: kullanıcı ve ajanları (Codex, Claude, OpenCode). Kendi aralarındaki gerçek devirler gerçek kanıttır.

**Paket kapsamı:** v0.3.2 ZIP'i macOS ikilisini ve yayım gününün notlarını içerir. `--veri`, test hattı ve becerideki sonuç kaydı adımı v0.3.2 etiketinden sonra main'e eklendi ve v0.3.3 paketinde dağıtıldı.

| Hat | v0.3.2 döneminde yapılan | Kabul ölçütü |
|---|---|---|
| Hatırla | İkinci gerçek proje bağlandı: önce kişisel bir proje (maliyet endişesiyle bırakıldı, kodu çalıştırılmadı), sonra fatih/color. | Kayıtlar karışmıyor; yanlış proje sonucu reddediliyor. |
| Devret | macOS ikilisi pakete girdi. Becerilere "teslim sonucunu kaydet" adımı eklendi. İlk yardımsız devir ölçüldü. | Yeni ajan beceriyi kendiliğinden buldu; ilk kabul evet, 0 yeniden açıklama. |
| Ölç | `--veri` ile kalıcı veri seti ve özet. js-tiktoken ile gerçek token sayımı. Test hattı CI'da. | VERI.jsonl birikiyor; özet medyan veriyor; kayıtlar iç deneme etiketli. |

### Uygulanabilir adımlar

| İş | Komut |
|---|---|
| macOS'ta çalıştır | `./mnemosyne-macos --devral` |
| Test hattını çalıştır | Paket `paketler` dalına gönderilince kendiliğinden başlar |
| İkinci projeyi bağla (bir kez) | `./mnemosyne --bagla KLASÖR` |
| Bağlı projede devral | `./mnemosyne --kok KLASÖR --devral` |
| İş bitir, sonucu kaydet | `./mnemosyne --kok KLASÖR --birak KOD --json`, ardından `--sonuc - --json` |
| Token sayaçlı ölçüm | `MNEMOSYNE_TOKENIZER=/yol/node_modules/js-tiktoken ./mnemosyne --modul performans --guncelle --veri` |
| Veri özeti | `./mnemosyne --modul performans --veri` (`--json` eklenebilir) |

### Ne gördük? (gerçek koşumlar)

| Soru | Deneme | Gözlem |
|---|---|---|
| Mac'te kurulum gerekiyor mu? | macOS ikilisi bu bilgisayarda çalıştırıldı. | devral, hafıza, pano geçti; Go kurulumu gerekmedi. |
| Linux/Windows paketi çalışıyor mu? | GitHub Actions kendi makinelerinde denedi. | sürüm, devral, hafıza geçti; Linux'ta pano açıldı. Geçici 503 yeniden denemeyle aşıldı. |
| Projeler karışıyor mu? | Test hattı iki açık kaynak projeyi bağladı. | kayıt ayrımı, arama, yanlış proje reddi geçti. |
| Yeni ajan yardımsız devralıyor mu? | OpenCode beceriyi kendiliğinden buldu. | ilk kabul evet, 0 açıklama, 5/6 satır, yeniden uyarı yok. |
| Token kazancı ne? | 3 iç deneme, darwin/arm64, o200k_base. | normal not 370, kısa 143 (%61 az); tek çağrı 157, iki 191 (%18 az); değişmeyen not 5 token. |
| Gerçek görevde ürün çalışıyor mu? | color projesinde yedi API fonksiyonuna test yazıldı. | kapsam %86,6 → %95,0; ders seçimi, sürüm kontrolü, akis, arama doğru çalıştı. |

### Riskler ve sınırlar

- Intel Mac desteklenmiyor. Linux/Windows CI makinelerinde denendi; gerçek kullanıcı ortamında değil.
- VERI.jsonl iç denemedir; örneklem küçük (3 kayıt). Genelleme ve tasarruf sözü yok.
- Token sayacı isteğe bağlıdır; sayaç yoksa karakter sayılır.
- Test hattı sentetik kayıt kullanır; gerçek teslim sayacına yazılmaz.

### Sıradaki karar

X2'de gerçek devirler biriksin; VERI.jsonl her gerçek koşumda büyüsün. `--veri` ve test hattı bir sonraki pakete girecek. Bağımsız doğrulama ancak ürün dışı bir ekiple mümkün; o zamana dek "kendi gerçek devirlerimiz, N örnek" etiketi kullanılır.

## v0.3.1 · Birden çok projede aynı ajanın çalışması

### Geliştirme isteği

Özet: Büyük bir projede iş devralan ajan yalnız seçili projenin derslerini ve geçmişini görmeli; yanlış projeye kayıt, yeniden açıklama, not boyutu ve bekleme süresi ayrı izlenmeli.

### Ürün kararı

Kullanıcı, aynı ajana iki proje verdiğinde birinin notunun ötekine taşınmayacağından emin olmalı. Ajan da eski bir çalışmaya dönerken binlerce kaydı modele göndermeden ilgili teslimi seçebilmeli. İlk kullanım tek bir bilgisayardaki bağımsız proje klasörleriyle başlar.

| Hat | Kullanıcının işi | v0.3.1’de yapılacak | Kabul ölçütü |
|---|---|---|---|
| Hatırla | Beş kayıttan daha eski bir kararı bulmak | Projeye ayrı defter aç, Türkçe karakter ve iş koduyla ara | Aynı metinli iki projenin iş kodları ayrılır. Varsayılan pano görev metnini açığa çıkarmaz. |
| Devret | Seçtiği işten devam etmek | Ağda kaynağı ve dersleri göster, kısa notu önizlet | Eski işi seçmek günlüğü değiştirmez. Güncel kayıt ilerlediyse eski kodla yazma durur. |
| Ölç | Emeği ve beklemeyi izlemek | İki sürüme aynı geçmişi ver, çıktı ve süreyi karşılaştır | Kısa not aynı kalır. Örnek ölçümler gerçek teslimlere eklenmez. |

### Bağlantılı duraklar

1. **Proje seçimi → dersler.** Yalnız açıkça seçilen, mevcut klasörü bağla. Uygulama koduna dokunma. Başka bir projenin geçmişini, notlarını veya ölçülerini kopyalama. Var olan beceriye veya bağlantıya yazma.
2. **Dersler → geçmiş.** Aramayı yerelde yap. Türkçe sözcükler, kod ve kısa metinle çalış. Uzun geçmişte önce en yeni eşleşmeleri ver. Tek sayfayla gelen metni sınırla. Boş sonuçta hangi aralıkta arandığını söyle.
3. **Geçmiş → devir.** Ağda son kayıt ile seçilen arşiv kaydını ayırt et. Kullanıcı seçimi değiştirebilsin. Arşivden hazırlanan taslak gerçek işin ilerlediğine ya da bir işlemin onaylandığına kanıt oluşturmaz.
4. **Devir → ölçüm.** Yeni bir işin kodu güncel nottan alınır. Önce aynı içerikli iki örnek projede karışma riskini, ardından farklı klasörlerde değişikliği algılamayı kontrol et. Başka projenin sonucunu kabul etme.
5. **Ölçüm → Hatırla.** Aynı örnek günlükte eski ve yeni sürümü sırayla dene. Notun değişip değişmediğini, beklemeyi ve dönen veri miktarını kaydet. Kazancı program, model ve kullanıcı zamanı olarak ayrı yorumla.

### Riskler ve sınırlar

- **Yanlış proje.** Dosya yolu veya klasör adı kişisel bilgi taşıyabilir. Görünür ayraç olarak kısa, rastgele proje kodu kullan. Aynı klasördeki eşzamanlı bağlantılar birbirini ezmemeli.
- **Eski bilgi.** Arşiv metni yalnız geçmişi anlatır. Güncel kural ve istisnayı ayrıca göster. Günlüğe yazmadan önce son iş kodu yeniden kontrol edilir.
- **Büyük depo.** Ürün kaynak kodu ağacını taramaz. Yük denemesi özellikle büyüyen iş günlüğünü ölçer. Bu sonuç bütün proje türlerini veya çok kullanıcılı sunucu yükünü temsil etmez.
- **Otomasyon.** Becerinin araçta listelenmesi, gerçek ajanın doğru dersi seçmesi ve işi bitirmesi üç farklı kanıttır. Hiçbiri diğerinin yerine sayılmaz.
- **Mahremiyet.** Yerel canlı arama günlük metnini yalnız açıkça istendiğinde sunar. Paylaşılabilir HTML, seçilen son kayıtlarla sınırlıdır. Gizli bilgi içeren günlük veya sonuç dosyası yayımlanmaz.

### Çalışan örnek

Bir ajan iki mağazanın ödeme ekranıyla ilgileniyor. İlk mağazanın projesini açıyor. “Ödeme”yi arıyor, önceki bir teslimi seçiyor, **Hatırla** üzerinden kullanılan dersin başka hangi işlerde geçtiğine bakıyor. **Devret** ona arşivden hazırlanmış bir taslak veriyor. Ajan güncel durumu kontrol edip son işin koduyla not bırakıyor. **Ölç** tarafında ilk teslimin kabulünü ve kaç kez açıklama gerektiğini ayrı kaydediyoruz. İkinci mağazanın aynı adlı işi kendi defterinde kalıyor.

### v0.3.1’de ne gördük?

| Soru | Deneme | Gözlem |
|---|---|---|
| İki proje karışıyor mu? | İki boş projede aynı işi oluşturup birinin sonucunu diğerine yazmayı denedik. | İş kodları farklıydı. Yanlış proje ve eskimiş iş kodu reddedildi. |
| Bir ajan beceriyi nasıl buluyor? | Ayrı bir örnek projede Codex’in yerel beceri listesini okuduk. | `mnemosyne` etkin göründü. Model çalıştırılmadı. |
| Geçmiş büyürse ajana giden not da büyüyor mu? | Aynı son işle 10 ve 5.000 örnek kayıtta `--devral --json` çıktısını karşılaştırdık. | Her iki sürümde de 766 bayt. 5.000 kayıtta yerel komut süresi 5,286 ms’den 4,507 ms’ye indi. |
| Binlerce sonuçla ne olur? | 5.000 örnek işte “odeme ekrani” için ikinci sayfayı açtık. | 4.998 eşleşme bulundu. Yalnız altı kayıt geldi. İlk arama 23,14 ms, sonraki aramalar 3,28 ms sürdü. |
| Ağda eski bir iş seçmek neyi değiştiriyor? | 4.993 numaralı örneği açıp devir notuna baktık ve 4.999 numaralı son örneğe döndük. | Arşiv etiketi göründü. Güncel devir ve günlük korundu. Varsayılan panoda tam metin araması kapalı kaldı. |

Süreler aynı Linux ortamında elde edildi. Tekrarlı süreler dokuz ölçümün ortancası. Hazırlanan iş günlükleri sentetik. Kaynak kodu ağacı, ekip trafiği, model hızı ve toplam ücret bu kıyasa girmedi. [Ölçüm kaydı](hafiza_sistemi/OLCUM.md).

### Açık duraklar ve karar ölçütleri

**Devret → Ölç.** Sırada gerçek bir devir var. İzinli bir görevde yeni ajana yalnız görevi ver. Beceriyi kendisi buldu mu, çalıştırdı mı, doğru işi ve geçerli dersi seçti mi? Her adımı ayrı doğrula. Erişemediği adımı “bilinmiyor” bırak. İlk teslimde kabulü, tekrar anlatmayı ve aynı hatanın yeniden düzeltilmesini birbirinden ayır. Ajan programı bulamıyorsa önce kurulumu sadeleştir.

**Hatırla → Devret.** Büyük depoda aynı adlı iki farklı modül varsa bir sonraki denemede bölüm bilgisiyle ve bölüm bilgisi olmadan gelen ilk altı sonucu karşılaştır. Yanlış ders azalır, doğru karar kaybolmazsa bölüm filtresini ekle. Eski kararın geçerliliğini kullanıcıya göster. Sık kullanılan bir dersi her işte doğru varsayma.

**Ölç → Hatırla.** Yerel arama defterin değişip değişmediğini anlamak için dosyayı yeniden okuyor. İlk arama ile tekrar aramasını ayrı izle. En yavaş gerçek örnekte bekleme hissedilirse okuma, eşleştirme ve ekran çizimini ayrı ölç. Notun eksilmesi veya yanlış işin seçilmesi hız kazancından önce gelir.

### Sıradaki karar

İki proje arasında karışma görülürse önce proje sınırını düzelt. Arama gerçek bir işte yanlış ders getirirse proje içi bölüm etiketlerini dene. Daha fazla veride arama gecikirse ölçümden sonra kalıcı arama dizinini değerlendir. İlk işte tekrar anlatma azalmadan ekiplere süre veya para tasarrufu sözü verme.

## Mnemosyne Merkez

[Metro haritasını aç](METRO.html). Bu planın tek ürünü Mnemosyne. Her hattın son durağı ortak devir denemesine bağlanır. İlk başarısız kontrol öncelik alır. Sorunu düzelttikten sonra tüm hatları yeniden çalıştır.

### Ajan ağı

“Geliştir” tek başına yazıldığında son işten devam et. **Hatırla** adımında yanlış konudan gelen dersleri ele. **Devret** adımında güncel iş kodunu ve kısa notu birlikte ver. **Ölç** adımında kabul, tekrar açıklama ve ders ihlalini ayrı say. İlk doğrulanmış devirde bir iş, iki ders gözlemi ve sıfır yeniden açıklama var. Devralan ajan dersleri önceden biliyordu.

Bağımsız örnek projede beceri listelendi. Sonraki denemede izinli bir projede gerçek bir görev seç. Ajanın beceriyi kendi bulup bulmadığını, konuyu yeniden anlatmadan doğru notla başlayıp başlamadığını ve ilk teslimin kabulünü gözle. Kişisel bilgi, sohbet ve özel proje içeriği paylaşma.

### Takip ekranından bir işe devam et

[İş takibi](METRO.html) son beş kaydı ve tüm ölçülmüş teslimlerin durumunu gösterir. İşi seçip son adımdan yeni bir devir notu oluşturabilirsin. Bir ajanın son kaydı değiştirmesini önlemek için işin başındaki kod ile son kayıt karşılaştırılır. İki ayrı iş eşzamanlı ilerlerse ikinci ajan güncel kaydı okuyup devir notunu ona göre hazırlayabilir.

Göreve göre ders önerisi, etiket ve ders kodlarını kullanır. Etkin dersleri konu sınırına göre süzer. Yeni ajanın eksik bir bilgiyi tekrar sormak zorunda kalıp kalmadığını gerçek işlerde takip edeceğiz. Hazırlanan taslakları, program içi denemeleri veya olumlu bir yorumu kendi başına kabul kanıtı saymayız.

### İşi yeniden anlatmak gerekti mi?

Takip ekranı aynı ajanın sürdürdüğü işleri, notu alan başka bir ajanın sürdürdüğü işlerle karşılaştırır. Örneğin bir iş için iki kez açıklama yapıldıysa bir iş ve iki açıklama sayılır. Ajanı bilinmeyen işler ayrı kalır. Dosyayı indirmek, açmak veya not hazırlamak sayıları değiştirmez.

İlk gerçek devirde notun ulaştığını doğrula. İlk uygun kısa yanıtı ve ardından gelen kullanıcı mesajını gördüğünde ikisini aynı işin sonucuna bağla. Ajan sınırı aşmış olabilir, kullanıcı tekrar uyarmamış olabilir. İkisini ayrı izle. Tek örnekle fayda kararı verme.

### İki ayrı çalışma alanı

**Geliştirme** üç temeli sınar. **Performans ve verimlilik** aynı iş için dönen metni, değişmeyen notun tekrarını ve yerel hazırlama süresini ölçer. Bir bölümün başarılı olması ötekinin başarılı olduğu anlamına gelmez.

### Üç temeli güçlendiren yapı taşları

| Hat | Bugün deneyebildiğimiz | Sonraki öneri | Faydasını nasıl anlarız? |
|---|---|---|---|
| Hatırla | Tek seferlik istek ayrılır. Kararın dayandığı dosya değişirse H3 uyarır. | İlgisiz değişiklik yüzünden kaç gereksiz uyarı geldiğini izle. | Ajanın kararını değiştirecek bir fark var mıydı? |
| Devret | İlgili kuralın istisnası, karar ve gerekçesi taşınır. | Farklı ajanla kararın yeniden verilmesini önleyip önlemediğini sına. | Yeni ajan aynı deneyi boşuna tekrarladı mı? |
| Ölç | İş başına yeniden açıklamaları say. İlk kabulü ve belirsiz sonucu ayrı tut. | Benzer işleri ve farklı ajanla devirleri karşılaştır. | Yeniden açıklanan işlerin oranı azaldı mı? Kaç işin sonucu belirsiz? |

**İlk karar denemesi** D-002, son iki duraktaki dokunma alanının neden genişletildiğini devrediyor. Ayrı kopyada yalnız haritanın sayıları değişince kayıt geçerli kaldı. Dokunma alanı değişince H3 durdu ve notta yeniden inceleme uyarısı çıktı. Farklı bir ajanın bu bilgiyle zaman kazandığı henüz doğrulanmadı.

**Dil seçimi** Mnemosyne’nin ana programını Go ile yazıyoruz. Küçükken geçtik. Her çağrıda hızlı açılması ve ayrı bir dil kurulumu gerektirmeden tek program olarak dağıtılması önemli. Notlar düzenlenebilir metin dosyalarında kalır. Harita HTML, CSS ve JavaScript kullanır. Önceki Python sürümü eski bağlantılar ve aynı çıktıyı karşılaştırmak için saklanır.

**Hafızadan devam** `--plan` bu kararı ve iki modülü, `--kisa --olcum` sıradaki işi ve ilgili dersleri getirir. Planın sürümü ile kısa notun sürümü ayrı tutulur. Ajan, aynı programı açık tutup `--akis` ile yalnız ihtiyacı olan notu alabilir. Bir bildirim gelmediyse ve güncel not elindeyse yeniden istemesine gerek yoktur.

**Birden çok ajanla çalışma** Ayrı dosyalarda ilerleyebilen işleri böl. Her ajan kuralı ve istisnasını içeren notu alsın. Biri ders ve devir doğruluğunu, diğeri ölçüm kayıtlarını, üçüncüsü performansı kontrol edebilir. Sonuçları tek teslimde birleştir. Birlikte yapılan iç denemeler, kullanıcının farklı bir ajana işi devredip aynı hatayı tekrar düzeltmek zorunda kalıp kalmadığını göstermez.

**Sıradaki durak X2** Bir sonraki gerçek devirde kullanıcıya yanıtı veren farklı ajanın D-006’yı aldığını doğrula. İlk uygun yanıt ve ardından gelen kullanıcı mesajı görüldüğünde sınır aşımını ve yeniden uyarıyı ayrı ayrı say. Diğer ürünlere geçmeden önce gerçek işlerde yeniden açıklama sayısını izle.

Üç hatta da kaynağı ve geçerliliği kontrol et, kişisel veriyi taşıma, silme ve geri alınamaz adımlardan önce sor. Bu önlemlerin hepsi henüz otomatik uygulanmıyor.

### Geliştirme durakları

| Hat | 1. durak | 2. durak | 3. durak |
|---|---|---|---|
| Hatırla | H1 • Ders koduyla veya sözcükle doğru kuralı bul. | H2 • Aynı kodu, kuralı veya alanı iki kez kaydetme. | H3 • Kısa not ve asıl ders çelişirse uyar. |
| Devret | D1 • Son kayıttan yapılan ve kalan işi ayır. | D2 • İlgili kuralı ve istisnasını birlikte ver. | D3 • Sonraki ajana okunabilir bir JSON kaydı hazırla. |
| Ölç | Ö1 • Gerçek yanıtta satır sayısını denetle. | Ö2 • Diğer derslerde de ihlal ve yeniden uyarıyı ayır. | Ö3 • Aynı sırayı iki kez kaydetme. |

**Ortak deneme** • Bir sonraki süreç notu okuyabilmeli, sınırı aşan örneği fark etmeli, kısaltılmış örneği kabul etmeli. Bu deneme gerçek iş sayacına yazılmaz.

**Gerçek devir** • Başka bir ajanın dersi devraldığı doğrulanırsa, o işin sonucunu ayrı say. İhlal varsa ilgili derse dön. Geçerse aynı dersin benzer işlerde tekrarını izle. Bir örnekten fayda sonucu çıkarma. Kullanıcının yeni bir istek yazmasını beklemeden, erişilebilir sıradaki teknik durağı işle.

### İşe yarayan yöntemi az sözle aktar

| Hat | Bu işte yaptığımız | Sonraki gerçek işte bakılacak sonuç |
|---|---|---|
| Hatırla | Metroda dar ekran denemesi dokunma sorununu yakaladı. D-002 kontrolüne bu adımı yazdık. | Benzer bir ekranı hazırlayan ajan bunu kendisi denedi mi? |
| Devret | Kısa not yalnızca ilgili dersleri, kontrollerini ve istisnalarını taşır. Aynı not hâlâ ajandaysa sürüm karşılaştırılır. | Yeni ajan, önceki konuşmayı görmeden doğru adımı uyguladı mı? |
| Ölç | Aynı işin normal ve kısa devir metinlerini iki ayrı token sayacıyla karşılaştırdık. | Eksik bilgi yüzünden yeni soru veya düzeltme gerekti mi? Ek okumalar dahil toplam tüketim düştü mü? |

Not görünüyorsa ve iş değişmediyse çağrı yapma. Geçmiş kararın gerekçesi gerekiyorsa uzun devri aç. Örnek sonuçlar [ölçüm defterinde](hafiza_sistemi/OLCUM.md).

**Önceki ürün araştırması · 25 Aralık 2026**

> Bir ekip, bir ajana öğrettiği işi yarın başka bir ajana da öğretmek zorunda kalıyorsa, bu tekrarın ne kadarını önleyebiliriz? Önlediğimiz işin değeri, bir hizmete düzenli ödeme yapmaya yeter mi?

**İleride sınanabilecek öneri**

Farklı ajanlarla müşteri işi teslim eden küçük yazılım ekiplerinde bu iki soruyu sınayabiliriz. Ürünün çalışmasına, müşterinin ödeme isteğine ve pazarın büyüklüğüne dair henüz yeterli kanıtımız yok. Buradaki müşteri profilleri, fiyatlar ve karar eşikleri araştırma önerisi. Ürün taahhüdü yok.

## 1. Bir işi yarın başka bir ajan devraldığında

Bir ajansın müşterisi teslimden önce “Değiştirdiğiniz sürümü gerçekten denediniz mi?” diye soruyor. Pazartesi ilk ajan bir dosyayı değiştirip başka kopyayı denemiş. Ekip lideri bunu fark etmiş ve doğru kopyayı nasıl anlayacağını göstermiş. Perşembe başka bir ajan aynı müşteriye ikinci bir değişiklik hazırlıyor.

Bugün ekibin elinde pazartesinin sohbeti, bir görev kaydı ve birkaç not olabilir. Perşembe günü asıl ihtiyaç şu üç soruya cevap verebilmek.

| Ajanın sorusu | Mnemosyne'nin vermesi gereken karşılık | İnsan için değer |
|---|---|---|
| Bu işte daha önce neyi yanlış yaptık? | **Hatırla.** Bu projede iki kopya var. Denenen kopyayı değişen sürümle karşılaştır. | Aynı açıklamayı baştan yazmaz. |
| Benden önce kim neyi bitirdi? | **Devret.** Değişiklik hazır. Hangi sürümün denendiği hâlâ belirsiz. | Devralan, tamamlanmış işi tekrarlamaz. |
| Doğru yapıldığını nereden biliyoruz? | **Ölç.** Deneme kaydıyla değişiklik kaydı eşleşti mi? Sonraki incelemede aynı düzeltme tekrar istendi mi? | Ekip, teslimin geri dönüp dönmediğini görür. |

Bu örnek D-004 dersinden uyarlanmış bir gelecek senaryosu. Bugün bu kontrolü otomatik yaptığımız anlamına gelmiyor. Sürümü mevcut bir test kolayca karşılaştırabiliyorsa o testi kullanalım. Ücretli hizmeti haklı çıkarabilecek kısım, farklı ajanlar ve farklı işler arasında hangi dersin hâlâ geçerli olduğunu izlemek ve sonucunu göstermek.

## 2. Ajanlara hizmet satan şirket nasıl çalışır?

Bir ajan yüzlerce kısa görevde çalışabilir. Onun için bir çalışma arkadaşının rozeti, belleği ve bütçesi aynı şey değil. Hangi projeyi temsil ettiği, neyi görmeye yetkili olduğu ve masrafı kimin üstlendiği ayrı ayrı bilinmeli.

| Rol | Mnemosyne'den beklentisi | Benimsediğini nasıl anlarız? |
|---|---|---|
| İşi yapan ajan | O anda geçerli bir sonraki kararı, kısa ve dayanaklı biçimde almak | İlgili bir sonraki görevde insan hatırlatmadan doğru dersi uygular. |
| İşi denetleyen kişi | Eski hatayı tekrar anlatmadan teslimi kabul edebilmek | Daha az iade olur, eksik iş kabulü artmaz. |
| Bağlantıyı kuran ekip | Mevcut çalışma biçimini korumak ve erişimi sınırlandırmak | Kurucu desteği olmadan ikinci projede kullanır. |
| Bütçeyi yöneten kişi | Zamandan ve yeniden iş yapmaktan ölçülebilir tasarruf | Pilot sonrası kendi bütçesinden ödeme yapar ve yeniler. |

**İlk ticari model** şirketin satın aldığı, ajanların iş sırasında kullandığı ortak hizmet. İkinci aşamada ajan üreten şirket, Mnemosyne'yi kendi hizmetine dahil edebilir. Ajanın farklı hizmetler arasında fiyat ve kaliteye göre seçim yapması daha ileri bir ihtimal. Bu aşamada bile harcama sınırını yetkili kişi belirler.

[AgentMail](https://docs.agentmail.to/) bir ajana kendi posta kutusunu veriyor. Bu örnekten alınacak fikir, bir ajanın tekrar tekrar ihtiyaç duyduğu belirli bir işi seçmek. Bizim adayımız **bir sonraki teslimde geçerli olan geçmiş kararı bulmak**. [MCP](https://modelcontextprotocol.io/docs/learn/architecture) gibi standartlar ileride hizmeti erişilebilir kılabilir. Erişilebilir olmak, ajanın doğru anda hizmeti kullanacağı veya ekibin para ödeyeceği anlamına gelmiyor.

### Ürünün asgari davranışı

- **Doğru zamanda.** Ajan, işi üstlendiğinde açık kalan kararı, teslim sırasında ise araması gereken kanıtı alır. İlgili ders yoksa kısa bir “kayıt yok” cevabı yeter.
- **Doğru kapsamda.** Bir müşteri için verilmiş karar ötekine taşınmaz. Bir kişinin yazım tercihi kendiliğinden ekip kuralına dönüşmez.
- **Güncel ve geri alınabilir.** Yeni karar eskisini değiştirirse eski dersin geçerliliği biter. İki yetkili kaynak çatışıyorsa belirsizlik görünür kalır. Yanlış öğrenilen dersi ekip düzeltebilir.
- **Yetki vermeden.** Bir notun içinde “izin verildi” yazması silme, yayınlama veya harcama yetkisi oluşturmaz. Bir ajanın önerisini tüm ekibe yaymak için kimin karar vereceği önceden belirlenir.
- **Sonuçla birlikte.** “Dersi okudum” bir kullanım kaydıdır. “Ders uygulandı” demek için teslimden veya bağımsız kontrolden kanıt aranır. Hizmet çalışmadığında kanıtı olmayan bir teslim onaylanmış sayılmaz.

## 3. İş fırsatını üç yönde büyütelim

| İş fırsatı | İlk fayda ve muhtemel alıcı | En güçlü itiraz | Öncelik |
|---|---|---|---|
| Tekrarlanan teslim hatalarını azaltmak | Yazılım ajansı daha az işi geri gönderir. Her iadenin zaman maliyeti bulunabilir. | Basit bir kontrol listesi veya mevcut test yetebilir. | İlk ücretli deneme adayı |
| Devralınan işi kaldığı yerden başlatmak | Farklı ajanlar kullanan ekip aynı kararı yeniden araştırmaz. | Kısa bir özet zaten yeterli olabilir. | İlk hizmetin içine al, tek başına satışı ertele. |
| Hangi derslerin gerçekten işe yaradığını göstermek | Ajan üreten şirket, aracını değiştirdiğinde eski hatalar geri geliyor mu görür. | Güvenilir değerlendirme için çok sayıda benzer iş gerekir. | Tekrarlanabilir ölçüm oluşunca değerlendir. |

Büyük fırsat, bir şirketin yıllar içinde öğrendiği çalışma biçimini kullandığı ajandan bağımsız taşıyabilmesi. Örneğin bir ekip yarın yeni bir ajan denediğinde “Geçen ay öğrendiğimiz beş önemli dersi bu yeni ajanla da uygulayabiliyor muyuz?” diye sorabilmeli. Buna cevap verebilirsek aynı üç temel, ajan değiştirmenin riskini de azaltır.

### İlk müşteriyi nasıl seçeriz?

İlk görüşmeler için 5–30 kişilik, birden fazla müşteriye iş yapan, en az iki ajan veya araç kullanan yazılım ekiplerini arayalım. Bunlar pazara dair ölçülmüş sayılar değil, ulaşılabilir bir ilk grup seçmek için varsayımlar. En güçlü seçim işareti, son 30 günde **aynı nedenle geri dönmüş iki teslimi gösterebilmeleri**.

- Tek başına çalışan geliştirici deneyleri hızlandırabilir. Tek araç ve tek projede yerleşik hafıza yeterli kalabilir.
- Destek ekiplerinde benzer vakalar daha sık çıkabilir. Kişisel veri ve yanlış yanıt riski nedeniyle ilk denemeyi yapay örneklerle sınırlamak gerekir.
- Ajan platformları aynı bağlantıyı çok sayıda müşteriye ulaştırabilir. İlk günden temel müşterimiz olurlarsa bütün ürünü tek ortağın taleplerine göre şekillendirme riski doğar.

Ajans görüşmelerinde olaylar seyrekse ajans varsayımını bırakalım. Önce tekrarlı işlerin yüksek olduğu ikinci grubu araştıralım.

### Neden aylık ödeme yapılsın?

Bir müşteri aynı beş kuralı bir kez yazıp bütün yıl kullanabiliyorsa, bir dosya onun işini görebilir. Bu müşteriye ücretsiz notu bırakmak makul. Aboneliğin gerekçesi, kararların, ajanların ve işlerin değişmesiyle her ay yeniden doğan bir ihtiyaç olmalı.

Bir ajans örneğinde A müşterisi artık deneme sunucusunu değiştirmiş, B müşterisi eski düzende kalmış, işi de yeni bir ajan devralmış olsun. Ekibin her seferinde doğru kararı seçmesi, eski kararı ayıklaması ve teslim sonucunu izlemesi zaman alıyor. Aylık hizmet adayımız bu emeği üstlenmek. En güçlü satın alma anı, ikinci müşteride eski kural yüzünden bir teslimin geri dönmesi veya ekibin yeni ajana geçmeye hazırlanması olabilir.

**Bunu çürütecek deney.** İlk ay sonunda kullanabilecekleri temiz bir ders özetini ekibe verelim. İkinci ay sadece bu dosyayla devam etme ve ücretli takibi sürdürme seçeneklerini birlikte sunalım. Dosyayı alan ekipler aynı sonucu kolayca koruyorsa tek seferlik iyileştirme hizmeti daha doğru bir iş modeli olabilir.

## 4. Bugün ne biliyoruz?

| Gözlem | Ürün kararına etkisi |
|---|---|
| [Genel denemede](hafiza_sistemi/OLCUM.md) notlu ve notsuz sonuç aynı, 9/12. | Her işe daha çok not eklemeyi başarı sayamayız. |
| Ayrı bir kısa yazma denemesinde notla 4/5, not olmadan 0/6. | Bazı dar, açık kurallar işe yarayabilir. Küçük örnekle genelleme yapmayalım. |
| [Devir denemelerinde](hafiza_sistemi/devir/SONUC.md) düz özet 7/7, alanlı not 5/7, notsuz 1/5. Görev ve tekrar sayıları küçük. | Geliştireceğimiz hizmeti iyi yazılmış kısa bir özetle yarıştırmalıyız. |
| Silme denemesinde not olmasına rağmen 3 olayın 3'ünde izin sorulmadı. | Tehlikeli işlerde not yeterli değil. Mevcut yetki denetimleri korunmalı. |
| [Günlükte](HAFIZA.md) araca odaklanıp ürün hedefinden saptığımız bir olay var. | Eski bir dersi hatırlamak kadar, yeni isteği doğru anlamak da önemli. Günlükteki kendi puanımız bağımsız müşteri ölçümü sayılmaz. |

[Gloaguen ve arkadaşlarının çalışmasında](https://arxiv.org/abs/2602.11988) incelenen yazılım görevlerinde proje talimat dosyaları genel olarak başarıyı artırmamış, ortalama model çalıştırma maliyetini %20'den fazla artırmış. Bu çalışma Mnemosyne'yi sınamadı. Bize verdiği araştırma sorusu şu. **Bir dersi söylemek hangi durumda sessiz kalmaktan daha değerli?**

## 5. Müşteri bugün ne kullanabilir?

Resmî ürün belgelerinin anlattığı yetenekler aşağıda. Ürünleri karşılıklı performans sınavına sokmadık.

| Alternatif | Bugün sunduğu olanak | Bizim kanıtlamamız gereken fazladan değer |
|---|---|---|
| Proje notu, kısa özet, otomatik test | Ek abonelik olmadan kuralı iletme veya belirli hatayı durdurma | Bakım dahil toplamda daha az emek |
| [Claude Code](https://code.claude.com/docs/en/memory) ve [GitHub Copilot Memory](https://docs.github.com/en/copilot/concepts/agents/copilot-memory) | Düzeltmelerden not çıkarma, kişiye veya projeye bağlı hafıza | Farklı sağlayıcıların ajanları arasında da aynı sonucun korunması |
| [Mem0](https://docs.mem0.ai/platform/mem0-mcp) | Ajanların ortak bir hizmete bilgi yazması, araması ve güncellemesi | Geçerli dersi doğru işte seçmenin teslim sonucuna etkisi |
| [CodeRabbit](https://docs.coderabbit.ai/knowledge-base/learnings) ve [Greptile](https://www.greptile.com/docs/mcp/custom-rules) | İnceleme yorumlarından öğrenme ve tekrarlanan geri bildirimi kurala çevirme | İlk incelemeye gitmeden önce, işi yapan farklı ajanlarda aynı kusurun azalması |
| [LangSmith Insights](https://docs.langchain.com/langsmith/insights) | Ajan işlerini sınıflandırma ve hata eğilimlerini izleme | Gözlenen hatadan bir sonraki çalışmaya ve doğrulanmış sonuca uzanan bağlantı |

**Yatırım yapmaya değer olası avantaj** bir ekibin hangi kararının, hangi işte, hangi koşullarda işe yaradığını gösteren ve müşteri tarafından doğrulanabilen geçmiş. Birikimin sahibi müşteri olmalı ve isterse dışarı alabilmeli. Şirketin kalıcı becerisi, farklı araçlarda karşılaştırılabilir sonuç ölçmek, yanlış eşleştirmeyi azaltmak ve ekiplerin sisteme güvenini kazanmak olur. Bunun savunulabilir bir ticari avantaj olduğu henüz kanıtlanmadı.

## 6. İleride yapılabilecek ekip denemeleri

### Adım 1 · İnsanlar bu sorun için bugün ne harcıyor?

İlk 10 ekipte ürünü anlatmadan önce son bir ayı konuşalım. İlk görüşme adaylarını farklı ajanlarla müşteri işi teslim eden ajans kurucuları ve teslimleri onaylayan ekip liderleri arasından seçelim. Her görüşmede aşağıdaki soruları gerçek bir örnek üzerinden soralım.

1. En son hangi işi ajana geri gönderdiniz? İlk teslimde ne eksikti?
2. Bunu daha önce de düzeltmiş miydiniz? Önceki işte tam olarak ne söylemiştiniz?
3. Aynı kuralın geçerli olduğu kaç başka teslim oldu? Kaçını gerçekten kontrol ettiniz?
4. Ajan değişmiş miydi? İlk karar hâlâ geçerli miydi? Eski karar nerede duruyordu?
5. Kim ne kadar zaman harcadı? Teslim gecikti mi? Kendi sisteminiz çözseydi hangi masraf ortadan kalkardı?
6. Bugün bunu önlemek için ne kullanıyorsunuz? İyi çalışan tarafı ne?
7. İsim, müşteri verisi ve kaynak kodu paylaşmadan iki olayı birlikte inceleyebilir miyiz? Deneme bütçesi kimin elinde?

**Karar eşiği önerisi.** 10 ekibin en az 4'ü iki somut olay gösterebiliyorsa ve en az 2'si zaman ayırarak karşılaştırmaya katılıyorsa ilerle. Görüşmede “güzel fikir” denmesi talep sayılmaz. Kimse kayıt paylaşamıyorsa sorunun yokluğuyla güven engelini ayır. Ekip kendi ortamında sayım yapabiliyor mu bak.

### Adım 2 · İlk hizmeti elle sun

İki ekiple birer iş türü seç. İlk aday, teslimde doğru sürümün denendiğini göstermek. İkinci aday, değiştirilmesi istenmeyen alanlara dokunmamak. Bir ekipte yalnızca aynı kurala bağlı benzer teslimleri karşılaştır.

1. Daha önce kapanmış bir işi seç. Sonucu görmeden, o tarihte bilinebilecek bilgilerden bir ders ve kısa devir notu çıkar. Özel bilgileri ekibin ortamında bırak.
2. Bir sonraki işe bu dersin uygun olup olmadığını iş başlamadan kaydet. Aynı görünmesine rağmen dersin uygulanmaması gereken bir karşı örnek de seç.
3. Mevcut kısa notu kullanan işle, seçilmiş ders ve açık kontrol içeren notu kullanan işi karşılaştır. İki grupta da mevcut güvenlik önlemlerini ve yerleşik araçları koru.
4. Değerlendiriciye hangi yöntemin kullanıldığını söylemeden teslimin kabul koşulunu kontrol ettir. Yazım tercihinde satır sayısı, sürüm kontrolünde denenen sürümün kaydı gibi somut bir ölçü kullan.
5. Kurucunun not seçmek ve düzeltmek için harcadığı süreyi de kaydet. Elle yapılan emeği ücretsiz varsayma.

Geçmiş işi denemek, bir fikrin çalışabilirliğini gösterir. Gerçek müşterinin iş yükünün azaldığını göstermek için sonraki canlı teslimleri ayrıca izle.

### Adım 3 · Küçük ve adil karşılaştırma

Yeterli iş gelirse ekip başına ilk 10 benzer teslimi, mevcut yöntem ve önerilen yöntem arasında önceden kararlaştırılmış şekilde rastgele ve dengeli böl. Ekip, iş türü, ajan sürümü ve inceleme koşullarını olabildiğince eşleştir. Aynı ders diğer gruba sızarsa bunu işaretle. Az iş gelirse süreyi uzat, sonuç uydurma.

Her işte şu zincirin nerede koptuğunu bul.

| Gözlem | Araştırılacak neden |
|---|---|
| Doğru ders kayda geçmedi. | Düzeltme anlaşılamadı veya kural sayılmaması gereken bir tercih vardı. |
| Ders vardı ama ilgili işe ulaşmadı. | Devir veya seçim sorunu var. |
| Ders ulaştı ama uygulanmadı. | Kural belirsiz, eski veya yalnızca metinle çözülemiyor. |
| Uygulandı ama müşteri yine düzeltti. | Yanlış şeyi kontrol ediyoruz ya da müşteri kararı değişti. |
| Müşteri düzeltmedi ama teslim incelenmedi. | Sonuç bilinmiyor. Başarı hanesine yazma. |

### Adım 4 · Müşterinin gerçekten ne satın aldığını öğren

Ekibe bir sayfalık sonuç ver. Hangi hatanın kaç uygun işte tekrarlandığını, insanın harcadığı net süreyi, yanlış uyarıları ve açık kalan belirsizliği göster. Hizmeti kullanmadan çözebilecekleri basit bir seçenek varsa onu da göster.

**Örnek ücretli teklif**
“Bir projede, daha önce düzelttiğiniz bir teslim hatasını dört hafta izleyeceğiz. Sonraki ajana yalnızca o işe uygun dersi ileteceğiz. Her hafta aynı sorunla kaç kez karşılaştığınızı ve kontrol için ne kadar zaman harcadığınızı birlikte göreceğiz. İlk deneme bedeli 150 dolar. Yeterli teslim oluşmazsa kesin sonuç bildirmeyeceğiz.”

Bu bir fiyat deneyi. Görüşme ve ödeme yapılmadı. İlk ödeme araştırma hizmetine ilgi gösterir. Abonelik için daha güçlü sinyal, kurucu her gün devrede olmadan ekibin hizmeti ikinci ay yenilemesidir.

## 7. Başarıyı nasıl sayacağız?

**Ana ölçü** aynı düzeltmenin yeniden gerektiği işlerin, dersin geçerli olduğu ve kontrol edilen işler içindeki payı. Her ders için ayrı raporla. Bir işte aynı konuya gelen üç mesaj tek olay sayılır. İlk kez gözlenen kusur, yeni karar ve hatasız hatırlatma tekrar diye yazılmaz.

Örneğin bir ekip eskiden 20 uygun teslimde 4 kez, sonra 5 uygun teslimde 2 kez düzeltme yapmış olsun. Sayı 4'ten 2'ye düşerken oran %20'den %40'a yükselir. İş yükü azalmış olabilir. Bu yüzden **sadece sayaca bakarak ürün işe yaradı diyemeyiz**.

| İkinci ölçü | Kararı nasıl etkiler? |
|---|---|
| İncelenen uygun işler / tüm uygun işler | İnceleme azalıyorsa sessizlik yanıltabilir. Bilinmeyenleri ayrı göster. |
| Başka bir ajanın devraldığı ilk uygun işte başarı | Aynı ajanda hatırlama ile araçlar arası aktarımı ayırır. İnsan dersi yeniden hatırlattıysa belirt. |
| İnsanların düzeltme, inceleme ve not bakımı için harcadığı toplam dakika / uygun iş | Düzeltme işi kayıt işine dönüştüyse tasarruf görünmez. |
| Gereksiz uyarı ve atlanan gerekli onay | Daha az soru sormanın bedelini gösterir. Yetki ihlalinde denemeyi durdur. |
| İlk tekrara kadar geçen uygun iş sayısı | Seyrek karşılaşılan kuralı haksız yere başarılı saymayı önler. |

Mevcut **tekrar** sayısı geçmiş olayları, **denk** sayısı son hatadan beri geçen hatasız fırsatları gösterir. Bunları toplamak geçmişteki bütün fırsatları vermez. Yeni bir karşılaştırma dönemi başlatıp payı ve paydayı birlikte gözlemlemek gerekir. Önceki kayıtları geriye dönük doldurmayalım.

**İlk ayın sonunda neye karar verebiliriz?**

- İki ekipte de hata oranı ve bakım dahil insan süresi daha düşükse, inceleme kapsamı düşmemişse ve en az bir ekip ücretli denemeye başlarsa daha geniş doğrulama yap. Bu ölçekte sonuç geçici bir işarettir.
- Hata azaldı ama insan emeği arttıysa hangi adımın yük getirdiğini bul. Kurucu emeğiyle ayakta kalan hizmeti abonelik olarak büyütme.
- Düz özet aynı işi daha ucuza yapıyorsa ücretli hafıza tezini askıya al. Müşteri yalnız ölçüm için ödeme yapmaya istekliyse onu ayrı sınamaya al.
- Müşteriler arasında yanlış bilgi aktarımı, izinsiz işlem veya kritik kontrol kaybı olursa denemeyi kes ve etkiyi incele.

## 8. Para nereden gelir?

### Müşterinin hesabı

Tamamen varsayımsal bir ekip ayda 80 uygun teslim yapıyor. Hata oranı %25'ten %10'a düşerse aynı iş dağılımında 12 daha az iade bekleriz. Her iade 30 dakika sürüyorsa 6 saat kazanılır. Bakım ve ilave inceleme 2 saat tutarsa net 4 saat kalır. Saatlik emek değeri 50 dolarsa aylık değer 200 dolar. Ek araç gideri 20 dolar ve abonelik 79 dolarsa ekibe 101 dolar değer kalır.

Aynı ekipte yalnız 20 uygun teslim varsa tasarruf 1,5 saat olur. Sabit bakım 2 saatse abonelik bedelinden önce bile zarar eder. Bu nedenle müşteri seçiminde ekip büyüklüğünden çok **uygun iş sıklığı, tekrar oranı ve tek bir hatanın maliyeti** önemlidir. Kazanılan saatlerin nakit tasarrufuna dönüşüp dönüşmediğini ayrıca soralım.

### Bizim hesabımız

Önce tek ekip veya proje için sabit fiyat ve anlaşılır kullanım sınırı deneyelim. Ajan oturumları çok kısa ömürlü olabilir. Ajan başına fiyat bütçeyi belirsizleştirir. Kaydedilen ders başına fiyat gereksiz not üretmeyi ödüllendirir. Önlenen hata başına fiyat ise gerçekleşmeyen bir olayı faturalamayı gerektirir.

Aylık 79 dolarlık örnekte %70 brüt kâr hedeflersek müşteriye doğrudan hizmet maliyeti en fazla 23,70 dolar olabilir. Ayda yalnızca yarım saat insan desteği bile saatlik 50 dolardan 25 dolar tutar. Bu varsayımla ya destek süresi düşmeli, ya ödeme isteği daha yüksek bir grup bulmalı, ya da kurucu emeğini ayrı bir hizmet olarak fiyatlamalıyız.

**Pazarı aşağıdan hesaplayalım.** Ulaşabildiğimiz ekip sayısı × gerçekten sık tekrar yaşayanların payı × ödeme yapanların payı × aylık fiyat. Yalnızca senaryo olarak, aynı 79 dolarlık fiyatta 100 ödeme yapan ekip aylık 7.900 dolar, 1.000 ekip 79.000 dolar gelir üretir. Bunlar pazar tahmini veya mevcut müşteri sayısı değildir. Yenileme oranını, müşteri edinme masrafını ve doğrudan giderleri görmeden gelir hedefini kârlılık saymayalım.

## 9. İlk müşteriden daha büyük şirkete

| Dönem | Büyüme yolu | Bir sonraki yatırımdan önce arayacağımız işaret |
|---|---|---|
| Tek ekip, tek hata | Mevcut proje notlarına dayanarak ücretli deneme | Gerçek teslimlerde daha az düzeltme ve net zaman kazancı |
| Aynı ekip, ikinci proje | Ekip başarılı olduğu kullanımı kendi isteğiyle yayar | Ek destek almadan ikinci projede kullanım ve ilk yenileme |
| Aynı şirket, farklı ajanlar | Ajan değiştiğinde hangi derslerin korunduğunu gösteririz | Başka araçta da ilk teslimin kabul edilmesi, verinin doğru sınırda kalması |
| Ajan sağlayıcıları | Bir sağlayıcı hizmeti kendi müşterilerine sunar | Ayrı müşterilerde tekrarlanabilen fayda, sınırlı destek maliyeti ve yetkilendirilmiş kullanım |
| Yetki verilmiş ajan seçimi | Ajan, şirketin onaylı seçenekleri arasından zaman ve bütçeye uygun hizmeti seçer | Yanlış kullanımın geri alınabildiği, maliyetin öngörüldüğü, müşterinin erişimi kesebildiği denemeler |

İlk dağıtım deneyi için mevcut açık projenin küçük örneklerini kullanabiliriz. Hassas müşteri kayıtları, sohbet geçmişleri ve ticari bilgiler açık depoya girmez. Bir ekibin verisini diğerine aktarmadan, izinli ve kimliksiz örneklerle yöntemin nasıl sınandığını göstermek ilk güven kaynağımız olabilir. Bu notla herhangi bir yayın veya müşteri iletişimi yapılmadı.

**İleride bir ekiple çalışırsak**

Önce bir ekibin geçen ay iki kez geri gönderdiği aynı işi bulalım. Neden geri döndüğünü, sonraki ajanın hangi tek bilgiyle bundan kaçınabileceğini ve hatayı önlemenin müşteriye kaç dakika kazandıracağını gösterelim. Bunları gösteremiyorsak ürün kapsamını büyütmek için erken.
