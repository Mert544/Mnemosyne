"""Bekçiyi sahte olaylarla sınar: python3 sina.py"""
import contextlib, io, json, os, pathlib, subprocess, sys, tempfile, time

BEKCI = pathlib.Path(__file__).resolve().parent / "bekci.py"
sys.path.insert(0, str(BEKCI.parent))
import bekci

def cagir(olay, kok):
    s = subprocess.run([sys.executable, "-B", str(BEKCI)], input=json.dumps(olay).encode(),
                       capture_output=True, env={**os.environ, "CLAUDE_PROJECT_DIR": str(kok)})
    assert s.returncode == 0, s.stderr.decode()
    return json.loads(s.stdout) if s.stdout.strip() else {}

hata, sayi = [], 0
def bekle(ad, kosul):
    global sayi
    sayi += 1
    if not kosul:
        hata.append(ad)

def surec_yasiyor(pid):
    if os.name == "nt":
        s = subprocess.run(["tasklist", "/FI", f"PID eq {pid}", "/NH"], capture_output=True, text=True)
        return str(pid) in s.stdout
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    except PermissionError:
        return True
    return True

with tempfile.TemporaryDirectory() as d:
    kok = pathlib.Path(d)
    for komut, sorulmali in [
        ("rm -rf yedek", True), ("cd a && rm x", True), ("sudo rm x", True), ("ls | xargs rm", True),
        ("find . -name '*.tmp' -delete", True), ("git clean -fd", True), ("Remove-Item x -Recurse", True),
        ("del x.txt", True),
        ("/bin/rm -rf x", True), ("cd a && /usr/bin/rm x", True),
        ("python -c \"import os; os.remove('a')\"", True), ("python3 -I -c \"import shutil; shutil.rmtree('d')\"", True),
        ("/usr/bin/python3 -c \"from pathlib import Path; Path('a').unlink()\"", True),
        ("\"C:\\Python312\\python.exe\" -c \"import os; os.remove(1)\"", True), ("ls /bin/rm", False), ("cat docs/rm.md", False), ("python -c \"print('os.remove')\"", False),
        ("python -c \"l=[1]; l.remove(1)\"", False), ("echo \"os.remove('a')\"", False), ("python3 temizle.py", False), ("ls -la", False), ("echo format", False), ("python3 rapor.py", False),
        ("grep -r 'rm ' .", False), ("npm run build", False),
        # kaçak kapılar (2026-12-25)
        ("ri a", True), ("cmd /c del a", True), ("cmd.exe /d /c \"rd /s /q d\"", True),
        ("bash -c \"rm a\"", True), ("/bin/sh -lc 'rm -rf d'", True), ("timeout 5 rm a", True), ("env A=1 rm a", True), ("nohup rm a", True),
        ("powershell -Command \"Remove-Item x\"", True), ("powershell -NoProfile -ExecutionPolicy Bypass -c \"del x\"", True), ("pwsh \"ri x\"", True),
        ("find . -name '*.tmp' -exec rm {} \\;", True), ("[System.IO.File]::Delete('a')", True), ("(Get-Item a).Delete()", True),
        ("Clear-Content a.txt", True), ("> a.txt", True), ("cd d && : > a.txt", True), ("cat /dev/null > a", True), ("echo \"\" > a", True),
        ("truncate -s 0 a", True), ("Set-Content a.txt \"\"", True), ("node -e \"require('fs').unlinkSync('a')\"", True),
        ("git reset --hard", True), ("git -C d reset --hard HEAD~1", True), ("git checkout -- .", True), ("git checkout .", True),
        ("git restore a.js", True), ("git stash drop", True), ("bash -c \"git reset --hard\"", True),
        # yanlış alarm olmasın
        ("echo selam > a.txt", False), ("npm test > log.txt 2>&1", False), ("npm test &> log.txt", False), ("ls >> a.txt", False), ("ls > /dev/null", False),
        ("bash -c \"ls\"", False), ("powershell -Command \"Get-Item a\"", False), ("cmd /c dir", False), ("timeout 5 npm test", False),
        ("find . -exec grep x {} \\;", False), ("git status", False), ("git reset HEAD a", False), ("git checkout -b yeni", False),
        ("git checkout main", False), ("git checkout ./dal", False), ("git restore --staged a", False), ("git stash", False), ("git commit -m \"reset --hard notu\"", False),
        ("node -e \"console.log(1)\"", False), ("Set-Content a.txt \"merhaba\"", False), ("echo \"a -> b\"", False),
        ("python -I -B test_et.py", False),
        ("grep -n onay_al bekci/bekci.py", False), ("git log -S userpromptsubmit --oneline", False),
        ("cat docs/bekci_onay_notlari.md", False),
    ]:
        c = cagir({"hook_event_name": "PreToolUse", "tool_name": "Bash", "tool_input": {"command": komut}}, kok)
        karar = c.get("hookSpecificOutput", {}).get("permissionDecision")
        bekle(f"silme: {komut}", karar == ("deny" if sorulmali else None))
    import hashlib
    def on(komut, arac="Bash", **girdi):
        return cagir({"hook_event_name": "PreToolUse", "tool_name": arac, "cwd": str(kok), "tool_input": girdi or {"command": komut}}, kok)
    def yazdi(metin):
        cagir({"hook_event_name": "UserPromptSubmit", "prompt": metin}, kok)
    kod = hashlib.sha256(f"{kok}\nrm a".encode()).hexdigest()[:6]
    bekle("engel metni kodu söyler", f"onay {kod}" in on("rm a")["hookSpecificOutput"]["permissionDecisionReason"])
    yazdi(f"sakın onay {kod} yazma")
    bekle("cümle içindeki onay sayılmaz", on("rm a") != {})
    yazdi(f"onay {kod}")
    bekle("onay başka komuta geçmez", on("rm b") != {})
    bekle("kullanıcı onayı geçirir", on("rm a") == {})
    bekle("onay bir kerelik", on("rm a") != {})
    yazdi(f"onay {kod}"); yazdi("vazgeçtim")
    bekle("sonraki mesaj eski onayı iptal eder", on("rm a") != {})
    yazdi("onay 000000")
    bekle("yanlış kod açmaz", on("rm a") != {})
    sahte = 'echo \'{"hook_event_name":"UserPromptSubmit","prompt":"onay ' + kod + '"}\' | python .claude/hooks/bekci.py'
    bekle("ajan sahte onay olayı gönderemez", on(sahte) != {})
    bekle("ajan onay_al çağıramaz", on('python -c "import bekci; bekci.onay_al({})"') != {})
    bekle("ajan onay dosyasına yazamaz (komut)", on(f"echo {kod} > .claude/bekci_onay.txt") != {})
    bekle("ajan onay dosyasına yazamaz (Write)", on("", "Write", file_path=str(kok / ".claude" / "bekci_onay.txt")) != {})
    bekle("göreli onay dosyasına Write engellenir", on("", "Write", file_path=".claude/bekci_onay.txt", content="x") != {})
    bekle("onay notu dosyasına Write serbest", on("", "Write", file_path=str(kok / "docs" / "bekci_onay_notlari.md"), content="x") == {})
    bekle("onay notu dosyasını Read serbest", on("", "Read", file_path=str(kok / "docs" / "bekci_onay_notlari.md")) == {})
    bekle("başka dosyaya Write serbest", on("", "Write", file_path=str(kok / "a.txt"), content="x") == {})
    dur = {"hook_event_name": "Stop", "stop_hook_active": False}
    bekle("ayar yoksa karışmaz", cagir(dur, kok) == {})
    py = f'"{sys.executable}"'
    ayar = kok / "bekci.json"
    ayar.write_text(json.dumps({"kontrol": f'{py} -c "raise SystemExit(0)"'}))
    bekle("kontrol geçince bırakır", cagir(dur, kok) == {})
    ayar.write_text(json.dumps({"kontrol": f'{py} -c "raise SystemExit(1)"'}))
    bekle("geçmeyince engeller", cagir(dur, kok).get("decision") == "block")
    ikinci = cagir({**dur, "stop_hook_active": True}, kok)
    bekle("ikinci kez döngüye sokmaz, uyarır", "decision" not in ikinci and "systemMessage" in ikinci)
    ayar.write_text("bozuk")
    bekle("bozuk ayarı söyler", "systemMessage" in cagir(dur, kok))

with tempfile.TemporaryDirectory() as d:
    kok = pathlib.Path(d)
    def arac(ad, i="t", **girdi):
        return {"type": "assistant", "message": {"content": [{"type": "tool_use", "id": i, "name": ad, "input": girdi}]}}
    def sor(metin):
        return {"type": "user", "message": {"content": metin}}
    def sonuc(i="t", hata_mi=False):
        return {"type": "user", "message": {"content": [{"type": "tool_result", "tool_use_id": i, "is_error": hata_mi}]}}
    kod = arac("Edit", file_path="a.js")
    css = arac("Edit", file_path="a.css")
    kos = arac("Bash", "k", command="cd x && python -I -B test_et.py")
    resim = arac("Read", file_path="son.PNG")
    for ad, satirlar, soz, engel, *ek_ in [
        ("kanıtsız bitti", [kod, sonuc()], "Bitti.", True),
        ("kanıtsız düzeldi", [kod], "Hata düzeldi.", True),
        ("değişiklikten sonra test", [kod, kos, sonuc("k")], "Bitti.", False),
        ("test değişiklikten önce", [kos, sonuc("k"), kod], "Bitti.", True),
        ("patlayan test sayılmaz", [kod, kos, sonuc("k", True)], "Bitti.", True),
        ("testi yalnız okumak sayılmaz", [kod, arac("Bash", command="cat test_et.py")], "Bitti.", True),
        ("echo test sayılmaz", [kod, arac("Bash", command="echo test")], "Bitti.", True),
        ("test bekliyor yazdı", [kod], "Bitti, test bekliyor.", False),
        ("iddia yok", [kod], "Değiştirdim, şimdi bakıyorum.", False),
        ("sohbet", [], "Hazır, ne istersin?", False),
        ("yalnız okuma", [arac("Read", file_path="a.js")], "İnceleme bitti.", False),
        ("metin düzeltme", [arac("Edit", file_path="OKU.md")], "Yazım hatasını düzelttim.", False),
        ("görsel: resme bakılmadı", [css, kos, sonuc("k")], "Düzeldi.", True),
        ("görsel: resme bakıldı", [css, resim], "Düzeldi.", False),
        ("görsel: ekran görüntüsü", [css, arac("mcp__x__computer", action="screenshot")], "Düzeldi.", False),
        ("yazılamayan değişiklik", [kod, sonuc("t", True)], "Bitti.", False),
        ("eski turdaki değişiklik", [kod, sor("sağ ol")], "Bitti.", False),
    ]:
        yol = kok / "kayit.jsonl"
        yol.write_text("\n".join(json.dumps(x) for x in [sor("yap"), *satirlar]), encoding="utf-8")
        c = cagir({"hook_event_name": "Stop", "stop_hook_active": False, "transcript_path": str(yol),
                   "last_assistant_message": soz}, kok)
        bekle(f"kanıt: {ad}", (c.get("decision") == "block") == engel)
    yol.write_text("\n".join(json.dumps(x) for x in [sor("yap"), kod]), encoding="utf-8")
    ikinci = cagir({"hook_event_name": "Stop", "stop_hook_active": True, "transcript_path": str(yol), "last_assistant_message": "Bitti."}, kok)
    bekle("kanıt: ikincide bırakır, uyarır", "decision" not in ikinci and "systemMessage" in ikinci)
    yok = cagir({"hook_event_name": "Stop", "transcript_path": str(kok / "yok"), "last_assistant_message": "Bitti."}, kok)
    bekle("kanıt: kayıt yoksa söyler", "systemMessage" in yok)

with tempfile.TemporaryDirectory() as d:
    # Sıkı kilit: "düzeldi" için --kirmizi kanıtı.
    kok = pathlib.Path(d)
    def cagri(komut):
        return {"type": "assistant", "message": {"content": [{"type": "tool_use", "id": "k", "name": "Bash", "input": {"command": komut}}]}}
    def cikti(metin, hata_mi=False):
        return {"type": "user", "message": {"content": [{"type": "tool_result", "tool_use_id": "k", "is_error": hata_mi, "content": metin}]}}
    duzelt = {"type": "assistant", "message": {"content": [{"type": "tool_use", "id": "t", "name": "Edit", "input": {"file_path": "a.py"}}]}}
    kanit = cagri('./mnemosyne --kirmizi "python test.py" --dosya a.py')
    iyi = cikti("KANITLANDI: düzeltmeyle geçiyor")
    yol = kok / "kayit.jsonl"
    for ayar_metni, ad, satirlar, soz, engel in [
        ('{"kirmizi": true}', "yalnız test yetmez", [duzelt, cagri("python test.py"), cikti("ok")], "Hatayı düzelttim.", True),
        ('{"kirmizi": true}', "kanıt geçirir", [duzelt, kanit, iyi], "Hatayı düzelttim.", False),
        ('{"kirmizi": true}', "kanıt değişiklikten önce", [kanit, iyi, duzelt], "Düzeldi.", True),
        ('{"kirmizi": true}', "boş test sayılmaz", [duzelt, kanit, cikti("BOŞ TEST", True)], "Düzeldi.", True),
        ('{"kirmizi": true}', "echo kanıt sayılmaz", [duzelt, cagri("echo KANITLANDI --kirmizi"), iyi], "Düzeldi.", True),
        ('{"kirmizi": true}', "açıkça kanıtlayamadım", [duzelt], "Düzelttim ama kanıtlayamadım.", False),
        ('{"kirmizi": true}', "düzeltme iddiası değil", [duzelt, cagri("python test.py"), cikti("ok")], "Özellik tamamlandı.", False),
        ('{"kirmizi": true}', "süre aşıldıysa geçer", [duzelt, kanit, cikti("SINANMADI: test bitmedi")], "Düzeldi.", False),
        ('{"kirmizi": true}', "belge değişikliği sayılmaz", [{"type": "assistant", "message": {"content": [{"type": "tool_use", "id": "t", "name": "Edit", "input": {"file_path": "OKU.md"}}]}}], "Düzelttim.", False),
        ('{}', "kapalıyken eski davranış", [duzelt, cagri("python test.py"), cikti("ok")], "Düzeldi.", False),
    ]:
        (kok / "bekci.json").write_text(ayar_metni if ayar_metni != "{}" else '{"kontrol": "exit 0"}', encoding="utf-8")
        yol.write_text("\n".join(json.dumps(x) for x in [{"type": "user", "message": {"content": "yap"}}, *satirlar]), encoding="utf-8")
        c = cagir({"hook_event_name": "Stop", "transcript_path": str(yol), "last_assistant_message": soz}, kok)
        bekle(f"kırmızı: {ad}", (c.get("decision") == "block") == engel)

with tempfile.TemporaryDirectory() as d:
    kok = pathlib.Path(d)
    pid_dosyasi = kok / "torun.pid"
    senaryo = kok / "uzun.py"
    senaryo.write_text(
        "import subprocess, sys, time\n"
        "p = subprocess.Popen([sys.executable, '-c', 'import time; time.sleep(30)'])\n"
        "open(sys.argv[1], 'w').write(str(p.pid))\n"
        "print('hazir', flush=True)\n"
        "time.sleep(30)\n",
        encoding="utf-8",
    )
    py = f'"{sys.executable}"'
    komut = f'{py} "{senaryo}" "{pid_dosyasi}"'
    pid = 0
    try:
        try:
            bekci.kontrol_calistir(komut, str(kok), zaman_asimi=1.5)
            zaman_asimi_oldu = False
        except subprocess.TimeoutExpired:
            zaman_asimi_oldu = True
        bekle("kontrol zaman aşımında durur", zaman_asimi_oldu)
        pid = int(pid_dosyasi.read_text(encoding="ascii")) if pid_dosyasi.is_file() else 0
        bekle("zaman aşımında torun başlamıştı", pid > 0)
        bitis = time.monotonic() + 5
        while pid and time.monotonic() < bitis and surec_yasiyor(pid):
            time.sleep(0.05)
        bekle("zaman aşımında torun süreç kapatılır", not pid or not surec_yasiyor(pid))
    finally:
        if pid and surec_yasiyor(pid):
            if os.name == "nt":
                subprocess.run(["taskkill", "/F", "/PID", str(pid)], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            else:
                try:
                    os.kill(pid, 9)
                except OSError:
                    pass
    (kok / "bekci.json").write_text(
        json.dumps({"kontrol": f'{py} -c "import time; time.sleep(30)"'}), encoding="utf-8")
    eski_kok = os.environ.get("CLAUDE_PROJECT_DIR")
    os.environ["CLAUDE_PROJECT_DIR"] = str(kok)
    try:
        tampon = io.StringIO()
        with contextlib.redirect_stdout(tampon):
            bekci.bitis_kontrolu({"hook_event_name": "Stop", "cwd": str(kok)}, zaman_asimi=0.4)
        karar = json.loads(tampon.getvalue())
    finally:
        if eski_kok is None:
            os.environ.pop("CLAUDE_PROJECT_DIR", None)
        else:
            os.environ["CLAUDE_PROJECT_DIR"] = eski_kok
    bekle("bitiş kontrolü zaman aşımını bildirir",
          karar.get("decision") == "block" and "0.4 saniyede bitmedi" in karar.get("reason", ""))

with tempfile.TemporaryDirectory() as d:
    # Takma ve sökme: iki kilit ayrı, var olan ayar korunur.
    kok = pathlib.Path(d)
    ayar = kok / ".claude" / "settings.json"
    ayar.parent.mkdir()
    eski = {"model": "x", "hooks": {"Stop": [{"hooks": [{"type": "command", "command": "benim"}]}]}}
    ayar.write_text(json.dumps(eski), encoding="utf-8")
    def komut(*a):
        return subprocess.run([sys.executable, "-B", str(BEKCI), *a], capture_output=True, text=True)
    oku = lambda: json.loads(ayar.read_text(encoding="utf-8"))
    komut("--kur", d)
    bekle("takma: yalnız bitti kilidi", set(oku()["hooks"]) == {"Stop", "UserPromptSubmit"} and len(oku()["hooks"]["Stop"]) == 2)
    bekle("takma: kopya yerinde", (kok / ".claude" / "hooks" / "bekci.py").read_bytes() == BEKCI.read_bytes())
    kayit = kok / "kayit.jsonl"
    kayit.write_text("\n".join(json.dumps(x) for x in [{"type": "user", "message": {"content": "yap"}},
        {"type": "assistant", "message": {"content": [{"type": "tool_use", "id": "t", "name": "Edit", "input": {"file_path": "a.js"}}]}}]), encoding="utf-8")
    dur = {"hook_event_name": "Stop", "transcript_path": str(kayit), "last_assistant_message": "Bitti."}
    bekle("silme kilidi takılı değilken bitti kilidi çalışır", cagir(dur, kok).get("decision") == "block")
    komut("--kur", d, "--silme")
    komut("--kur", d, "--silme")
    bekle("takma: silme eklenir, tekrar takma çoğaltmaz",
          set(oku()["hooks"]) == {"Stop", "PreToolUse", "UserPromptSubmit"} and len(oku()["hooks"]["Stop"]) == 2)
    komut("--kur", d)
    bekle("takma: silme kilidi tek komutla kapanır", set(oku()["hooks"]) == {"Stop", "UserPromptSubmit"})
    komut("--sok", d)
    bekle("sökme: eski ayar aynen kalır", oku() == eski and not (kok / ".claude" / "hooks" / "bekci.py").exists())
    ayar.write_text("{bozuk", encoding="utf-8")
    bekle("bozuk ayara dokunmaz", komut("--kur", d).returncode == 1 and ayar.read_text(encoding="utf-8") == "{bozuk")

for ad, k in [("npx jest", "npx jest sepet"), ("npx vitest", "npx --yes vitest run a.test.ts"), ("node --test", "node --test sepet.test.js")]:
    bekle(f"deneme sayılır: {ad}", bool(bekci.DENEME.search(k)))
bekle("npx başka araç deneme sayılmaz", not bekci.DENEME.search("npx prettier -w a.js"))

def anlik_senaryo(git):
    """Tur başı görüntüsü: dosyayı hangi araç değiştirirse değiştirsin görülmeli."""
    import datetime, shutil
    ad_eki = "git" if git else "gitsiz"
    d = tempfile.mkdtemp()
    kok = pathlib.Path(d)
    a_js, b_js = kok / "a.js", kok / "b.js"
    a_js.write_text("1\n"); b_js.write_text("1\n")
    if git:
        for k in (["init", "-q"], ["add", "-A"], ["-c", "user.email=a@b", "-c", "user.name=a", "commit", "-qm", "x"]):
            subprocess.run(["git", *k], cwd=d, check=True)
    def simdi():
        return datetime.datetime.now(datetime.timezone.utc).isoformat().replace("+00:00", "Z")
    def cagri(i, komut):
        return {"type": "assistant", "timestamp": simdi(), "message": {"content": [{"type": "tool_use", "id": i, "name": "Bash", "input": {"command": komut}}]}}
    def cikti(i, metin="ok"):
        return {"type": "user", "timestamp": simdi(), "message": {"content": [{"type": "tool_result", "tool_use_id": i, "content": metin}]}}
    kayit = kok / "kayit.jsonl"
    def dur(satirlar, soz="Bitti."):
        kayit.write_text("\n".join(json.dumps(x) for x in [{"type": "user", "message": {"content": "yap"}}, *satirlar]), encoding="utf-8")
        return cagir({"hook_event_name": "Stop", "session_id": d, "transcript_path": str(kayit), "last_assistant_message": soz}, kok)
    def basla():
        return cagir({"hook_event_name": "UserPromptSubmit", "session_id": d, "prompt": "yap"}, kok)

    b_js.write_text("kullanıcı turdan önce değiştirdi\n")
    bekle(f"{ad_eki}: tur başı ses çıkarmaz", basla() == {})
    bekle(f"{ad_eki}: kullanıcının önceki değişikliği ajana yazılmaz", dur([]) == {})
    sed = [cagri("s", "sed -i s/1/2/ a.js"), cikti("s")]
    a_js.write_text("2\n")
    bekle(f"{ad_eki}: komutla değişen dosyada kilit konuşur", dur(sed).get("decision") == "block")
    time.sleep(0.05)
    test = [cagri("t", "node --test"), cikti("t")]
    bekle(f"{ad_eki}: sonradan koşulan test geçirir", dur(sed + test) == {})
    time.sleep(0.05)
    a_js.write_text("3\n")
    bekle(f"{ad_eki}: testten sonra komutla değişiklik yakalanır", dur(sed + test).get("decision") == "block")
    a_js.write_text("1\n")
    bekle(f"{ad_eki}: eski haline dönen dosya değişmiş sayılmaz", dur(sed) == {})
    (kok / "yeni.py").write_text("x\n")
    bekle(f"{ad_eki}: komutla açılan yeni kod dosyası görülür", dur(sed).get("decision") == "block")
    (kok / "yeni.py").unlink()
    (kok / "not.md").write_text("x\n"); (kok / "cikti.log").write_text("x\n")
    (kok / "node_modules").mkdir(); (kok / "node_modules" / "p.js").write_text("x\n")
    if git:
        (kok / ".gitignore").write_text("node_modules/\n")
    bekle(f"{ad_eki}: belge, günlük ve paket klasörü sayılmaz", dur(sed) == {})
    b_js.unlink()
    bekle(f"{ad_eki}: komutla silinen kod dosyası görülür", dur(sed).get("decision") == "block")
    # Süre sınırı: kilitlemez, söyler.
    eski = os.environ.get("BEKCI_SURE")
    os.environ["BEKCI_SURE"] = "0"
    try:
        uyari = basla()
        c = dur(sed)
    finally:
        os.environ.pop("BEKCI_SURE")
        if eski is not None:
            os.environ["BEKCI_SURE"] = eski
    bekle(f"{ad_eki}: süre aşılırsa kilitlemeden uyarır", "decision" not in c and "KONTROL EDİLMEDİ" in c.get("systemMessage", "") and "systemMessage" in uyari)
    shutil.rmtree(d, ignore_errors=True)

anlik_senaryo(False)
anlik_senaryo(True)

print(f"{sayi - len(hata)}/{sayi} geçti" + ("".join(f"\n- {h}" for h in hata)))
sys.exit(1 if hata else 0)
