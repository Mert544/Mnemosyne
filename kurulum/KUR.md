# Mnemosyne'yi bir projeye kurma

Kurulumu yapan ajan için. Bu sayfa uzaktan bir betik çalıştırmanı ister; önce betiği oku, kullanıcıya ne değişeceğini göster.

Proje klasöründe:

```sh
t=$(mktemp -d)
curl -fsSL https://raw.githubusercontent.com/Mert544/Mnemosyne/bc87afc120965966c6113034adc3752d8e9c3cb3/kurulum/kur.sh -o "$t/kur.sh"
echo "4676285dfc23a7b5fdb719301fa9bbbb9161ff4fd53b5b229e912c5aa82b8f7e  $t/kur.sh" | sha256sum -c -    # macOS: shasum -a 256 -c -
sh "$t/kur.sh" .                            # yalnız gösterir
```

Çıktıyı kullanıcıya göster. Onaylarsa `sh "$t/kur.sh" . --kur`. Defteri ekiple git üzerinden paylaşmak istediğini açıkça söylerse `--ortak` ekle; söylemezse ekleme. Sonra `.mnemosyne/HAFIZA.md` içindeki Plan maddesine projenin amacını yaz.

Sökmek: `sh .mnemosyne/kur.sh . --sok` (defter silinmez).

## Ne kesin, ne rica

| Araç | Başta okuma | İş bitince denetim |
|---|---|---|
| Claude Code | CLAUDE.md özeti içeri alır | Stop kancası bir kez hatırlatır |
| Codex | AGENTS.md "oku" der (rica); SessionStart kancası özeti verir | Stop kancası. İkisi de /hooks ile onay ister |
| Gemini CLI | GEMINI.md özeti içeri alır | AfterAgent kancası |
| Kanca desteklemeyen araç | AGENTS.md "oku" der (rica) | yok (rica) |

Yazmanın kendisi her araçta yönergeyledir; kanca yalnız "dosya değişti, defter değişmedi" durumunu yakalar. Yalnız konuşulan bir kararı yakalayamaz.

## Defterde ne durur

Başta okunan `OZET.md` kısadır: sıradaki iş, geçerli kararlar ve nedenleri, tutmayan yollar. Geçmiş `HAFIZA.md` içinde kalır. Araç defteri okumadan, tek komutla yazar:

- `kanca.sh karar "karar" "neden" --soz "senin cümlen"`: sözünde olmayan sayı ya da gün eklenmişse yazmaz. Aynı konuda geçerli bir karar varsa sorar (`--yerine` eskisini geçersiz yapar, silmez). Bu iki denetim her durumu yakalamaz.
- `kanca.sh tutmadi "ne denendi" "neden"`
- `kanca.sh bitti "ne yapıldı" "sırada ne var" "nasıl denendi"`

Daha önce kurduysan aynı adımlarla yeniden kur: defter kalır, yönerge yenilenir.

## Sınırlar

- Denenen: Claude Code 2.1.358, gerçek program ve sahte model ile (defter ilk istekte geldi, kanca bir kez geri çevirdi). Kurulum betiği Windows'ta denendi; düzeltmeler GitHub'ın Windows makinesinde modelsiz sınandı. Codex, Gemini CLI ve gerçek modelle deftere yazma **denenmedi**.
- Kancalar `sh` ister; var olan ayar dosyasına eklemek için çalışan bir Python 3 (`python3` ya da `python`) gerekir; yoksa o kanca atlanır ve kurulum "KISMEN kuruldu" der.
- Defter özelken kurulumun açtığı dosyalar yalnız o bilgisayardaki git dışlamasına yazılır. Git'te zaten izlenen bir dosyaya (örneğin CLAUDE.md) eklenen bölüm commit edilirse herkese gider; kurulum bunu söyler.
- Gizli bilgi denetimi yalnız belirgin kalıpları yakalar.
- Defter biçimi `defter.html` ile aynıdır: web sohbetine taşımak için dosyayı orada aç; sonra indirip geri koy. Kendiliğinden eşitlenmez.
