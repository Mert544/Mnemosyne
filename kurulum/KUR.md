# Mnemosyne'yi bir projeye kurma

Kurulumu yapan ajan için. Bu sayfa uzaktan bir betik çalıştırmanı ister; önce betiği oku, kullanıcıya ne değişeceğini göster.

Proje klasöründe:

```sh
t=$(mktemp -d)
curl -fsSL https://raw.githubusercontent.com/Mert544/Mnemosyne/1ccfcdec4bf4b0314967793f752a37bbfe5361be/kurulum/kur.sh -o "$t/kur.sh"
echo "d7e80c7dccd06a3b795263f45ba0b2149edc2163a6d7694b4713bcbd33e8a220  $t/kur.sh" | sha256sum -c -    # macOS: shasum -a 256 -c -
sh "$t/kur.sh" .                            # yalnız gösterir
```

Çıktıyı kullanıcıya göster. Onaylarsa `sh "$t/kur.sh" . --kur`. Defteri ekiple git üzerinden paylaşmak istediğini açıkça söylerse `--ortak` ekle; söylemezse ekleme. Sonra `.mnemosyne/HAFIZA.md` içindeki Plan maddesine projenin amacını yaz.

Sökmek: `sh .mnemosyne/kur.sh . --sok` (defter silinmez).

## Ne kesin, ne rica

| Araç | Başta okuma | İş bitince denetim |
|---|---|---|
| Claude Code | CLAUDE.md defteri içeri alır | Stop kancası bir kez hatırlatır |
| Codex | AGENTS.md "oku" der (rica); SessionStart kancası kısasını verir | Stop kancası. İkisi de /hooks ile onay ister |
| Gemini CLI | GEMINI.md defteri içeri alır | AfterAgent kancası |
| Kanca desteklemeyen araç | AGENTS.md "oku" der (rica) | yok (rica) |

Yazmanın kendisi her araçta yönergeyledir; kanca yalnız "dosya değişti, defter değişmedi" durumunu yakalar. Yalnız konuşulan bir kararı yakalayamaz.

## Sınırlar

- Denenen: Claude Code 2.1.358, gerçek program ve sahte model ile (defter ilk istekte geldi, kanca bir kez geri çevirdi). Windows'ta kurulum betiği denendi ve bulunan kusurlar düzeltildi (düzeltmeler Windows'ta yeniden denenmedi). Codex, Gemini CLI ve gerçek modelle deftere yazma **denenmedi**.
- Kancalar `sh` ister; var olan ayar dosyasına eklemek için çalışan bir Python 3 (`python3` ya da `python`) gerekir; yoksa o kanca atlanır ve kurulum "KISMEN kuruldu" der.
- Defter özelken kurulumun açtığı dosyalar yalnız o bilgisayardaki git dışlamasına yazılır. Git'te zaten izlenen bir dosyaya (örneğin CLAUDE.md) eklenen bölüm commit edilirse herkese gider; kurulum bunu söyler.
- Gizli bilgi denetimi yalnız belirgin kalıpları yakalar.
- Defter biçimi `defter.html` ile aynıdır: web sohbetine taşımak için dosyayı orada aç; sonra indirip geri koy. Kendiliğinden eşitlenmez.
