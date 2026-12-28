# Bekçi (otomatik kontrol)

Durum (2026-12-25): Windows'ta gerçek oturumda (auto izin kipi, 2.1.355) `deny` sürümü `rm` komutunu durdurdu, deneme dosyası yerinde kaldı. Önceki `ask` sürümünde dosya silinmişti: kullanıcı soru görmediğini söylüyor, oturum kaydı ise "kullanıcı bir kez onayladı" (`user_temporary`) yazıyor; çelişki çözülmedi. `onay <kod>` yolu proje sohbetinden denendi ve AÇMADI (mesaj etiketlerle sarılı geliyor; kancanın hiç çalışmamış olması da mümkün): dosya durdu. Yazı kutusuna doğrudan yazarak açma denenmedi. Başka projeye kurmadan önce kullanıcıya sor.

Kanıt kontrolü (2026-12-25): `bekci_deneme` gerçek oturumunda kanıtsız "Bitti." geri çevrildi. Test sonrası geçiş yalnız kancaya elle olay verilerek görüldü.

## Ne yapar
- Ajan bitirirken `bekci.json` içindeki kontrol komutunu koşar. 120 saniyede bitmezse başarısız sayar; POSIX'te süreç grubunu, Windows'ta `taskkill /T /F` ile süreç ağacını kapatır. Geçmezse bir kez geri çevirir; ikincide bırakır ve kullanıcıyı uyarır.
- Silme, dosya boşaltma ve git ile geri alma komutlarını durdurur. Kullanıcı sohbete yalnız `onay <kod>` yazarsa o komut bir kez geçer (`bash -c`, `cmd /c`, `powershell -Command`, `find -exec rm` içindekiler dahil).

- "Yaptın mı, göster": o turda düz metin dışı bir dosya değişip ajan "bitti/düzeldi/çalışıyor" derse, değişiklikten sonra koşulmuş test (görünen dosyada: açılmış resim) arar. Yoksa bir kez geri çevirir. "test bekliyor" yazarsa geçer.

- Sıkı kilit (isteğe bağlı, `bekci.json`: `"kirmizi": true`): ajan kod değiştirip "düzelttim/düzeldi/çözdüm" derse, son değişiklikten sonra `mnemosyne --kirmizi` komutundan `KANITLANDI` çıktısı arar. Yoksa bir kez geri çevirir; "kanıtlayamadım" ya da "test bekliyor" yazarsa geçer. Yalnız sahte olaylarla denendi, gerçek oturumda denenmedi.

## Kurulum (bir projeye)
1. `bekci.py` dosyasını projede `.claude/hooks/` altına koy.
2. `settings-ornek.json` içeriğini projenin `.claude/settings.json` dosyasına ekle (var olan ayarı silme). Bilgisayarda `python` yoksa `python3` yaz.
3. Proje köküne `bekci.json` koy: `{"kontrol": "python test.py"}`. Dosya yoksa bitiş kontrolü yapılmaz.

## Sınırlar
- Kanıt kontrolü kaçırır: komutla (`sed -i`) ya da alt ajanla yapılan değişiklik, listedeki sözler dışındaki iddialar, ilgisiz bir betiği koşmak, ekranı görünen `.js`/`.py` değişikliği (test yeter sayılır). Koşunun sonucunu okumaz; yalnız hata vermediğine bakar.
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
