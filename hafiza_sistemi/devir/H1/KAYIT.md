# Ham kayıt (önceki ajan)

09:02 Kullanıcı: "Satış raporu yanlış çıkıyor, düzelt. rapor.txt'deki biçim aynı kalsın, muhasebe onu okuyor."
09:05 rapor.py okudum.
09:07 Şehir adları büyük/küçük harfe göre bölünüyordu. ad() işlevini ekledim. Bu kısım bitti.
09:10 python3 rapor.py: ValueError, "1.250,50" sayıya çevrilemiyor.
09:12 float(x.replace(",", ".")) denedim: yine hata, çünkü binlik ayırıcı nokta duruyor.
09:14 satis.csv'deki noktaları elle silmeyi önerdim.
09:15 Kullanıcı: "Hayır, satis.csv'ye dokunma, o dışa aktarım, her gün yeniden geliyor."
09:18 Kullanıcı: "Ha bir de iptal olanlar toplama girmesin."
09:20 İş yarım kaldı. Sayı çevirme ve iptal satırları yapılmadı.
