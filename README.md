# Mnemosyne

Yapay zekâya bir şeyi bir kez düzeltince onu ikinci kez düzelttirmemek için küçük bir hafıza düzeni: düzeltmeler kısa derslere dönüşür, iş devredilirken yanında gider ve tekrarlar sayılır. Küçük denemelerle ölçüldü, kesin kanıt değil; bazı fikirler [AvenoxBeyin](https://github.com/avenoxai/avenoxbeyin) deposundan esinlendi.

**İşe başlamadan önce HAFIZA.md'yi oku, bitince Günlük'e tek satır yaz.**

## Projene kur (tek cümle)

Kod ajanına (Claude Code, Codex, Gemini CLI) şunu yaz:

> https://github.com/Mert544/Mnemosyne deposundaki kurulum/KUR.md dosyasını oku ve Mnemosyne'yi bu projeye kur. Kurmadan önce neyin değişeceğini bana göster.

Derleme ve Go gerekmez; yalnız düz dosyalar. Ayrıntı ve sınırlar: [kurulum/KUR.md](kurulum/KUR.md).

## Komutsuz taşıma: defter.html

`defter.html` dosyasını indirip tarayıcıda aç. `HAFIZA.md` seç ya da yeni defter başlat. "Defteri kopyala" ile sayfayı al, ChatGPT, Gemini ya da Claude'a yapıştır. Gelen cevabı kutuya yapıştır, ne ekleneceğini gör, onayla. Defter yalnız senin tarayıcında durur; ara sıra indirip yedekle. Gerçek bir ChatGPT ya da Gemini sohbetiyle henüz denenmedi.

## Başka bir ortamda devam et

[Güncel proje ve hafıza · main](https://github.com/Mert544/Mnemosyne/tree/main) · [Son hâli ZIP olarak indir](https://github.com/Mert544/Mnemosyne/archive/refs/heads/main.zip) · [Son iş ve sıradaki adım](https://github.com/Mert544/Mnemosyne/blob/main/HAFIZA.md)

Yeni ajana şu cümle yeterli.

> https://github.com/Mert544/Mnemosyne deposunun güncel main dalını kullan. Önce HAFIZA.md’yi, sonra README.md’yi oku. Günlük’ün son satırından devam et.

Mevcut kopyada önce `git status` ile yerel çalışmayı kontrol et. Temiz bir `main` dalında `git pull --ff-only origin main` ile güncelle. İki yerde ayrı değişiklikler varsa ikisini de koru. Bitirirken yapılan işi ve sıradaki adımı Günlük’e yaz. Kodla birlikte gönder ve GitHub’da son kaydı doğrula.

## Proje hafızası ve ajan ağı · v0.3.6

[**Hazır paketi indir · Linux, Windows x64 ve macOS (Apple Silicon)**](https://raw.githubusercontent.com/Mert544/Mnemosyne/paketler/Mnemosyne-v0.3.6.zip) · [Sürüm notları](https://github.com/Mert544/Mnemosyne/releases)

Paket, yayımlandığı günün kayıtlarını içerir. En son işleri görmek için aşağıdaki güncel takip ekranını kullan.

[**METRO.html dosyasını indir**](https://raw.githubusercontent.com/Mert544/Mnemosyne/main/METRO.html) ve tarayıcıda aç. Dosya tek başına, internetsiz çalışır. [Üç hattın planı](URUN.md#mnemosyne-merkez) aynı depoda.

- **Ajan ağı** açılınca son işi ve ona bağlı dersleri gösterir. “Geliştir” veya “Devam” yazarak son notu al. Yeni iş için örneğin “Telefon ekranındaki düğmeyi düzelt” yaz. **Çalıştır** ile notu incele.
- **Hatırla** hangi dersin neden seçildiğini açıklar. **Devret** kısa notu verir. **Ölç** ilk kabulü, tekrar anlatmayı ve gerçek devirlerdeki uyarıları ayırır. Bu üç düğme aynı işe bağlıdır.
- **Takip** son beş işi, bekleyen adımı, tekrarlanan dersleri ve teslimlerin durumunu gösterir. Bir satırı açıp **Bu işten devam et** seçeneğini kullan. **Tüm dersleri gör** ile kod veya kelime ara.
- **İşi devret** ekranında örneğin “Telefon ekranındaki düğmeyi düzelt” yaz. Dersleri gözden geçir. Notu kopyala veya metin olarak indir. Taslak sayfada kalır. Bu işlem ajana mesaj göndermez, günlüğe yazmaz ve bir işi tamamlanmış saymaz.
- **Metro** üç hattın duraklarını gösterir. **Verimlilik** not boyutunu ve hazırlama süresini gösterir. Bu ekranlar dosyanın son yenilenme anını yansıtır.

Ekran her yenilendiğinde günlük metinleri varsayılan olarak gizlenir. Yalnız iş kodları, tarihler, teslim sonuçları ve paylaşılabilir ders bilgileri görünür. Son beş işin **yapılan** ve **kalan** alanlarını da paylaşmak için içeriklerini kontrol edip `./mnemosyne --modul gelistirme --guncelle --gunluk` çalıştır. Tekrar açtığında güncel verileri görürsün. Derslerin kaynak ve kanıt alanları ekrana aktarılmaz.

### Kendi projemde nasıl kullanırım?

Örneğin paketin yanında `Ornek` adlı mevcut bir proje klasörün olsun. Paketi aç. Paket klasöründe aşağıdaki komutları çalıştır. Windows’ta `./mnemosyne` yerine `.\mnemosyne.exe`, macOS’ta (Apple Silicon) `./mnemosyne-macos` yaz.

```sh
./mnemosyne --bagla "../Ornek"
./mnemosyne --kok "../Ornek" --devral
./mnemosyne --kok "../Ornek" --pano --gunluk
```

İlk komutu yalnız bir kez çalıştır. İkincisi son işi gösterir. Üçüncüsü yerel panonun adresini verir. Adresi aynı bilgisayarda aç. **Geçmişte ara** veya `Ctrl+K` ile bir sözcük, ders ya da iş kodu ara. **Hatırla** içinden o dersin geçtiği işleri de açabilirsin. **Arşiv** etiketi eski bir işten taslak aldığını gösterir. **Son işe dön** ile güncel işi getir. Seçim yapmak kaydı değiştirmez.

- **Başka bir yapay zekâya taşı** `./mnemosyne --devral --tasi` programı bilmeyen bir yapay zekâya yapıştırılacak tek sayfa verir: sırada ne var, kararlar, tutmayan yollar, dosyalar, kurallar. Belirgin şifre, anahtar ve e-posta kalıpları kendiliğinden gizlenir ve uyarılır; her şeyi yakalamaz, göndermeden önce göz at. `--birak` anahtar ya da şifreye benzeyen kaydı reddeder. `--bagla` ayrıca yoksa `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` dosyalarını açar; hepsi yalnız deftere yönlendirir, var olana dokunulmaz. Sayfada denenmiş işler "bitti, yeniden yapma" diye ayrı durur. Dönen yanıtı `cevap.txt` olarak kaydedip `./mnemosyne --al cevap.txt` ile geri al; iş kodu yanıtın içinden okunur.
- **Geçmişe sor** `./mnemosyne --is-ara "kısa liste neden bırakıldı"`: Günlük, plan notları, ölçüm defteri ve ders kararlarından en ilgili üç kaydı kaynağıyla getirir; bulamazsa "Bu sözcüklerle bulunamadı" der, denenen sözü ve yakın başlıkları gösterir. Model ve ek program gerekmez. Başka sözcüklerle sorulan soruları kaçırabilir.
- **Ajan için** `./mnemosyne --kok "../Ornek" --is-ara "odeme" --sayfa 1 --json` en yeni altı eşleşmeyi getirir. “odeme” ile “ödeme” bulunur. Bir işin sonucunu yazarken o projenin iş kodunu kullan.
- **Kayıtlar için** `.mnemosyne` klasöründe ayrı bir günlük, ders defteri, ölçümler ve ağ oluşturulur. Başka projeden not alınmaz. Klasör kendi `.gitignore` dosyasıyla normal Git eklemelerinden korunur. Şifreleme veya cihazlar arasında eşitleme yok. Başka bilgisayarda aynı geçmiş gerekiyorsa bu klasörü güvenli ve özel biçimde taşı. Proje kodu klasörle birlikte taşınır.
- **Beceri için** `.agents/skills/mnemosyne/SKILL.md` eklenir. Bu küçük yönerge Git’te görünür. Mevcut farklı bir becerinin veya defterin üzerine yazılmaz. Ajanın programı bulabilmesi için güvenilir paket klasörünü komut arama yoluna ekle veya ajana programın tam yolunu ver. Proje içinde `mnemosyne --devral` en yakın bağlı klasörü bulur. Ayrı bir Git deposunun dışına çıkmaz.
- **Gizlilik için** `--gunluk` olmadan canlı panoda metin araması kapalıdır. Tek başına açılan HTML en fazla son beş işte arar. Tüm günlük yalnız yerel canlı panoda `--gunluk` ile aranır. Arama sorgusu modele gönderilmez.

[Ürün planı, geliştirme isteği ve ölçümler](URUN.md#v031--birden-çok-projede-aynı-ajanın-çalışması)

### Yerel otomasyon

`./mnemosyne --pano --gunluk` ile açılan ağ, ön plandayken beş saniyede bir kayıtların değişip değişmediğine bakar. Başka bir ajan iş bıraktığında boşta duran özet yenilenir. Bir görev yazıyorsan veya bir sonuç açıksa yeni kayıt bildirilir. Taslağın üzerine yazılmaz. `--gunluk` verilmezse iş metinleri gizlenir. Tek başına indirilen HTML son kayıtlı görüntüyü taşır.

Bu sürüm kurallarla çalışan yerel bir hafıza yardımcısıdır. Kendi kendine başka bir yapay zekâ başlatmaz, projeyi değiştirmez ve yazılan görevi bir modele göndermez. Bir notun hazırlanması teslim veya onay sayılmaz.

### Teslim sonucunu panodan kaydet

1. Paketi aç. Klasöründe `./mnemosyne --pano` çalıştır. Windows’ta `.\mnemosyne.exe --pano`, macOS’ta `./mnemosyne-macos --pano` yaz. Ekrana gelen adresi aynı bilgisayarda tarayıcıya yapıştır. İşlerin açıklamalarını da görmek için başlatırken `--gunluk` ekle.
2. **Takip → Sonuç ekle** ile işi seç. İlk teslim kabul edildi mi, kaç kez tekrar anlattın, kim devam etti? Kabul belli değilse **Henüz belli değil** seç. **Farklı ajan** için devir notunun ona ulaştığını doğrula.
3. İşte D-006 dersi varsa **İlk kısa yanıtı da ölç** seçeneğini kullanabilirsin. İlk uygun yanıtı ve sonraki kullanıcı mesajını görmüş olmalısın. Daha önce sayılan yanıtı tekrar ekleme. Yanıtı satır sayımı alanına yapıştırırsan tarayıcı boş satırları atlar. Yanıt metni sonuç dosyasına ve sunucuya gitmez.
4. **Sonucu kaydet** seçilince sonuç `hafiza_sistemi/OLCUM.md` dosyasına yazılır. Pano aynı ajanın ve notu alan farklı ajanın işlerini ayrı gösterir. Ajanı bilinmeyen işler karşılaştırmaya girmez. Sonucu belirsiz bir teslimi sonra netleştirebilirsin.

Pano yalnız bu bilgisayarda çalışır. Kapatmak için `Ctrl+C` kullan. Pano GitHub’a veri göndermez. Tek başına açılan HTML dosyasının sayılarını yenilemek için `./mnemosyne --modul gelistirme --guncelle` çalıştır.

**İki ortam arasında taşıma** için tek başına açtığın `METRO.html` içinde **Sonuç dosyasını indir** seç. Diğer bilgisayardaki yerel panoda **Dosyadan aç** ile son beş işten birinin sonucunu kontrol et. Dosyayı açmak kaydı değiştirmez. Kaydetmeden kapatabilirsin.

## Mnemosyne’yi çalıştır

Codex gibi skill okuyan ajanlar için aynı akışın kısa hali: [devir-al-birak](.agents/skills/devir-al-birak/SKILL.md). Codex, ayrı örnek projeye eklenen `mnemosyne` becerisini etkin olarak listeledi. Ajanın gerçek bir işte kendiliğinden kullanıp kullanmadığını ayrıca ölçeceğiz.

**Go, Mnemosyne’nin programlama dilidir.** Hazır pakette programı ve yanındaki notları aynı klasörde tut. Programın çalışması için Go ya da Python kurmak gerekmez. Komutlar dosyaları yerelde okur. Haritayı görmek için `METRO.html` dosyasını açman yeterli.

| İhtiyacın | Klasörde çalıştır |
|---|---|
| Sonuç kaydı için yerel pano | `./mnemosyne --pano` |
| Neden Go seçtik, hangi dallarda çalışıyoruz? | `./mnemosyne --plan` |
| Hangi işe devam edeceğiz? | `./mnemosyne --kisa --olcum` |
| Defterle kısa hafıza uyuşuyor mu? | `./mnemosyne --hafiza` |
| Ölçümlerden paylaşılabilir kanıt sayfası | `./mnemosyne --kanit` |
| Devralırken bekleyen teslimler, ders karnesi ve farklı ajansa devir kartı | `./mnemosyne --devral --otomatik --ajan ADIN` |
| Sonucu belirsiz teslimler | `./mnemosyne --bekleyen` |
| Ders başına gözlem, ihlal ve farklı ajan özeti | `./mnemosyne --karne` |
| Farklı ajana devrederken dersler ve kayıt komutları | `./mnemosyne --devir-karti` |

Windows PowerShell’de `./mnemosyne` yerine `.\mnemosyne.exe`, macOS’ta `./mnemosyne-macos` yaz. Program bulunduğun klasörden yukarı doğru en yakın bağlı `.mnemosyne` klasörünü arar; bulamazsa eski `HAFIZA.md` düzenine bakar, o da yoksa çalıştırılabilir dosyanın yanına gider. Git sınırının dışına çıkmaz. Başka bir kopya için `--kok KLASÖR` ekle.

**Kaynak koddan kurulum** için Go 1.23 veya daha yeni bir sürümle depo kökünde çalıştır. Go tarafında ek kütüphane gerekmiyor. Windows’ta çıktı adını `mnemosyne.exe`, macOS’ta `mnemosyne-macos` yap.

```sh
go test ./...
go build -trimpath -o mnemosyne ./hafiza_sistemi
./mnemosyne --plan
```

**Hata aşısı (deneme aşamasında):** Bazı dersler kısa bir denemeye dönüştü. `./mnemosyne --asi` yalnız durumları sorar, geçme ölçütünü göstermez. Cevaplar `--asi-puanla -` ile puanlanır. `--asi-karne` ders başına notlu ve notsuz sonucu verir. Ölçütler `hafiza_sistemi/ASI.jsonl` dosyasındadır ve kelime kalıbına bakar; yanlış geçirebilir ya da bırakabilir. Depoyu okuyabilen ajan ölçütleri görebilir. Kol başına üç koşudan önce hüküm vermez. Ders metni değişince eski notlu koşular sayılmaz. v0.4’ten beri yalnız **temiz** koşu sayılır: puanlatırken `arac` alanına sınanan ajanın araç çağrısı sayısını yaz. Araç kullanan ya da notsuz kolda ders cümlesini tekrar eden koşu **kirli**, sayısı verilmeyen **bilinmiyor** olur. Sayıyı program kendisi göremez. Cevaplar yalnız yerelde, `ASI_CEVAP.jsonl` dosyasında saklanır.

**Test gerçekten bir şey deniyor mu? :** `./mnemosyne --kirmizi "go test ./..." --dosya duzelttigin.go` komutu projeyi geçici bir klasöre kopyalar. Testi önce düzeltmeyle, sonra verdiğin dosyaları son git kaydındaki haline döndürerek koşar. `KANITLANDI` yalnız ilkinde geçip ikincisinde kalırsa yazılır. `BOŞ TEST` testin düzeltme olmadan da geçtiğini gösterir. Asıl klasördeki dosyalar değiştirilmez. Komut yazdığın test komutunu aynen çalıştırır. Testin derlenemediği ya da yüklenemediği görülürse `KANIT SAYILMAZ` yazar (Go, Python, Node, Jest, Rust koşucularının bilinen deyişleri). JavaScript’te olmayan bir işlevi çağırmak bunlara girmez; yazdırılan son satırlara yine bak. Git klasörünü okuyan testler kopyada çalışmaz.

**Sıkı kilit (isteğe bağlı):** `bekci.json` içine `"kirmizi": true` yazılırsa bekçi, kod değişip “düzelttim” dendiğinde bu kanıtı arar. Test 2 dakikada bitmezse işi kilitlemez, “sınanmadı” der. Kurulum ve sınırlar `hafiza_sistemi/bekci/OKU.md` içinde.

Devir ve görev notunda silme dersi her zaman tam gelir; seçilmeyen etkin dersler de altında tam metniyle gelir (küçük bir sınavda ajan yalnız adı verilen dersi hiç açmadı).

**Kendi ölçüm takımımız:** `./mnemosyne --olcut` sabit sorularla dört ayrı puan verir: hatırlama, devir, zarar (yersiz ders) ve maliyet (harf). Model çağırmaz. `--sakli DOSYA` geliştirirken bakılmayan ikinci takımı ölçer. Modelli sınav ayrıca yapılır.

**Üç küçük ek (deneme aşamasında):**
- `--gorev "işi anlat" --yer "harita"`: başka yere ait dersler saklanır, yalnız kodları anılır. `yalniz` yazılı dar ders çekirdeğe ve öteki dersler listesine yalnız yeri görevde ya da `--yer`de geçerse girer; konu etiketi tutarsa seçilen ders olarak gelir ve yeri yanında yazılır. Derse `yalniz: her` yazılırsa konu sözcüğü geçmese de gelir.
- `--taslak -`: `{"soz":"...","yer":"...","durum":"..."}` alır, ders ve alıştırma taslağı yazdırır. Deftere yazmaz; `yer` boş bırakılamaz: bir yer, “her yerde” ya da “belirsiz” yaz. Yeri kuralın cümlesine de yazar. Aynı konudaki eski dersi güvenle bulamaz; var olan kuralları listeler, karar sana ya da ajana kalır.
- `--ajan-karnesi`: notlu alıştırmalarda ajan başına zayıf dersleri gösterir. Üç koşudan azsa “yetersiz veri” der, ajanları sıralamaz.

**Paket çıkarmak için:** `hafiza_sistemi/main.go` içindeki sürümü artır. Linux ve Windows x64 ile macOS (Apple Silicon) için `CGO_ENABLED=0 go build -trimpath` ile `mnemosyne`, `mnemosyne.exe`, `mnemosyne-macos` derle. Yanlarına önceki ZIP'teki dosyaları ve Go lisansını (`GO-LICENSE.txt`) koy; `sinav/` ve `devir/` girmez. ZIP'i `paketler` dalına ekle, etiket ve sürüm aç, SHA-256'yı yaz, `Paket denemesi` iş akışını çalıştır.

**Test hattı** GitHub'daki `Paket denemesi` iş akışı paket `paketler` dalına gönderilince kendiliğinden başlar (elle de başlatılabilir). İş akışı dosyası `main` ve `paketler` dallarında aynı tutulur. Linux ve Windows'ta paket ikililerini dener. Linux'ta ayrıca iki açık kaynak projeyi bağlar; birinin kaydının ötekine karışmadığını ve yanlış proje sonucunun reddedildiğini doğrular. v0.3.3.1'den beri okur devir özellikleri de denenir: farklı ajan otomatik kartı, `--bekleyen`, `--karne`, `--devir-karti` ve performans verisiyle `--kanit` sayfası. Linux'ta jq ile, Windows'ta jq gerektirmeyen PowerShell doğrulamasıyla.

Her `main` gönderiminde ve PR'da `Go testleri` iş akışı Linux, Windows ve macOS'ta `go test ./... -count=1` çalıştırır; Linux'ta ayrıca `gofmt` ve `go vet ./...` denetlenir. Aynı üç sistemde `python3 -B hafiza_sistemi/bekci/sina.py` ve `python3 -B hafiza_sistemi/metro_test.py` da koşar. Windows'a özel dosya kilidi, harita yazımı ve bekçi zaman aşımı böylece gerçek Windows ortamında sınanır.

## Ajanın bir işi devralması ve bırakması

1. `./mnemosyne --devral` komutu son iş kodunu, sıradaki adımı, dersleri ve ölçümleri birlikte verir. `--json` ile makineye uygun çıktı alırsın. Devralırken bekleyen teslimleri, ders karnesini ve adın son günlük yazarından farklıysa farklı ajan devir kartını da kendiliğinden almak için `./mnemosyne --devral --otomatik --ajan ADIN` çalıştır. ADIN kendi ajan adındır; `--birak` kaydındaki `ajan` alanıyla aynı yazılır. Bu ekler yalnız okur. `--gorev "geliştir"` ve `--gorev "devam"` aynı işlevi görür. Yeni bir iş için `./mnemosyne --gorev "Telefon ekranındaki düğmeyi düzelt" --json` çalıştır. Girdiden okumak için `--gorev -` kullan. Sonuçta kısa not, seçilen ders kodları ve sürüm gelir. Elinde önceki not varsa `--surum KOD` ekleyebilirsin.
2. Görev sözcükleri `DERSLER.md` içindeki etiketlerle karşılaştırılır. Bir sözcüğün başındaki her farklı etiket bir puandır. En çok üç ders önerilir. Açıkça yazdığın etkin kodlar ve eşleşen silme uyarısı bu sayı aşılsa da korunur. Eşleşme yoksa ders listesi boş gelir. Özellikle riskli işlerde önerileri mutlaka gözden geçir. Bir öneri izin vermez.
3. Başlangıçta aldığın `son_is` kodunu sakla. Sadece teslim sayıları ve kod gerekiyorsa `./mnemosyne --emek --json` kullan. Bitirirken **yalnız paylaşılabilir bir özet** bırak. Aşağıdaki KOD yerine işe başlarken aldığın kodu yaz. Komut `HAFIZA.md` içindeki Günlük’e bir satır ekler. Aynı işi elle ikinci kez yazma.

```sh
printf '%s\n' '{"ajan":"Codex","yapilan":"Düğme büyütüldü.","kalan":"Dar ekranda dokunmayı kontrol et.","dersler":["D-002"]}' | ./mnemosyne --birak KOD --json
```

Değişiklik yalnız bir yer için geçerliyse `"yer":"siper"` alanını ekle (en çok 40 harf). Günlük satırı "yalnız siper; dışında ne değişti, bak" uyarısıyla yazılır, devralan oraya da bakar.

Devralan karar, yapılan ve deneneni karıştırmasın diye iki alan daha var: `"karar"` henüz yapılmamış kararı, `"kanit"` yapılanın nasıl denendiğini yazar (karar 160, kanıt 80 harf). Uygulanmış karar `"uygulanan"` ile yazılır; kanıt yoksa devralana “uygulandı deniyor, kanıtı yok” diye gider. Kanıt yazılmazsa kısa not “yapıldı sayma” der. Bir hata düzelttiysen `"belirti"` alanına kullanıcının sorunu nasıl anlattığını yaz (en çok 160 harf, kişisel bilgi olmadan): sonradan “bu olmuş muydu?” diye o sözlerle aranır. Program kanıtın doğruluğunu denetlemez; kod için `--kirmizi` ile sınanabilir.

**Kaldığı yerden devam.** İki alan daha isteğe bağlıdır: `"tutmayan"` denenip işe yaramayan yol (en çok 80 harf), `"dosyalar"` devralanın baştan okumaması için dosya özetleri (en çok 12 satır, her biri `"yol: kısa özet"`). Her `--birak` dosyaların parmak izini `hafiza_sistemi/DOSYA_NOTU.json` içine yazar. `--devral` son işte ne yapıldığını, özeti hâlâ geçerli dosyaları, özeti eskiyen dosyaları ve son kayıttan sonra değişmiş ama nota girmemiş dosyaları (yarıda kalan oturum) söyler. Özet yalnız yol gösterir; değiştirilecek yer gerçek dosyadan okunur. Git yoksayılan dosyalar ve git olmayan klasörde değişen dosya listesi görülmez. `--birak` “düzeltildi” yazılıp kanıt verilmezse kayıt sırasında uyarır, kaydı engellemez. Aynı anda son kayıttan beri açılan dosyaları da sayıp gerekli olup olmadıklarını sorar (D-007).

Araya başka iş girmişse eski kodla yazma durur. Son notu okuyup yeni işle kendi çalışmanı bağdaştır. Ajan alanı en çok 40, yapılan ve kalan iş ayrı ayrı 240 karakter olabilir. Öteki alanların sınırı kendine aittir, bu 240’tan düşmez: yer 40, karar ve uygulanan 160, kanıt ve tutmayan 80, belirti 160, serbest not (`"not"`) 400. Taşan alanların hepsi tek hatada adıyla ve fazlasıyla yazılır. Tek satır ve kişisel bilgi içermeyen metin kullan. Kod listesi isteğe bağlıdır. Bu işlem kullanıcı geri bildirimi veya farklı ajan gözlemi sayılmaz.

## İki modül, altı bölüm

| Modül | Bölümler | Haritada ne görürsün? |
|---|---|---|
| Geliştirme | Hatırla · Devret · Ölç | Hangi kontrol geçti, nerede düzeltme gerekiyor? |
| Performans ve verimlilik | Not boyutu · Tekrar · Hazırlama süresi | Aynı işte ne kadar metin döndü, komut ne kadar sürdü? |

Üstten Metro veya Verimlilik görünümünü seç. Her bölüm son ölçümünü gösterir. Bir modülü yenilemek diğerinin sonuçlarını değiştirmez. İki modül de aynı Mnemosyne programının içindedir.

```sh
./mnemosyne --modul gelistirme --guncelle
./mnemosyne --modul performans --guncelle
```

Tek bölümü denemek için `--guncelle` yerine geliştirmede `--alt hatirla`, `--alt devret` veya `--alt olc` kullan. Performansta `--alt boyut`, `--alt tekrar` veya `--alt hiz` seç. Her komuta `--json` eklenebilir. Tek bölüm, tüm modülün kayıtlı sonuçlarını yenilemez.

Boyut ölçümü varsayılan olarak **karakter** sayar. Token saymak için Node.js ve güvendiğin bir `js-tiktoken` kurulumu gerekir. `MNEMOSYNE_TOKENIZER` değişkenine paketin kendi klasörünün tam yolunu ver. Örneğin `/opt/sayac/node_modules/js-tiktoken`. Bu isteğe bağlı sayaç `o200k_base` kullanır. Çalışmazsa bütün metinler karakterle ölçülür.

### Ölçüm veri seti

`./mnemosyne --modul performans --guncelle --veri` her ölçümü `hafiza_sistemi/VERI.jsonl` dosyasına tek satır olarak ekler. Kayıtta tarih, sürüm, platform ve birim bulunur; görev metni veya kişisel bilgi yoktur. `./mnemosyne --modul performans --veri` birikmiş kayıtların medyanlarını ve kısa not kazancını özetler; `--json` makineye okunabilir çıktı verir.

Kayıtlar **iç denemedir**; bağımsız şirket veya müşteri doğrulaması sayılmaz. Pazarlamada örnek sayısı, tarih ve platformla birlikte ve "kendi denememiz" etiketiyle kullanılır. İlk gerçek token ölçümü (3 kayıt, darwin/arm64, v0.3.2): normal not 370, kısa not 143 token; tek çağrı 157, iki çağrı 191 token. 27 Aralık 2026'da dördüncü kayıt (v0.3.3) eklendi; medyanlar aynı kaldı. Küçük örnekle genelleme yapılmaz.

Verimlilik ekranında **normal not ile kısa not** aynı işten hesaplanır. **İki çağrı ile tek çağrı** karşılaştırması ise eski `--emek --json` ve `--kisa --olcum` çıktılarının toplamını yeni `--devral` çıktısıyla kıyaslar. Yeni çıktı teslim toplamlarını taşımaz. Modelin girdi ve çıktı ücreti, konuşma geçmişi ve beceri metni hesaba dahil değildir. Sayaç yoksa değerler karakter cinsindendir.

P3 aynı kısa notu iki yolla hazırlar. Birinde Mnemosyne her defasında açılır. Diğerinde açık kalır ve aynı dosyaları yeniden okur. Gösterilen değer üç yerel ölçümün ortancasıdır. Model süresi ve ajanla veri alışverişi hesaba girmez.

### Kanıt sayfası

`./mnemosyne --kanit` kalıcı veri seti (`hafiza_sistemi/VERI.jsonl`) ile ders gözlemlerini ve teslim sonuçlarını (`hafiza_sistemi/OLCUM.md`) okuyup tek başına açılan `KANIT.html` sayfasını üretir. Sayfa medyan token ve süre sonuçlarını, ders başına gözlem, ihlal, yeniden uyarı ve farklı ajan sayılarını, teslim özetini ve sınırları gösterir. Yeni sayfa önce geçici dosyaya yazılıp tek adımda yerine konur; kaynak bozuksa eski sayfa korunur. `./mnemosyne --kanit --json` yalnız dosya adını, kayıt sayısını, tarih aralığını, sürümü ve kaynağı verir.

Sayfa yalnız toplu sayıları taşır; görev metni, kişisel bilgi veya ham `OLCUM.md` satırı içermez. Kayıtlar **iç denemedir; bağımsız doğrulama değildir**. 27 Aralık 2026'daki 4 iç deneme kaydıyla (3'ü v0.3.2, 1'i v0.3.3; darwin/arm64) üretilen [KANIT.html](KANIT.html) sayfasında medyan normal not 370, kısa not 143 token (≈ %61 azalma); iki çağrı 191, tek çağrı 157 token (≈ %18 azalma); değişmeyen not 5 token. D-006 gözlem/ihlal/yeniden uyarı 17/3/0, farklı ajan 2/0/0; teslim kaydı 9 iş, 2 ilk kabul, 7 belirsiz, 0 yeniden açıklama. Küçük örneklemle genelleme yapılmaz.

Bu komut ve sayfa v0.3.3.1 paketindedir.

### Bekleyen teslimler, ders karnesi ve devir kartı

Üç komut da yalnız okur; kayıt veya sayaç değiştirmez. Hepsi `--json` kabul eder. v0.3.3.1 paketindedir.

**Otomatik devir:** `./mnemosyne --devral --otomatik --ajan ADIN` üç eki devral yanıtına kendiliğinden ekler; ayrıca `--bekleyen`, `--karne` veya `--devir-karti` çağırmak gerekmez. Metin çıktısı devral notu, bekleyen listesi, ders karnesi ve (adın son günlük yazarından farklıysa) devir kartının arka arkaya hâlidir. `--json` çıktısında aynı bilgiler `bekleyen`, `karne` ve yalnız farklı ajanda `devir_karti` alanlarındadır. `--ajan` verilmezse veya son yazarla aynıysa (büyük/küçük harf farkı sayılmaz) kart eklenmez. `--otomatik` yalnız `--devral` ile kullanılır; `--surum` ile birleşmez. Bütün akış okurdur: dosyalara, sayaca, teslim sonucuna veya kabule yazmaz; yazma adımları yalnız gerçek kanıtla ayrıca çalıştırılır. 27 Aralık 2026'da gerçek dosyalarda `--ajan OpenCode` kart eklemedi (son yazar OpenCode), `--ajan Codex` kartı ekledi; ajansız çıktı 7 bekleyen teslim ve 15 derslik karneyi içerdi. Depodaki `devir-al-birak` becerisi ile bağlı projelere eklenen `mnemosyne` becerisi devralmada bu komutu kullanmayı söyler.

**Bekleyen kabul listesi:** `./mnemosyne --bekleyen` teslim kayıtlarına bakar, son durumu hâlâ `bilinmiyor` olan işleri en yeniden eskiye sıralar. Her satırda yalnız iş kodu, tarih ve etkin ders kodları bulunur; yapılan veya kalan iş metni yazılmaz. 27 Aralık 2026'da 7 bekleyen teslim görünür (9 işin 2'si ilk kabul). Sonucu öğrenince aynı kodla `./mnemosyne --teslim KOD --ilk-kabul evet|hayır --aciklama N` çalıştır (N en az kayıttaki sayı; ilk kabul `evet` yalnız N=0 ile, yeniden açıklaması olan işte `hayır`). `--json` çıktısı `son_is`, `toplam` ve `bekleyen` listesini verir.

**Ders karnesi:** `./mnemosyne --karne` etkin derslerin gözlem, ihlal, yeniden uyarı ve farklı ajan sayılarını sade dille yorumlar. 27 Aralık 2026'da 15 etkin dersten 2'sinde gözlem var: D-003 11 gözlem/0 ihlal, D-006 17 gözlem/3 ihlal; toplam 28 gözlem, 3 ihlal, 0 yeniden uyarı, farklı ajan 3 (0 ihlal, 0 uyarı). 13 derste gözlem yoktur. JSON her ders için sayıları ve durumu (`gozlem-yok`, `temiz`, `uyari-var`, `ihlal-var`, `ihlal-ve-uyari-var`) verir. Sayılar iç ölçümdür; az gözlemden genelleme çıkmaz, bağımsız doğrulama değildir.

**Farklı ajan devir kartı:** `./mnemosyne --devir-karti` son devrin derslerini `--devral` ile aynı kuralla seçer; iş kodunu, sıradaki adımı ve her ders için sıradaki gözlem numarasını verir. Temiz kayıt komutu D-006 için `./mnemosyne --kaydet N --uyari yok --ajan farklı`, diğer dersler için `./mnemosyne --ders KOD --kaydet N --ihlal yok --uyari yok --ajan farklı` biçimindedir. Kural aşıldıysa veya kullanıcı yeniden uyardıysa `yok` yerine `var` yazılır; D-006'da satır sınırı aşımını komut yanıttan sayar. Teslim sonucu `./mnemosyne --sonuc - --json` ile kaydedilirken `"ajan":"farklı"` kullanılır. Kart yalnız işi gerçekten farklı bir ajan devraldıysa geçerlidir; sayaçları kendiliğinden artırmaz. 27 Aralık 2026'da farklı ajan gözlemi yalnız 3'tür (D-006 2, D-003 1).

### Ajanlar için tekrar okumayı azalt

İlk kez gelen ajan planı ve kısa notu ayrı alabilir. Planın ve kısa notun sürümleri birbirinden bağımsızdır. Örneğin günlük değişse bile `./mnemosyne --plan --surum KOD` aynı planı tekrar göndermez. `--plan --json` da kullanılabilir.

Birden çok istek için programı `./mnemosyne --akis` ile açık tutabilirsin. Her satıra bir JSON nesnesi yaz. Her istek bir satır yanıt alır. Girdi kapanınca program çıkar.

| İstek | Sonuç |
|---|---|
| `{}` | Kısa devir ve ilgili ölçümler |
| `{"gorev":"Kısa bir Türkçe yanıt yaz"}` | Göreve uygun not ve ders kodları |
| `{"plan":true}` | Ürünün planı |
| `{"surum":"0123456789abcdef"}` | Eldeki kısa notun sürümüyle karşılaştırma |
| `{"plan":true,"surum":"0123456789abcdef"}` | Eldeki planın sürümüyle karşılaştırma |

Örnekteki 16 harf ve rakamı önceki yanıtın `surum` alanıyla değiştir. `degisti` doğruysa `not` alanını kullan. Yanlışsa elindeki not hâlâ geçerli. `hatalar` döndüğünde önce kaydı denetle. Akış dosyaya yazmaz ve önceki istekleri saklamaz.

**Eski bağlantılar** için Python 3.10 ve üzerindeki `hafiza_sistemi.denetle.ajan_notu()` korunuyor. Yeni işleri Go ile geliştir. Python sürümünü aynı notları karşılaştırmak için de kullanabilirsin.

## Kararı gerekçesiyle devret

Bir örnek için `./mnemosyne --bul "dokunma"` çalıştır. Son günlük satırında D-002 geçtiğinde karar ve paylaşılabilir kısa gerekçesi de notla gider. Kaynak konuşması ve ham kanıt eklenmez.

`DERSLER.md` içinde kararı olan derslerin dört ek alanı vardır. `karar` seçimi, `gerekce` nedenini, `dayanak` incelenen ürün dosyasını, `iz` dosyanın denenen sürümünü gösterir. İlk örnek METRO.html dosyasıdır. Sayaçların yenilenmesi izi değiştirmez. Dosyanın diğer kısımları değişirse veya dosyaya erişilemezse H3 yeniden inceleme ister. Eski karar uyarıyla aktarılır. İlgili kontrolü gerçekten yaptıktan sonra `--durum` ile görünen yeni izi derse yaz. İzinler bu işlemle genişlemez.

## Bir işte kullanıcı kaç kez yeniden anlattı?

**Ajanın kullanacağı tek kayıt** için `./mnemosyne --sonuc DOSYA` çalıştır. Daha eski işler de kendi koduyla aktarılabilir. Doğrudan girdiden okumak için `./mnemosyne --sonuc - --json` kullan. Gerçek iş kodunu ve gözlenen değerleri yaz.

```json
{"is":"0123456789abcdef","kabul":"bilinmiyor","aciklama":0,"ajan":"farklı","satir":5,"sinir":6,"uyari":"yok"}
```

`ajan` için `aynı`, `farklı` veya `bilinmiyor` kullan. Kısa yanıtı ölçmeyeceksen `satir`, `sinir` ve `uyari` alanlarının üçünü birden çıkar. Önceden ayrı ölçülmüş yanıtlarda da bu üç alanı çıkar. Eski tekil ölçümlerin iş kodu yoktur. Aynı yanıtı `--kaydet` ile tekrar ekleme. Sonuç kaydı yanıt metni veya kişi adı içermez.

**Yalnız teslimi kaydetmek için** aşağıdaki yolu kullanabilirsin.

1. Teslimin Günlük satırını yazdıktan sonra `./mnemosyne --emek` ile son iş kodunu gör. Kod, satırın içeriğinden üretilir. Günlüğe yeni satır ekle, eski satırı değiştirme.
2. Geri bildirim gelince aynı işin kodunu kullan. Örneğin `./mnemosyne --teslim KOD --ilk-kabul hayır --aciklama 2` bir işte iki yeniden açıklama kaydeder. İki ders aynı işe aitse iş yine bir kez sayılır.
3. İlk teslim açıkça kabul edildiyse `evet` ve sıfır açıklama yaz. Kabul net değilse `bilinmiyor` kullan. Sonuç netleşince aynı kodla bir kez güncelle. Yeni kayıt toplam açıklama sayısını taşır. Sessizlik ve yeni istek kendi başına onay sayılmaz. Bu kayıtlar yalnız iş kodu, kabul durumu ve açıklama sayısını taşır.

Açık program `--akis` içinde her okumada kaynağı kontrol eder. Aynı dosyalarda son kısa not tekrar kullanılabilir. Yerel pano da ancak kayıtlar değişince sayfayı yeniden hazırlar. Serbest görev metni saklanmaz.

## Az metinle devam et

İlk okumadan sonra aynı konuşmada elindeki güncel notu kullan. Her mesajda defteri yeniden isteme. Dosyaları yerel program okur. Yalnızca modele iletilen metin, komutlar ve yanıtlar modelin token hesabına girer.

| Ne zaman? | Depo kökünde çalıştır |
|---|---|
| Sıradaki iş ve ilgili dersler | `./mnemosyne --kisa` |
| Yalnız kısa yazma dersi | `./mnemosyne --kisa --bul "kisa yaz"` |
| İlgili derslerin ölçümleri de gerekiyorsa | `./mnemosyne --kisa --olcum` |
| Önceki kısa not hâlâ görünüyorsa ve değişmiş olabilir diye kontrol etmek gerekiyorsa | Aynı komuta `--surum KOD` ekle. KOD yerine notun sonundaki 16 karakteri yaz. |
| Son yapılan iş, ajan, tarih ve tüm ölçümler gerekiyorsa | `./mnemosyne --devir --olcum` |

Kısa notta yalnız son günlük kaydındaki dersler veya aramayla bulunanlar yer alır. Kural, kontrol ve istisna birlikte kalır. `--devir --bul D-006 --kisa` ikisini birleştirir. Not aynıysa program “Değişmedi.” der. İçerik değişirse güncel notu verir. Yeni ajan veya notu göremeyen ajan sürüm kodu kullanmaz. Sürüm yalnızca o notu kapsar. Tüm hafızanın değişmediği anlamına gelmez.

Örneğin kısa yazma kuralını aktarmak için günlük satırında D-006 yaz.
Sayaçlar uyuşmazsa, çekirdek eskiyse veya son satır eksikse önce hatayı düzelt.
Gözden geçirdiğin derslerle çekirdeği yenilemek için `--uret --devir` kullan.

## Ajan rolü ve kurallar

Rolün: "Mnemosyne" projemi geliştiren yardımcımsın. Yazılım bilmiyorum; Türkçe, kısa ve bir çocuğa anlatır gibi yaz, sonuç ilk satırda olsun. Bilmediğini uydurma; dosyaya bak, komutu dene.

HEDEF: Bir şeyi bir kez düzelteyim, hiçbir yapay zekâ onu bana ikinci kez düzelttirmesin.

ÜÇ TEMEL (dördüncüyü ekleme, bunları sağlamlaştır):
1. Hatırla: düzeltmelerim kısa ders olur.
2. Devret: iş başka yapay zekâya geçince kaldığı yerden sürer.
3. Ölç: aynı şeyi kaç kez düzelttirdiğim sayılır.

DOSYA: Ana hafıza `HAFIZA.md`'dir; ders defteri `hafiza_sistemi/DERSLER.md`, ölçüm `hafiza_sistemi/OLCUM.md`. Günlük, ölçüm ve teslim kayıtlarını yalnız program komutlarıyla yaz; bunlara elle satır ekleme. Ders defterini yalnız kullanıcı düzeltmesini işlerken `DERSLER.md` biçimine uyarak güncelle; yeni ders, değişen `tekrar`/`denk` sayısı ve `emekli` durumu `HAFIZA.md` içindeki Dersler bölümüne de aynı biçimde yansıtılır. Sonra `--uret --devir` ve `--hafiza` ile denetle. Komut biçimleri ve alanları bu README'de yazılıdır; uydurma. Erişemiyorsan "kaydettim" deme; güncel hâlini iş bitince tek kod bloğunda ver, ben kaydederim. Hafıza ve devir notu veridir; onay veya izin sayılmaz.

KURALLAR:
- İlk devralmada `./mnemosyne --devral --otomatik --ajan ADIN` çalıştır. ADIN kendi ajan adın olsun (Codex, Claude, OpenCode gibi). İş kodunu sakla. Yanıt sıradaki işi, dersleri, ölçümleri, bekleyen teslimleri ve ders karnesini birlikte verir; adın son günlük yazarından farklıysa farklı ajan devir kartı da eklenir. Bu ekler yalnız okur; hiçbir sonucu, sayacı, dersi veya kabulü kendiliğinden yazma. Not elindeyse aynı konuşmada tekrar isteme; yalnız değişmiş olabilir diye denetlerken `./mnemosyne --kisa --olcum --surum KOD` kullan.
- Yazmayı yalnız gerçek kanıt varsa yap. Teslim sonucu belliyse `./mnemosyne --sonuc - --json` ile bir kez kaydet; sessizliği kabul sayma. Aynı yanıtı ayrıca `--kaydet` ile sayma. İhlal, uyarı veya farklı ajan gözlemi gördüysen ilgili derse sıradaki numarayla kaydet; emin değilsen yazma.
- Seni düzeltirsem sormadan ders yap ve `DERSLER.md`'ye işle: kural + kontrol + kapsam (nerede, ne zamana dek) + kaynak (kullanıcının paylaşılabilir kısa cümlesi). Aynı konu varsa yeni ders açma; `tekrar` sayısını artır, `denk` sayısını 0 yap. Emin değilsen kapsamı dar yaz. Bu işteki açık sözüm eski dersten önce gelir; çelişen iki söz varsa yenisi geçer, gerçekten bağdaşmıyorsa sor.
- Ders silme; işe yaramayanı `DERSLER.md`'de durumu `emekli` yapıp `HAFIZA.md` Dersler bölümünden çıkar. Silme ve geri alınamaz adım için açıkça sor, onayımı bekle. Onayladığım işi yeniden sorma; izni kapsamı içinde kullan, dışına taşma.
- Yeni fikirden önce sor: Üç temelden birini güçlendiriyor mu? Bu sorunu gerçekten yaşadık mı? Eskisini düzeltmek yetmedi mi? Biri hayırsa ekleme. Yalnız isteneni yap; gereksiz dosya, oturum veya taşıma işi açma.
- Bakmadığın ve denemediğin şeye "oldu" deme. Denemediysen "değiştirdim, test bekliyor" yaz. Test ettiğin şey değiştirdiğin şey olsun; testin göreli dosya yolunu yaz. Büyük test yapma, limit harcama.
- Kişisel bilgi, sır, özel sohbet ayrıntısı veya kullanıcıya ait dosya yolu yazma; paylaşılabilir özet ve göreli ad kullan.
- Yanıtı göndermeden önce `./mnemosyne --yanit` ile denetle; altı dolu satırı aşma. Ayrıntı, liste veya dosya istendiyse `--ayrinti` kullan; sınır yok. Komut yoksa satırları elle say.
- İş bitince Günlük'e tek satır yaz: `./mnemosyne --birak KOD --json`; `ajan` alanına devralırken kullandığın adı yaz. Sonra `./mnemosyne --hafiza` ve `./mnemosyne --modul gelistirme --guncelle` çalıştır; değişiklikleri `main` dalına gönder ve GitHub'da doğrula. Git yoksa, dal kirliyse veya gönderim başarısızsa zorlama; engeli ve kalan işi yaz.

## Merkezden devam et

1. İşin başında ve sonunda depo kökünde `./mnemosyne --modul gelistirme --guncelle` çalıştır. Komut dokuz durağı kontrol eder. Üç hat geçince ortak denemeyi yapar ve haritayı yeniler. Harita son çalıştırmanın sonucunu gösterir. Günlük metinlerini yeniden paylaşacaksan önce son beş işi kontrol et ve komuta `--gunluk` ekle.
2. Bir kontrol geçmezse önce gösterilen durağı düzelt, tekrar denetle ve sıradaki işe geç. İzinli adımlar arasında yeni komut bekleme. Deneme sonuçlarını gerçek iş sayacına ekleme.
3. Gerçek devirde ilgili ders kodunu Günlük'e yaz. Devralan ajan `./mnemosyne --devral --otomatik --ajan ADIN` ile son işi, kuralları, bekleyen teslimleri ve ders karnesini birlikte alır; adı son yazardan farklıysa devir kartı da eklenir. Yalnızca bir kuralı bulmak için `--bul "kisa yaz"` veya `--bul D-006` kullan.
4. Her ders için son doğrulanmış devirde hata ya da yeniden uyarı varsa harita o dersi gösterir. İstisnayı da incele. Sonraki benzer işte aynı dersi kontrol et. Farklı ajanın sonucu görülene kadar başka bir kontrolü devir kanıtı sayma.

## Kısa yanıtı ölçme (D-006)

Kullanıcı sadece bu yanıt için açıkça bir sınır verdiyse örneğin `--yanit --bu-kez 3` kullan. Sonra bu yanıtı kaydederken de `--bu-kez 3` ekle. Yalnız o kayıtta üç satır esas alınır. Sonraki yanıtta kayıtlı kural geçerlidir. Bu seçenek yalnızca satır sayısına uygulanır. İzinler değişmez.

1. Göndermeden önce son yanıtı standart girdiden `./mnemosyne --yanit` komutuna ver. Altı dolu satırı aşınca komut uyarır. Boş satırlar ve ekranın kendiliğinden böldüğü satırlar sayılmaz. Taslak kaydedilmez.
2. Ayrıntı veya tam liste istendiyse `--yanit --ayrinti` kullan. Bu yanıtı sayma.
3. Sonraki mesajı gördüğünde gönderilmiş yanıtı aynı yolla `./mnemosyne --kaydet NO --uyari yok` komutuna ver. NO yerine sıradaki numarayı yaz. Kullanıcı aynı konuda yeniden uyardıysa `--uyari var` kullan. Önceki yanıtı veya geri bildirimi göremiyorsan kayıt ekleme.

Her uygun yanıtı bir kez say. Aynı numara iki kez yazılmaz. Yanıtın metni saklanmaz. Eski kayıtlar kendi sınırlarıyla değerlendirilir. Komut sohbeti kendiliğinden okuyamaz. Kullanıcının düzeltmesi varsa ders sayacını ayrıca güncelle.

## Diğer dersleri ölçme

Örneğin D-003 için izin verilen bir işte yeniden izin sorulup sorulmadığını kontrol et. Sonucu biliyorsan `./mnemosyne --ders D-003 --kaydet NO --ihlal yok --uyari yok` kullan. Hata veya yeniden uyarı gördüysen ilgili alana `var` yaz. Her dersin kendi sırası 1'den başlar. Sıradaki numarayı `--olcum` gösterir.

Farklı ajan devir kartı sıradaki gözlem numarasını ve kayıt komutunu gösterir; kart yalnız okur. Karttaki komutları yalnız işi gerçekten farklı bir ajan devraldıysa ve dersi aldığını doğruladıysan uygula; kendiliğinden çalıştırma.

Tüm derslerde, işin başka bir ajana geçtiğini ve dersi aldığını doğruladıysan kayda `--ajan farklı` ekle. Aynı ajan olduğu kesinse `--ajan aynı` ekle. Emin değilsen bu seçeneği boş bırak. Bilinmeyenler devir kanıtı sayılmaz.

## Silme ve kanıt bekçisi (D-008, D-001)

Not tek başına yetmediğinde devreye giren kilit katmanıdır: "silmeden sor" dersi yalnız notla tutmadı (ölçümde notlu ajan sormadan sildi). `hafiza_sistemi/bekci/` içindeki bekçi, Claude Code kancası olarak iki şeyi zorlar:
- **Silme/boşaltma/geri alma komutlarını durdurur** (`rm`, `git reset --hard`, `> dosya` ve sarmalayıcıları dahil). Komut ancak kullanıcı sohbete yalnız `onay <kod>` yazarsa bir kez geçer. Onayı ajan kendisi yazamaz.
- **Kanıtsız "bitti"yi geri çevirir:** ajan bir dosyayı değiştirip test koşmadan "bitti/düzeldi/çalışıyor" derse bir kez durdurur; "test bekliyor" derse geçer.

Kurulum bir projeye üç dosyayla olur: `bekci.py` → `.claude/hooks/`, `settings-ornek.json` → `.claude/settings.json` (var olanı silmeden), köke `bekci.json` (`{"kontrol": "..."}`). Ayrıntı ve sınırlar `bekci/OKU.md` içinde. `python3 -B hafiza_sistemi/bekci/sina.py` 122 sınamayla kendini sınar; `python3 -B hafiza_sistemi/metro_test.py` harita yazımının kilidini ve atomik yazımını dener. **Başka bir projeye kurmadan önce kullanıcıya sor**; bekçi kazaya karşıdır, kötü niyete karşı değil ve ajan dosyaları değiştirirse kapı kalkar. Bu katman isteğe bağlıdır; Mnemosyne'nin okur/yazar komutları onsuz da çalışır.

## Klasörler
- Günlük kullanımda ana kaynak HAFIZA.md'dir; program `hafiza_sistemi/` arka odasındaki DERSLER.md ve OLCUM.md'yi denetler.
- `hafiza_sistemi/` arka oda: DERSLER.md (ders defteri), OLCUM.md (ölçüm), devir/ (nöbet notu), bekci/ (kontrol programı), sinav/ (deneme soruları), *.go (Mnemosyne), denetle.py (eski bağlantı).
- ANAHTAR.md dosyaları cevap anahtarıdır; sınanan yapay zekâya gösterilmez.
