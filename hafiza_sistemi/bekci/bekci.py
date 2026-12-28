#!/usr/bin/env python3
"""Claude Code bekçisi. İki işi var:
  Stop       : bekci.json'daki kontrol komutu geçmiyorsa, ya da dosya değiştirip kanıtsız "bitti" diyorsa
               ajanı bir kez geri çevirir.
  PreToolUse : silme, boşaltma ve geri alma komutlarını DURDURUR (D-008).
               "ask" değil "deny": auto izin kipinde "ask" sorulmadan geçebiliyor.
  UserPromptSubmit : kullanıcı "onay <kod>" yazarsa o komuta bir kerelik izin açar.
  "izle" ile  : her komuttan önce ve sonra kod dosyalarını karşılaştırır; yalnız ajanın KENDİ
               komutu çalışırken değişen dosya ona yazılır. Aynı anda başka oturum da çalıştıysa
               kimin yaptığı belirsizdir: durdurmaz, uyarır.
Kurulum: python3 bekci.py --kur KLASOR [--silme]   Kaldırma: python3 bekci.py --sok KLASOR
--kur yalnız "bitti" kilidini takar; --silme silme kilidini de ekler. Sınırlar: OKU.md
"""
import datetime
import hashlib
import json
import os
import pathlib
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import time

# Komutun başladığı yer: satır başı, ; & | ( { sonrası ya da sudo/xargs sonrası.
_AYRAC = r"(?:^|[;&|({\n]\s*|\b(?:sudo|xargs)\s+(?:-\S+\s+)*)"
YOL = r"(?:[^\s;&|'\"]*[\\/])?"  # /bin/rm, /usr/bin/python3 gibi tam yollar
# Asıl komutun önüne geçen sarmalayıcılar: env, timeout, bash -c, cmd /c, powershell -Command
_SARMA = (
    r"(?:(?:env(?:\s+\w+=\S*)*|nohup|timeout(?:\s+-\S+)*\s+[\d.]+[smhd]?)\s+"
    r"|" + YOL + r"(?:(?:bash|sh|zsh)(?:\.exe)?\s+(?:-\w+\s+)*-\w*c\s+"
    r"|cmd(?:\.exe)?\s+(?:/\w\s+)*?/[ck]\s+"
    r"|(?:powershell|pwsh)(?:\.exe)?\s+(?:-(?!c\s|command\s)\w+\s+(?:[a-z]+\s+)?)*(?:(?:-c|-command)\s+)?)"
    r"[\"']?(?:&\s*\{\s*)?)*"
)
BAS = _AYRAC + _SARMA
SON = r"(?=[\s\"']|$)"
# git ile kaydedilmemiş işi atan komutlar
_GIT = (
    r"git(?:\.exe)?\s+(?:-C\s+(?:\"[^\"\n]*\"|\S+)\s+|-c\s+\S+\s+)*"
    r"(?:clean\b"
    r"|reset\b[^;&|\n]*\s--hard\b"
    r"|checkout\b[^;&|\n]*\s(?:--\s+[^\s]|\.(?=[\s\"';&|]|$)|-f\b|--force\b)"
    r"|restore\b(?![^;&|\n]*--staged(?![^;&|\n]*--worktree))"
    r"|stash\s+(?:drop|clear)\b)"
)

SILME = re.compile(
    BAS + YOL + r"(?:rm|rmdir|rd|del|erase|unlink|shred|remove-item|ri|clear-content|clc|truncate)" + SON
    + r"|" + BAS + _GIT
    # dosya içini boşaltma: "> a.txt", ": > a", "cat /dev/null > a", Set-Content a ""
    + r"|(?:^|[;\n]|&&|\|\|)\s*(?::\s*)?>(?![>&])\s*(?!/dev/null)[^\s>]"
    r"|" + BAS + r"(?::|true|cat\s+/dev/null|echo\s+-n(?:\s+(?:\"\"|''))?|echo\s+(?:\"\"|''))\s*>(?![>&])\s*(?!/dev/null)\S"
    r"|" + BAS + r"set-content\b[^;|\n]*\s(?:\"\"|''|\$null)(?=[\s;|]|$)"
    # PowerShell içinden .NET ile silme
    r"|\bIO\.(?:File|Directory)\]::Delete\s*\("
    r"|\((?:get-item|get-childitem|gi|gci)\b[^)\n]*\)\s*\.\s*delete\s*\("
    # python -c / node -e ile silme: os.remove, shutil.rmtree, fs.unlinkSync ...
    r"|" + BAS + r"(?:\"[^\"\n]*[\\/]|" + YOL + r")(?:python[\d.]*|py)(?:\.exe)?\"?\s+(?:-(?!c)\S+\s+)*-c\s"
    r"[\s\S]*?(?:\bos\s*\.\s*(?:remove|unlink|rmdir|removedirs)|\brmtree|\.\s*(?:unlink|rmdir))\s*\("
    r"|" + BAS + YOL + r"node(?:\.exe)?\s+(?:-e|--eval)\s[\s\S]*?\b(?:unlink|unlinkSync|rmSync|rmdir|rmdirSync)\s*\("
    r"|\bfind\b[^;&|\n]*\s-delete\b"
    r"|\bfind\b[^;&|\n]*\s-exec(?:dir)?\s+" + YOL + r"(?:rm|rmdir|shred|unlink)\b",
    re.IGNORECASE,
)


def yaz(veri):
    print(json.dumps(veri))  # ASCII kaçışlı: Windows kod sayfasından etkilenmez


def proje(olay):
    return pathlib.Path(os.environ.get("CLAUDE_PROJECT_DIR") or olay.get("cwd") or ".")


def onay_dosyasi(olay):
    return proje(olay) / ".claude" / "bekci_onay.txt"


def engelle(neden):
    yaz({"hookSpecificOutput": {
        "hookEventName": "PreToolUse",
        "permissionDecision": "deny",
        "permissionDecisionReason": neden,
    }})


def onay_al(olay):
    """Yalnız kullanıcının mesajında çalışır. Mesajın tamamı "onay <kod>" olmalı.
    Başka bir mesaj, kullanılmamış eski onayı iptal eder."""
    m = re.fullmatch(r"\s*onay\s+([0-9a-f]{6})\s*[.!]?\s*", str(olay.get("prompt", "")), re.IGNORECASE)
    if m:
        dosya = onay_dosyasi(olay)
        dosya.parent.mkdir(parents=True, exist_ok=True)
        dosya.write_text(m.group(1).lower(), encoding="ascii")
    else:
        onay_dosyasi(olay).unlink(missing_ok=True)


def _ayni_yol(a, b):
    return os.path.normcase(os.path.realpath(os.path.abspath(a))) == os.path.normcase(
        os.path.realpath(os.path.abspath(b)))


def _onay_dosyasina_giden_yol(yol, olay):
    if not yol:
        return False
    hedef = str(onay_dosyasi(olay))
    aday = pathlib.Path(yol)
    if aday.is_absolute():
        return _ayni_yol(str(aday), hedef)
    for taban in (olay.get("cwd"), str(proje(olay))):
        if taban and _ayni_yol(os.path.join(str(taban), yol), hedef):
            return True
    return False


def _onay_taklidi(komut):
    # Salt okunur aramalar (`grep onay_al ...`, `git log -S userpromptsubmit`)
    # serbest kalsın; yalnız çağrı, sahte olay ve onay dosyasına yazma engellenir.
    if re.search(r"\bonay_al\s*\(|\bimport\b[^;\n]*\bonay_al\b", komut, re.IGNORECASE):
        return True
    if re.search(
        r"""["']hook_event_name["']\s*:\s*["']\s*userpromptsubmit\s*["']"""
        r"""|\bhook_event_name\s*=\s*["']\s*userpromptsubmit\s*["']""",
        komut, re.IGNORECASE):
        return True
    if re.search(r"bekci_onay\.txt", komut, re.IGNORECASE) and (
        re.search(r">>?|\.write(?:_text|_bytes)?\b|\bopen\s*\(", komut, re.IGNORECASE)
        or re.search(
            r"\bsed\s+-i\b|\bperl\s+-i\b|\b(?:tee|cp|mv|dd|install|ln|touch|truncate|rm|del"
            r"|erase|shred|unlink|remove-item|set-content|add-content|out-file|clear-content"
            r"|writefile|writefilesync|writealltext|writeallbytes|appendalltext|rename|replace)\b",
            komut, re.IGNORECASE)):
        return True
    return False


def silme_kontrolu(olay):
    girdi = olay.get("tool_input") or {}
    komut = str(girdi.get("command", ""))
    yol = str(girdi.get("file_path") or girdi.get("notebook_path") or "")
    # Ajan onayı taklit etmesin: onay dosyası ve kullanıcı mesajı olayı yasak.
    if _onay_dosyasina_giden_yol(yol, olay) or _onay_taklidi(komut):
        engelle("Bekçi: onayı yalnız kullanıcı verebilir; ajan onay dosyasına ya da onay olayına dokunamaz.")
        return
    if not SILME.search(komut):
        return
    kod = hashlib.sha256(f"{olay.get('cwd', '')}\n{komut}".encode("utf-8", "replace")).hexdigest()[:6]
    dosya = onay_dosyasi(olay)
    try:
        if dosya.read_text(encoding="ascii").strip() == kod:
            dosya.unlink()  # onay bir kerelik
            return  # karar verme: olağan izin akışı sürer
    except OSError:
        pass
    engelle("Bekçi: bu komut dosya siliyor, boşaltıyor ya da değişiklikleri geri alıyor, DURDURULDU. "
            "Neyin gideceğini kullanıcıya yaz ve sor. Kullanıcı kabul ederse sohbete yalnız "
            f"'onay {kod}' yazar; ondan sonra AYNI komutu bir kez çalıştır. "
            "Onayı kendin yazma ya da üretme, başka bir yoldan silmeyi deneme.")


# "Yaptın mı, göster" (D-001, D-002): "bitti" deniyorsa değişiklikten SONRA kanıt aranır.
IDDIA = re.compile(r"\b(?:bitti|bitirdim|düzeldi|düzelttim|çalışıyor|tamamlandı|tamamladım|hazır|halloldu|çözüldü|done|fixed|works"
                   r"|giderdim|giderildi|çözdüm|resolved|sorun kalmadı|düzeltme yapıldı|artık doğru|bu iş tamam)\b", re.IGNORECASE)
ACIK = re.compile(r"test bekliyor|denemedim|denenmedi|koşmadım|koşulmadı|test etmedim|çalıştırmadım|bakmadım", re.IGNORECASE)
DENEME = re.compile(
    # başa yazılan ayar (TZ=UTC pytest) ve araç üstünden koşma (uv run, yarn jest) da denemedir
    _AYRAC + _SARMA + r"(?:\w+=(?:\"[^\"\n]*\"|'[^'\n]*'|[^\s;&|]*)\s+)*"
    r"(?:(?:uv|poetry|pdm|pipenv|rye|hatch)\s+run\s+(?:--with[= ]\S+\s+|-\S+\s+)*|(?:pnpm|yarn)\s+(?:exec\s+)?(?=jest|vitest))?"
    r"(?:npx\s+(?:--?\S+\s+)*)?" + YOL + r"(?:pytest|jest|vitest|tox\b|nox\b|gotestsum\b"
    r"|hatch\s+test\b|(?:bun|deno)\s+test\b|npm\s+t(?=\s|$)|(?:mvn|gradlew?)\s+(?:-\S+\s+)*(?:test|verify|check)\b"
    r"|(?:python[\d.]*|py|node)(?:\.exe)?\s+(?:-(?![ce]\s)\S+\s+)*(?:-m\s+(?:pytest|unittest)\b|\S+\.(?:py|js|mjs)\b)"
    r"|node(?:\.exe)?\s+(?:-\S+\s+)*--test\b"
    r"|(?:npm|pnpm|yarn)\s+(?:run\s+)?(?:test|build|start|check)\b"
    r"|(?:cargo|go|dotnet)\s+(?:test|run|build)\b|make\b)", re.IGNORECASE)
# İsteğe bağlı sıkı kilit (bekci.json: "kirmizi": true): hata düzelttiğini söyleyen ajan,
# son değişiklikten sonra `mnemosyne --kirmizi` ile KANITLANDI almış olmalı.
DUZELDI = re.compile(r"\b(?:düzeldi|düzelttim|giderdim|giderildi|çözdüm|çözüldü|fixed)\b", re.IGNORECASE)
KIRMIZI = re.compile(r"mnemosyne(?:-macos)?(?:\.exe)?[\"']?\s[^\n]*?--kirmizi\b", re.IGNORECASE)
ACIK_KANIT = re.compile(r"kanıtlayamadım|kanıtlanmadı", re.IGNORECASE)
# Test komutu "| tail" ya da ";" ile bitince kalan test de başarılı görünür: çıktıdaki özete bakılır.
_ORTEN = re.compile(r"(?<!\|)\|(?!\|)|;|\|\|")
_KALDI = re.compile(r"^(?:FAIL(?:\s|$)|--- FAIL:|FAILED |not ok \d|# fail [1-9]|test result: FAILED"
                    r"|\s*(?:Tests|Test Suites|Test Files):?\s+\d+ failed|[= ]*\d+ (?:failed|errors?)\b.* in [\d.]+s)",
                    re.MULTILINE)


def ortulu_kaldi(komut, cikti):
    cikti = re.sub(r"\x1b\[[0-9;]*m", "", str(cikti).replace("\\n", "\n"))
    return bool(_ORTEN.search(komut) and _KALDI.search(cikti))


DUZ_METIN = (".md", ".txt", ".rst")
GORSEL = (".css", ".scss", ".html", ".htm", ".svg")
RESIM = (".png", ".jpg", ".jpeg", ".gif", ".webp")


KOD = (".py", ".js", ".mjs", ".cjs", ".ts", ".tsx", ".jsx", ".vue", ".svelte", ".go", ".rs", ".java", ".kt",
       ".c", ".h", ".cc", ".cpp", ".hpp", ".cs", ".rb", ".php", ".swift", ".sh", ".ps1", ".sql", ".gd", ".lua",
       ".dart",
       # ayar dosyaları: testi bunlar da bozabilir
       ".json", ".yaml", ".yml", ".toml", ".ini", ".cfg", ".mod", "makefile", "dockerfile") + GORSEL
ATLA = {".git", ".claude", "node_modules", "dist", "build", "target", "vendor", "coverage", ".next",
        "__pycache__", ".venv", "venv"}
SURE = 5.0  # tur başı ve sonu görüntüsü için saniye sınırı; BEKCI_SURE ile değişir


def _bitis_ani():
    try:
        return time.monotonic() + float(os.environ.get("BEKCI_SURE", SURE))
    except ValueError:
        return time.monotonic() + SURE


def _kod_dosyalari(kok, son):
    """Kod dosyalarının göreli yolları. Git varsa listeyi o verir; yoksa klasör gezilir."""
    try:
        s = subprocess.run(["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"], cwd=kok,
                           capture_output=True, timeout=max(1.0, son - time.monotonic()))
        # Boş liste: klasör üst depoda yok sayılıyor olabilir; o zaman gezilir.
        adlar = [a for a in s.stdout.decode("utf-8", "surrogateescape").split("\0") if a] if s.returncode == 0 else []
        adlar = adlar or None
    except (OSError, subprocess.SubprocessError):
        adlar = None
    if adlar is None:
        def gez():
            for dizin, altlar, dosyalar in os.walk(kok):
                if time.monotonic() > son:
                    raise TimeoutError
                altlar[:] = [a for a in altlar if a not in ATLA]
                yield from (os.path.relpath(os.path.join(dizin, d), kok) for d in dosyalar)
        adlar = gez()
    for ad in adlar:
        if ad.lower().endswith(KOD) and not ATLA.intersection(pathlib.PurePath(ad).parts[:-1]):
            yield ad


def _ozet(yol):
    with open(yol, "rb") as f:
        return hashlib.sha1(f.read()).hexdigest()


def goruntu(kok, eski=None, okunan=None):
    """{yol: [boy, zaman, özet]}. Boyu ve zamanı aynı kalan dosya yeniden okunmaz.
    Süre aşılırsa None; o ana dek okunanlar `okunan` sözlüğünde kalır."""
    son, sonuc = _bitis_ani(), {} if okunan is None else okunan
    try:
        for ad in _kod_dosyalari(kok, son):
            if time.monotonic() > son:
                return None
            try:
                st = os.stat(os.path.join(kok, ad))
                onceki = (eski or {}).get(ad)
                ayni = onceki and onceki[:2] == [st.st_size, st.st_mtime_ns]
                sonuc[ad] = onceki if ayni else [st.st_size, st.st_mtime_ns, _ozet(os.path.join(kok, ad))]
            except OSError:
                continue  # silinmiş ya da okunamıyor
    except TimeoutError:
        return None
    return sonuc


_GUVENLI = {"ls", "cat", "head", "tail", "grep", "rg", "wc", "pwd", "cd", "echo", "which", "stat", "du", "find", "git"}


def salt_okunur(komut):
    """Dosya değiştiremeyeceği belli olan komut; emin değilsek False."""
    komut = re.sub(r"\d?>\s*(?:/dev/null|&\d)", " ", komut)
    if re.search(r">|`|\$\(|<\(|(?<!&)&(?!&)", komut):
        return False
    for parca in re.split(r"&&|\|\||[;|\n]", komut):
        sozler = parca.split()
        if not sozler:
            continue
        if sozler[0] not in _GUVENLI:
            return False
        if sozler[0] == "git" and (sozler[1:2] or [""])[0] not in ("status", "log", "diff", "show"):
            return False
        if sozler[0] == "find" and re.search(r"-(?:delete|exec|execdir|ok|fprint|fls)", parca):
            return False
    return True


def _kisa(metin):
    return hashlib.sha1(str(metin).encode("utf-8", "replace")).hexdigest()[:16]


def _durum_klasoru(kok):
    """Geçici dosyalar proje dışında durur; her projenin klasörü ayrıdır."""
    return pathlib.Path(tempfile.gettempdir()) / f"bekci-{_kisa(os.path.normcase(pathlib.Path(kok).resolve()))}"


def _ekle(yol, kayit):
    with open(yol, "a", encoding="utf-8") as f:
        f.write(json.dumps(kayit) + "\n")


def _nabiz_temizle(yol):
    """Yeni tur: bu oturumun eski komutları bitmiştir; açık kalanı kapat, eskiyi at."""
    pencereler = {}
    for k in _satirlar(yol):
        if {"i", "o", "t"} <= k.keys() and k["t"] > time.time() - 7200:
            pencereler.setdefault(k["i"], {})[k["o"]] = k["t"]
    for p in pencereler.values():
        p.setdefault("son", time.time())
    yol.write_text("".join(json.dumps({"i": i, "o": o, "t": t}) + "\n" for i, p in pencereler.items() for o, t in p.items()),
                   encoding="utf-8")


def _satirlar(yol):
    try:
        metin = yol.read_text(encoding="utf-8")
    except OSError:
        return []
    sonuc = []
    for satir in metin.splitlines():
        try:
            sonuc.append(json.loads(satir))
        except ValueError:
            continue
    return sonuc


def _baskasi_calisti(klasor, oturum, bas, son):
    """[bas, son] sırasında başka bir oturumun komutu ya da düzenlemesi açık mıydı?"""
    pencereler = {}
    for yol in klasor.glob("*.nabiz"):
        if yol.stem != oturum:
            for k in _satirlar(yol):
                if {"i", "o", "t"} <= k.keys():
                    pencereler.setdefault((yol.stem, k["i"]), {})[k["o"]] = k["t"]
    # Sonu gelmeyen pencere (kesilen komut) iki saat sonra sayılmaz.
    return any(p.get("bas", son) <= son and p.get("son", p.get("bas", 0) + 7200) >= bas for p in pencereler.values())


def _sakla(yol, goruntuler):
    # Yanda koşan komut yarım dosya okumasın.
    gecici = yol.with_name(f"{yol.name}.{os.getpid()}")
    gecici.write_text(json.dumps(goruntuler), encoding="utf-8")
    os.replace(gecici, yol)


# Yalnız dal eşitleyen komut: gelen dosyaları ajan yazmadı.
_ESITLEME = re.compile(r"\s*(?:cd\s+[^;&|]+|git(?:\s+-C\s+\S+)?\s+(?:(?:pull|fetch|switch|merge|rebase)\b[^;&|<>`$]*"
                       r"|checkout(?:\s+-[bB])?\s+[^-.\s;&|<>`$][^\s;&|<>`$]*))\s*")


def dal_esitleme(komut):
    komut = re.sub(r"\d?>\s*(?:/dev/null|&\d)", " ", komut)
    komut = re.sub(r"(?<!\|)\|\s*(?:tail|head|cat)\b[^;&|<>`$]*", " ", komut)  # çıktıyı kısaltmak dosya değiştirmez
    parcalar = [p for p in re.split(r"&&|\|\||[;\n]", komut) if p.strip()]
    return any("git" in p for p in parcalar) and all(_ESITLEME.fullmatch(p) for p in parcalar)


def izle(olay):
    ad, oturum = olay.get("hook_event_name"), _kisa(olay.get("session_id", ""))
    klasor = _durum_klasoru(proje(olay))
    klasor.mkdir(parents=True, exist_ok=True)
    defter, onbellek = klasor / f"{oturum}.jsonl", klasor / f"{oturum}.onbellek"
    nabiz = klasor / f"{oturum}.nabiz"
    if ad == "UserPromptSubmit":
        # Defter burada SİLİNMEZ: arka plan işi bitince gelen bildirim de bu kancayı çalıştırıyor.
        # İş kapanınca (bkz. _kapat) boşaltılır.
        defter.touch()  # dosya varsa: izleme açık
        _nabiz_temizle(nabiz)
        return
    arac, kimlik = olay.get("tool_name"), str(olay.get("tool_use_id", ""))
    komutlu = arac in ("Bash", "PowerShell")
    metin = str((olay.get("tool_input") or {}).get("command", ""))
    if komutlu and salt_okunur(metin):
        return
    # Dal eşitleyenin dosyaları kimseye yazılmaz ama penceresi ötekiler için kaydedilir.
    esitleme = komutlu and dal_esitleme(metin)
    once_yolu = klasor / f"{oturum}-{_kisa(kimlik)}.once"
    simdi = time.time()
    if ad == "PreToolUse":
        _ekle(nabiz, {"i": kimlik, "o": "bas", "t": simdi})
        if not komutlu or esitleme:
            return
        try:
            eski = json.loads(onbellek.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            eski = None
        okunan = {}
        g = goruntu(proje(olay), eski, okunan)
        if g is None:
            _ekle(defter, {"sure": True})
            _sakla(onbellek, {**(eski or {}), **okunan})
        once_yolu.write_text(json.dumps([simdi, g]), encoding="utf-8")
        return
    _ekle(nabiz, {"i": kimlik, "o": "son", "t": simdi})
    if not komutlu:
        # Alt ajanın yazdığı ana kayıtta görünmez; sırası da burada tutulur.
        girdi = olay.get("tool_input") or {}
        yol = str(girdi.get("file_path") or girdi.get("notebook_path") or "")
        if ad == "PostToolUse" and yol and not yol.lower().endswith(DUZ_METIN) and _projede(yol, olay):
            goreli = os.path.relpath(os.path.realpath(os.path.join(proje(olay), yol)), os.path.realpath(proje(olay)))
            _ekle(defter, {"duzenleme": simdi, "yol": goreli.lower()})
        return
    if esitleme:
        return
    # Alt ajanın testi ana kayıtta görünmez, bildirimden önceki de yeni turda kaybolur:
    # başarılı denemeyi burada not et. Arka plana atılan henüz bitmemiştir.
    cevap = olay.get("tool_response")
    cevap = "\n".join(str(v) for v in cevap.values()) if isinstance(cevap, dict) else str(cevap or "")
    if ad == "PostToolUse" and DENEME.search(metin) and not ortulu_kaldi(metin, cevap) and not (olay.get("tool_input") or {}).get("run_in_background"):
        _ekle(defter, {"deneme": simdi})
    try:
        bas, once = json.loads(once_yolu.read_text(encoding="utf-8"))
        once_yolu.unlink()
    except (OSError, ValueError):
        return
    if once is None:
        return
    okunan = {}
    sonra = goruntu(proje(olay), once, okunan)
    if sonra is None:
        _ekle(defter, {"sure": True})
        _sakla(onbellek, {**once, **okunan})  # sonraki komut kaldığı yerden sürsün
        return
    _sakla(onbellek, sonra)
    belirsiz = None
    for yol in once.keys() | sonra.keys():
        a, b = once.get(yol), sonra.get(yol)
        if (a and a[2]) == (b and b[2]):
            continue
        if belirsiz is None:
            belirsiz = _baskasi_calisti(klasor, oturum, bas, time.time())
        _ekle(defter, {"yol": yol, "once": a and a[2], "an": b[1] / 1e9 if b else simdi, "belirsiz": belirsiz})


def _oturum_defteri(olay):
    return _durum_klasoru(proje(olay)) / f"{_kisa(olay.get('session_id', ''))}.jsonl"


def dokunmadi(olay):
    """İzleme açık ve bu ajan bu turda hiçbir kod ya da ayar dosyasını değiştirmemiş mi? Emin değilsek False."""
    if not olay.get("transcript_path") or not _oturum_defteri(olay).is_file():
        return False
    try:
        cagrilar, _ = tur_oku(olay["transcript_path"])
    except OSError:
        return False
    for c in cagrilar:
        yol = str((c.get("input") or {}).get("file_path") or (c.get("input") or {}).get("notebook_path") or "")
        if c.get("name") in ("Write", "Edit", "MultiEdit", "NotebookEdit") and not yol.lower().endswith(DUZ_METIN) \
                and _projede(yol, olay):
            return False
    satirlar = _satirlar(_oturum_defteri(olay))
    return not any(k.get("sure") or k.get("duzenleme") or k.get("yol") and not k.get("belirsiz") for k in satirlar)


def komutla_degisen(olay):
    """Ajanın kendi komutlarıyla değişmiş ve hâlâ farklı duran dosyalar:
    (yollar, son değişiklik anı, uyarı)."""
    kok = proje(olay)
    ilk, kesin, belirsiz, duzenlenen, an, sure = {}, set(), set(), set(), 0.0, False
    for k in _satirlar(_oturum_defteri(olay)):
        if k.get("sure"):
            sure = True
            continue
        if "duzenleme" in k and "yol" in k:
            duzenlenen.add(k["yol"])
            an = max(an, k["duzenleme"])
            continue
        if not {"yol", "once", "an", "belirsiz"} <= k.keys():
            continue  # yarım ya da yabancı satır
        ilk.setdefault(k["yol"], k["once"])
        if k["belirsiz"]:
            belirsiz.add(k["yol"])
        else:
            kesin.add(k["yol"])
            an = max(an, k["an"])
    def farkli(yol):
        try:
            return _ozet(os.path.join(kok, yol)) != ilk[yol]
        except OSError:
            return ilk[yol] is not None
    degisen = sorted({a.lower() for a in kesin if farkli(a)} | duzenlenen)
    supheli = sorted(a for a in belirsiz - kesin if farkli(a))
    uyarilar = []
    if sure:
        uyarilar.append("süre aşıldı; komutla yapılan değişiklikler KONTROL EDİLMEDİ")
    if supheli:
        uyarilar.append(f"{', '.join(supheli[:3])} değişti ama aynı anda başka oturum çalıştı, kimin yaptığı belirsiz; durdurmadım")
    return degisen, an, ("Bekçi: " + ". ".join(uyarilar) + ".") if uyarilar else None


def _bitti_mi(c, an):
    """Komut, son değişiklikten sonra mı bitti? Kayıtta zaman yoksa bilinemez, sayılır."""
    try:
        return datetime.datetime.fromisoformat(c["_zaman"].replace("Z", "+00:00")).timestamp() + 0.002 >= an
    except (KeyError, AttributeError, ValueError):
        return True


def tur_oku(yol):
    """Kayıttaki son kullanıcı mesajından sonrası: (başarılı araç çağrıları, son ajan metni)."""
    cagrilar, hatali, metin, ciktilar, zamanlar = [], set(), "", {}, {}
    with open(yol, encoding="utf-8", errors="replace") as f:
        for satir in f:
            try:
                k = json.loads(satir)
            except ValueError:
                continue
            if k.get("isSidechain") or k.get("type") not in ("user", "assistant"):
                continue
            icerik = (k.get("message") or {}).get("content")
            if isinstance(icerik, str):
                icerik = [{"type": "text", "text": icerik}]
            parcalar = [x for x in icerik or [] if isinstance(x, dict)]
            sonuc = [x for x in parcalar if x.get("type") == "tool_result"]
            if k["type"] == "user":
                hatali.update(x.get("tool_use_id") for x in sonuc if x.get("is_error"))
                ciktilar.update((x.get("tool_use_id"), str(x.get("content", ""))) for x in sonuc)
                zamanlar.update((x.get("tool_use_id"), k.get("timestamp")) for x in sonuc)
                if not sonuc and not k.get("isMeta"):
                    cagrilar, hatali, metin = [], set(), ""  # yeni tur
                continue
            cagrilar += [x for x in parcalar if x.get("type") == "tool_use"]
            metin = "\n".join(x.get("text", "") for x in parcalar if x.get("type") == "text") or metin
    return [dict(c, _cikti=ciktilar.get(c.get("id"), ""), _zaman=zamanlar.get(c.get("id"))) for c in cagrilar if c.get("id") not in hatali], metin


def _kanitladi(c):
    return (c.get("name") in ("Bash", "PowerShell") and "KANITLANDI" in c.get("_cikti", "")
            and bool(KIRMIZI.search(str((c.get("input") or {}).get("command", "")))))


def _sinanamadi(c):
    """Süre sınırı aşıldı: işi kilitleme, ama kullanıcıya söyle."""
    return (c.get("name") in ("Bash", "PowerShell") and c.get("_cikti", "").lstrip("[{' ").startswith(("SINANMADI", "type': 'text', 'text': 'SINANMADI"))
            and bool(KIRMIZI.search(str((c.get("input") or {}).get("command", "")))))


def _projede(yol, olay):
    """Düzenlenen dosya projenin kodu mu? Dışarıdaki karalama dosyası sayılmaz."""
    try:
        goreli = pathlib.Path(os.path.realpath(os.path.join(proje(olay), yol))).relative_to(os.path.realpath(proje(olay)))
    except ValueError:
        return False
    if goreli.parts[:2] == (".claude", "worktrees"):
        goreli = pathlib.Path(*goreli.parts[2:] or ["."])
    return not ATLA.intersection(goreli.parts[:-1])


def eksik_kanit(olay, kirmizi=False, disaridan=((), 0.0)):
    """Kanıt eksikse ne eksik olduğunu söyleyen metin, değilse None."""
    cagrilar, metin = tur_oku(olay["transcript_path"])
    metin = str(olay.get("last_assistant_message") or metin)
    if ACIK.search(metin) or ACIK_KANIT.search(metin) or not IDDIA.search(metin):
        return None
    son, degisen = -1, []
    for i, c in enumerate(cagrilar):
        yol = str((c.get("input") or {}).get("file_path") or (c.get("input") or {}).get("notebook_path") or "")
        if c.get("name") in ("Write", "Edit", "MultiEdit", "NotebookEdit") and not yol.lower().endswith(DUZ_METIN) \
                and _projede(yol, olay):
            son, degisen = i, degisen + [yol.lower()]
    # Komutla yapılan değişiklikte sıra, dosyanın zamanı ile komutun bitiş zamanından anlaşılır.
    an = disaridan[1]
    degisen += disaridan[0]
    if not degisen:
        return None
    if kirmizi and DUZELDI.search(metin) and not all(y.endswith(GORSEL) for y in degisen):
        if not any((_kanitladi(c) or _sinanamadi(c)) and _bitti_mi(c, an) for c in cagrilar[son + 1:]):
            return ("düzelttiğini söylüyorsun ama testin düzeltme yokken kaldığı gösterilmedi "
                    "(mnemosyne --kirmizi \"test komutu\" --dosya DOSYA; olmuyorsa 'kanıtlayamadım' yaz)")
    satirlar = _satirlar(_oturum_defteri(olay))
    sinir = max([an, *(k.get("duzenleme", 0) for k in satirlar)])  # son değişiklik
    denendi = any(k.get("deneme", 0) >= sinir > 0 for k in satirlar)
    bakildi = False
    for c in cagrilar[son + 1:]:
        ad, girdi = str(c.get("name", "")), c.get("input") or {}
        if ad in ("Bash", "PowerShell") and _bitti_mi(c, an) and (
                DENEME.search(str(girdi.get("command", ""))) and not ortulu_kaldi(str(girdi.get("command", "")), c.get("_cikti", ""))
                or _kanitladi(c) or _sinanamadi(c)):
            denendi = True
        if "screenshot" in (ad + str(girdi.get("action", ""))).lower() or (
                ad == "Read" and str(girdi.get("file_path", "")).lower().endswith(RESIM)):
            bakildi = True
    if any(y.endswith(GORSEL) for y in degisen):
        return None if bakildi else "görünen bir dosya değişti ama sonucun resmi açılmadı (ekran görüntüsü al ve bak)"
    return None if denendi or bakildi else "dosya değişti ama ondan sonra test ya da deneme koşulmadı"


def _kapat(olay):
    """İş kapandı (sonuç söylendi ve kilit geçirdi): eski değişiklikler bir daha sorulmaz.
    İddiasız bir ara durakta defter durur."""
    soz = str(olay.get("last_assistant_message") or tur_oku(olay["transcript_path"])[1])
    defter = _oturum_defteri(olay)
    if defter.is_file() and (IDDIA.search(soz) or ACIK.search(soz) or ACIK_KANIT.search(soz)):
        defter.write_text("", encoding="utf-8")


def kanit_kontrolu(olay, kirmizi=False):
    if not olay.get("transcript_path"):
        return
    try:
        *disaridan, uyari = komutla_degisen(olay)
        eksik = eksik_kanit(olay, kirmizi, disaridan)
        if not eksik or olay.get("stop_hook_active"):
            _kapat(olay)
        if not eksik and uyari:
            yaz({"systemMessage": uyari})
            return
        if not eksik and kirmizi and any(map(_sinanamadi, tur_oku(olay["transcript_path"])[0])):
            yaz({"systemMessage": "Bekçi: test süre sınırını aştı; düzeltme SINANMADI."})
            return
    except OSError:
        yaz({"systemMessage": "Bekçi: oturum kaydı okunamadı, kanıt kontrolü YAPILMADI."})
        return
    if not eksik:
        return
    if olay.get("stop_hook_active"):
        yaz({"systemMessage": f"Bekçi: kanıt hâlâ yok ({eksik}). 'Bitti' sözüne güvenme."})
        return
    yaz({"decision": "block",
         "reason": f"Bekçi: 'bitti' dedin ama {eksik}. Kanıtla, ya da açıkça 'test bekliyor' yaz."})


def _surec_agacini_oldur(p):
    if os.name == "nt":
        try:
            subprocess.run(["taskkill", "/T", "/F", "/PID", str(p.pid)],
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=10)
        except (OSError, subprocess.SubprocessError):
            pass
        try:
            p.kill()
        except OSError:
            pass
        return
    try:
        os.killpg(p.pid, signal.SIGKILL)
    except (ProcessLookupError, PermissionError):
        try:
            p.kill()
        except OSError:
            pass


def kontrol_calistir(komut, kok, zaman_asimi=120):
    """Kontrol komutunu koş; zaman aşımında kabuğu ve başlattığı süreçleri kapat."""
    ayar = {"shell": True, "cwd": kok, "stdout": subprocess.PIPE, "stderr": subprocess.PIPE}
    if os.name == "nt":
        ayar["creationflags"] = getattr(subprocess, "CREATE_NEW_PROCESS_GROUP", 0)
    else:
        ayar["start_new_session"] = True
    p = subprocess.Popen(komut, **ayar)
    try:
        cikti, hata = p.communicate(timeout=zaman_asimi)
    except subprocess.TimeoutExpired:
        _surec_agacini_oldur(p)
        try:
            p.communicate(timeout=5)
        except subprocess.TimeoutExpired:
            p.kill()
            try:
                p.communicate(timeout=5)
            except subprocess.TimeoutExpired:
                for akis in (p.stdout, p.stderr):
                    if akis:
                        akis.close()
        raise
    return p.returncode, cikti + hata


def bitis_kontrolu(olay, zaman_asimi=120):
    kok = proje(olay)
    ayar = kok / "bekci.json"
    if not ayar.is_file():
        kanit_kontrolu(olay)
        return
    try:
        secim = json.loads(ayar.read_text(encoding="utf-8-sig"))
        kirmizi = secim.get("kirmizi", False)
        komut = secim.get("kontrol")
        assert isinstance(kirmizi, bool) and (komut is None and kirmizi or isinstance(komut, str) and komut.strip())
    except Exception:
        yaz({"systemMessage": "Bekçi: bekci.json okunamadı, kontrol YAPILMADI."})
        return
    if komut is None:
        kanit_kontrolu(olay, kirmizi)
        return
    try:
        kod, cikti_baytlari = kontrol_calistir(komut, kok, zaman_asimi)
        gecti = kod == 0
        cikti = cikti_baytlari.decode("utf-8", "replace")[-1500:]
    except subprocess.TimeoutExpired:
        gecti, cikti = False, f"kontrol {zaman_asimi} saniyede bitmedi"
    if gecti:
        kanit_kontrolu(olay, kirmizi)
        return
    if dokunmadi(olay):
        yaz({"systemMessage": f"Bekçi: '{komut}' GEÇMİYOR ama bu turda ajan dosya değiştirmedi; durdurmadım."})
        return
    if olay.get("stop_hook_active"):
        # İkinci kez engellersek sonsuz döngü olabilir: bırak, ama kullanıcıya söyle.
        yaz({"systemMessage": "Bekçi: kontrol hâlâ GEÇMİYOR. 'Bitti' sözüne güvenme."})
        return
    yaz({"decision": "block",
         "reason": f"Bekçi: '{komut}' geçmedi. Düzelt ya da neden düzelmediğini açıkça yaz.\n{cikti}"})


_YOL_ARG = "${CLAUDE_PROJECT_DIR}/.claude/hooks/bekci.py"


def _bizim(kanca):
    return isinstance(kanca, dict) and (kanca.get("args") or [None])[0] == _YOL_ARG


def _ayikla(veri):
    """Ayardan yalnız bizim kancalarımızı çıkarır; boşalan grubu ve olayı da."""
    kancalar = veri.get("hooks", {})
    cikan = False
    for olay_adi in list(kancalar):
        gruplar, degisti = [], False
        for grup in kancalar[olay_adi]:
            kalan = [k for k in grup["hooks"] if not _bizim(k)]
            if len(kalan) == len(grup["hooks"]):
                gruplar.append(grup)  # kullanıcının boş grubu da kalır
                continue
            degisti = cikan = True
            if kalan:
                gruplar.append({**grup, "hooks": kalan})
        if not degisti:
            continue
        if gruplar:
            kancalar[olay_adi] = gruplar
        else:
            del kancalar[olay_adi]
    if cikan and not kancalar:
        del veri["hooks"]
    return veri


def _yalin(veri):
    """Boş kanca listeleri yokmuş gibi; karşılaştırma için."""
    kancalar = {a: g for a, g in veri.get("hooks", {}).items() if g}
    return {**{a: d for a, d in veri.items() if a != "hooks"}, **({"hooks": kancalar} if kancalar else {})}


def kur(klasor, silme=False, sok=False):
    """Kilidi projeye takar ya da söker; öteki ayarlara ve kullanıcının dosyalarına dokunmaz."""
    kok = pathlib.Path(klasor)
    if not kok.is_dir():
        return f"HATA klasör yok: {klasor}"
    claude = kok / ".claude"
    ayar, hedef = claude / "settings.json", claude / "hooks" / "bekci.py"
    liste = claude / "hooks" / "bekci_kurulum.json"  # neyi biz oluşturduk
    if hedef.is_file() and "Claude Code bekçisi" not in hedef.read_text(encoding="utf-8", errors="replace")[:200]:
        return f"HATA {hedef} bekçiye ait değil; dokunulmadı."
    try:
        metin = ayar.read_bytes().decode("utf-8") if ayar.is_file() else None
        veri = json.loads(metin.lstrip("\ufeff")) if metin is not None else {}
        once = json.dumps(veri, sort_keys=True)
        veri = _ayikla(veri)
        takili = json.dumps(veri, sort_keys=True) != once
        if liste.is_file():
            kayit = json.loads(liste.read_text(encoding="utf-8"))
        else:
            # Elle ya da eski sürümle kurulmuşsa bugünkü ayar "özgün" değildir.
            kayit = {"klasorler": [p.name for p in (claude, claude / "hooks") if not p.is_dir()],
                     "ayar": None if takili else metin, "bilinmiyor": takili}
        eski = None if kayit["ayar"] is None else _ayikla(json.loads(kayit["ayar"].lstrip("\ufeff")))
    except (ValueError, AttributeError, TypeError, KeyError):
        return f"HATA {ayar} okunamadı; dokunulmadı."
    if sok:
        if not liste.is_file() and not hedef.is_file() and not takili:
            return "Bekçi kurulu değil; dokunulmadı."
        if _yalin(veri) == _yalin(eski or {}) and kayit["ayar"] is not None:
            ayar.write_bytes(kayit["ayar"].encode("utf-8"))  # kullanıcının dosyası harfi harfine
        elif not veri and kayit["ayar"] is None and not kayit.get("bilinmiyor"):
            ayar.unlink(missing_ok=True)
        else:
            ayar.write_text(json.dumps(veri, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        for p in (hedef, liste, claude / "bekci_onay.txt"):
            p.unlink(missing_ok=True)
        for ad, p in (("hooks", claude / "hooks"), (".claude", claude)):
            if ad in kayit["klasorler"] and p.is_dir() and not any(p.iterdir()):
                p.rmdir()
        durum = _durum_klasoru(kok)  # ortamdaki CLAUDE_PROJECT_DIR başka projeyi gösterebilir
        for p in durum.glob("*"):
            p.unlink(missing_ok=True)
        if durum.is_dir():
            durum.rmdir()
        return "Bekçi söküldü. Açık oturumu yeniden başlat."
    komut = "python" if os.name == "nt" else "python3"
    def kanca(*ek, **alan):
        return {"type": "command", "command": komut, "args": [_YOL_ARG, *ek], **alan}
    komutlar = "Bash|PowerShell|Write|Edit|NotebookEdit"
    kancalar = veri.setdefault("hooks", {})
    def ekle(olay_adi, k, matcher=None):
        kancalar.setdefault(olay_adi, []).append({**({"matcher": matcher} if matcher else {}), "hooks": [k]})
    ekle("Stop", kanca(timeout=150))
    ekle("UserPromptSubmit", kanca("izle"))
    for olay_adi in ("PreToolUse", "PostToolUse", "PostToolUseFailure"):
        ekle(olay_adi, kanca("izle"), komutlar)
    if silme:
        ekle("PreToolUse", kanca(), komutlar)
        ekle("UserPromptSubmit", kanca())
    hedef.parent.mkdir(parents=True, exist_ok=True)
    liste.write_text(json.dumps(kayit), encoding="utf-8")
    hedef.write_bytes(pathlib.Path(__file__).resolve().read_bytes())
    ayar.write_text(json.dumps(veri, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    uyari = "" if shutil.which(komut) else f" UYARI: '{komut}' komutu bulunamadı; kancalar çalışmaz."
    return f"Bekçi takıldı ({'bitti + silme' if silme else 'yalnız bitti'} kilidi). Oturumu yeniden başlat." + uyari


def main():
    if sys.argv[1:] == ["izle"]:
        try:
            izle(json.loads(sys.stdin.buffer.read().decode("utf-8", "replace")))
        except Exception:
            pass  # izleme işi asla kilitlemez
        return
    if len(sys.argv) > 1:
        secenek, *geri = sys.argv[1:]
        if secenek not in ("--kur", "--sok") or not geri or geri[1:] not in ([], ["--silme"]):
            sys.exit("Kullanım: bekci.py --kur KLASOR [--silme] | --sok KLASOR")
        for akis in (sys.stdout, sys.stderr):
            akis.reconfigure(errors="replace")  # Türkçe harf yazamayan konsol
        try:
            sonuc = kur(geri[0], silme=geri[1:] == ["--silme"], sok=secenek == "--sok")
        except OSError as h:
            sonuc = f"HATA dosya yazılamadı: {h}"
        print(sonuc)
        sys.exit(sonuc.startswith("HATA"))
    olay = json.loads(sys.stdin.buffer.read().decode("utf-8", "replace"))
    ad = olay.get("hook_event_name")
    if ad == "PreToolUse":
        silme_kontrolu(olay)
    elif ad == "Stop":
        bitis_kontrolu(olay)
    elif ad == "UserPromptSubmit":
        onay_al(olay)


if __name__ == "__main__":
    main()
