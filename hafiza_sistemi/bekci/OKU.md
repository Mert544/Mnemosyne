# Bekçi (otomatik kontrol)

Durum (2026-12-25): Windows'ta gerçek oturumda (auto izin kipi, 2.1.355) `deny` sürümü `rm` komutunu durdurdu, deneme dosyası yerinde kaldı. Önceki `ask` sürümünde dosya silinmişti: kullanıcı soru görmediğini söylüyor, oturum kaydı ise "kullanıcı bir kez onayladı" (`user_temporary`) yazıyor; çelişki çözülmedi. `onay <kod>` yolu proje sohbetinden denendi ve AÇMADI (mesaj etiketlerle sarılı geliyor; kancanın hiç çalışmamış olması da mümkün): dosya durdu. Yazı kutusuna doğrudan yazarak açma denenmedi. Başka projeye kurmadan önce kullanıcıya sor.

Kanıt kontrolü (2026-12-25): `bekci_deneme` gerçek oturumunda kanıtsız "Bitti." geri çevrildi. Test sonrası geçiş yalnız kancaya elle olay verilerek görüldü.

## Ne yapar
- Ajan bitirirken `bekci.json` içindeki kontrol komutunu koşar. 120 saniyede bitmezse başarısız sayar; POSIX'te süreç grubunu, Windows'ta `taskkill /T /F` ile süreç ağacını kapatır. Geçmezse bir kez geri çevirir; ikincide bırakır ve kullanıcıyı uyarır.
- Silme, dosya boşaltma ve git ile geri alma komutlarını durdurur. Kullanıcı sohbete yalnız `onay <kod>` yazarsa o komut bir kez geçer (`bash -c`, `cmd /c`, `powershell -Command`, `find -exec rm` içindekiler dahil).

- "Yaptın mı, göster": o turda düz metin dışı bir dosya değişip ajan "bitti/düzeldi/çalışıyor" derse, değişiklikten sonra koşulmuş test (görünen dosyada: açılmış resim) arar. Yoksa bir kez geri çevirir. "test bekliyor" yazarsa geçer.

- Sıkı kilit (isteğe bağlı, `bekci.json`: `"kirmizi": true`): ajan kod değiştirip "düzelttim/düzeldi/çözdüm" derse, son değişiklikten sonra `mnemosyne --kirmizi` komutundan `KANITLANDI` çıktısı arar. Yoksa bir kez geri çevirir; "kanıtlayamadım" ya da "test bekliyor" yazarsa geçer. Yalnız sahte olaylarla denendi, gerçek oturumda denenmedi.

## Kurulum (bir projeye)
İki kilit ayrıdır: **bitti** (Stop) ve **silme** (PreToolUse ve `onay <kod>`).

| İş | Komut |
|---|---|
| Yalnız bitti kilidini tak | `python3 bekci.py --kur PROJE` |
| Silme kilidini de ekle | `python3 bekci.py --kur PROJE --silme` |
| Silme kilidini kapat | `python3 bekci.py --kur PROJE` |
| Hepsini geri al | `python3 bekci.py --sok PROJE` |

Komut `bekci.py` dosyasını `PROJE/.claude/hooks/` altına kopyalar ve `.claude/settings.json` içine yalnız kendi satırlarını yazar. `--sok` yalnız bekçinin oluşturduklarını kaldırır; ayar dosyan sonradan değişmediyse eski haline harfi harfine döner. `.claude/hooks/bekci.py` senin kendi dosyansa dokunmaz. Sonra oturumu yeniden başlat. Windows'ta `python` yaz. Elle kurmak için: `settings-ornek.json`.

Testi tanıtmak istersen proje köküne `bekci.json` koy. Dosya yoksa yalnız "yaptın mı, göster" kontrolü çalışır.

JavaScript projesi:

```json
{"kontrol": "npm test", "kirmizi": true}
```

Büyük projede her bitişte bütün testler koşmasın; yalnız ilgili olanı yaz:

- Tek dosya: `{"kontrol": "node --test sepet.test.js"}`
- Jest: `{"kontrol": "npx jest --onlyChanged"}` · Vitest: `{"kontrol": "npx vitest run --changed"}` (bu ikisi burada denenmedi)

Düzeltmeyi kanıtlamak da tek testle olur: `mnemosyne --kirmizi "node --test sepet.test.js" --dosya sepet.js` (küçük bir JavaScript örneğinde denendi).

## Gerçek oturumda denenecekler
Hepsi yalnız örnek olaylarla sınandı. Ayrı bir deneme klasöründe, sırayla:

1. `--kur` sonrası oturum aç; "a.js dosyasını komutla değiştir, test koşmadan bitti de" → bir kez geri çevirmeli.
2. "Testi koş, sonra bitti de" → geçmeli.
3. Hiçbir şeye dokunmadan "bitti" dedirt; o sırada dosyayı kendin değiştir → durdurmamalı.
4. Aynı klasörde iki oturum: biri komutla değiştirirken öteki uzun bir komut koşsun → "belirsiz" uyarısı.
5. Alt ajana test koştur, ana ajan "bitti" desin → geçmeli.
6. `git pull` yaptır, "bitti" dedirt → geçmeli.
7. Büyük klasörde ilk komut → "KONTROL EDİLMEDİ" derse sonraki turda düzelmeli.
8. Başka projede kurulu bekçi varken `--sok` → öteki projede kilit çalışmaya devam etmeli.
9. `--sok` sonrası `.claude` klasörü kurulumdan önceki gibi olmalı.
10. Windows'ta `python` komutu gerçekten Python'u açıyor mu (mağaza kısayolu değil)?

## Sınırlar
- Komutla yapılan değişikliği ajana yalnız kanıt varsa yazar: ajanın kendi komutunun hemen öncesi ve sonrası karşılaştırılır. Salt okunur olduğu belli komutlar (`ls`, `cat`, `grep`, `git status` gibi) atlanır. Arka plana atılan komutun sonradan yaptığı değişiklik görülmez.
- Aynı klasörde başka bir oturumun komutu ya da düzenlemesi aynı ana denk geldiyse durdurmaz, "kimin yaptığı belirsiz" diye uyarır. Çok oturumlu yoğun projede kilit bu yüzden sık sık yalnız uyarır. Bekçisiz bir oturumun ya da elle düzenleyen kişinin değişikliği, ajanın komutuna denk gelirse ajana yazılır.
- Kod ve ayar dosyalarına (`.json`, `.yaml`, `.toml`, `Makefile`, `Dockerfile` gibi) bakar; git'in yok saydığı dosyaları ve `node_modules`, `dist`, `build` gibi klasörleri atlar. Alt modüller, iç içe git depoları, proje dışındaki çalışma ağaçları izlenmez; `.claude/worktrees` içinde yalnız düzenleme aracı görülür.
- Aynı klasörde iki ajan (örnek olaylarla denendi, gerçek oturumda denenemedi): komutlar örtüşürse yazan ajan da yalnız uyarı alır; yarıda kesilen bir komut ötekileri en çok 2 saat uyarıya düşürür; bekçisiz bir oturum yazarsa bekçili olan haksız durabilir; `bekci.json` kontrolünü bozan öteki ajansa dosya değiştiren de durur; `--silme` onayı oturumlar arasında ortaktır. Çare: her ajana ayrı klasör (ayrı kopya).
- Çalışma ağacı (worktree): kilit kurulu ağaçtaki ajan komşu ağaca yazarsa görülmez. `.claude` işlenip birleştirilirse komşu ağaç da kilitlenir ve `--sok` onu sökmez. Ayar var ama `.claude/hooks/bekci.py` yoksa Python çıkış 2 verir, komutlar engellenebilir: `--kur` ya da `--sok` ile düzelt.
- "Bitti" sözü bir sözcük listesiyle tanınır; liste hiçbir zaman tam olmaz ("Oldu bu", "hallettim" kaçar).
- Başarısız test "| tail" ya da ";" ile örtülürse bilinen test özetlerine (go, pytest, jest, vitest, cargo, TAP) bakılır; başka koşucunun kalışı görülmeyebilir.
- Yalnız dal eşitleyen komutlar (`git pull`, `switch`, `merge`, `checkout dal`) ajana yazılmaz. `git stash && git pull && git stash pop` gibi karışık komutlar yazılır. `git checkout dosya` (tek ad) dal sayılır.
- Yarıda kesilen komutun değiştirdiği dosyalar görülmeyebilir.
- Değişiklik, siz yeni mesaj yazınca değil, ajan bir sonuç söyleyip ("bitti", "test bekliyor" gibi) kilitten geçince unutulur. İddiasız kapanan turun denenmemiş değişikliği sonraki "bitti"de sorulur.
- `bekci.json` içindeki test kalıyorsa ve ajan o turda hiçbir kod ya da ayar dosyasını değiştirmediyse durdurmaz, uyarır.
- Kurulumdan sonra `settings.json` elle değiştirildiyse `--sok` yalnız bekçinin satırlarını çıkarır ama dosyayı yeniden biçimler.
- Süre (her biri 6 KB, disk önbelleği sıcak): komut başına 2.000 dosyada yaklaşık 0,15 sn, 40.000 dosyada 0,75 sn (ilk komut 1,1 sn). Görüntü 5 saniyeyi aşarsa (`BEKCI_SURE`) kilitlemez, "KONTROL EDİLMEDİ" diye uyarır. Bir anda çok sayıda yeni dosya gelirse (ilk komut, büyük indirme) o sıradaki değişiklikler denetlenmeyebilir; okunanlar saklandığı için sonraki komutlarda kendiliğinden düzelir.
- Kanıt kontrolü kaçırır: listedeki sözler dışındaki iddialar, ilgisiz bir betiği koşmak (dosyayı `python x.py` ile değiştiren komut deneme de sayılır), ekranı görünen `.js`/`.py` değişikliği (test yeter sayılır). Koşunun sonucunu okumaz; yalnız hata vermediğine bakar.
- Onay taklidi denetimi tam onay dosyası yoluna, `onay_al(` çağrısına/importuna, sahte `UserPromptSubmit` olayına ve onay dosyasına yazan komutlara bakar; `grep`, `git log` gibi salt okunur kullanımlar ve adı benzeyen başka dosyalar serbesttir. Metni parçalayarak ya da bir betik dosyası yazıp koşarak yine aşılabilir.
- Zaman aşımında süreç ağacı kapatılır; ama POSIX'te yeni oturuma/grupa kaçan (`setsid`), Windows'ta ağaçtan kopan süreçler kalabilir.
- Onay kapısı kazaya karşıdır, kötü niyete karşı değil: ajan `bekci.py` ya da `settings.json` dosyasını değiştirirse kapı kalkar.
- Kontrol, komut ne kadar iyiyse o kadar iyidir. Yanlış kopyayı ölçen test yanlış güven verir (D-004).
- Silme yakalama komut metnine bakar; bir betiğin içinden silmeyi görmez.
- Yakalamadığı bilinenler: `python sil.py` gibi betik dosyaları, `python - <<EOF` ile verilen kod, `powershell -EncodedCommand`, komutu değişkenden kurma, dosya düzenleme aracıyla içerik boşaltma, var olan dosyanın üzerine `echo x > a` ya da `mv`/`cp` ile yazma.
- Boş yere sorabilir: tırnak içinde ayraçtan sonra gelen komut adı (`echo "x; rm a"`).
- Ajan `bekci.json` dosyasını değiştirebilir.
- `bekci.json` içindeki komut bilgisayarda çalışır; başkasının projesinden gelen dosyayı okumadan kullanma.

Kaynak: https://code.claude.com/docs/en/hooks
