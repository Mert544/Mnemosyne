from PIL import Image, ImageDraw, ImageFont

resim = Image.new("RGB", (320, 180), "black")
ciz = ImageDraw.Draw(resim)
yazi_tipi = ImageFont.load_default(size=16)

# ust uyari
ciz.rectangle((10, 10, 310, 60), outline="yellow", width=2)
ciz.text((20, 25), "UYARI: Kuzey siperine zombiler yaklasiyor, takimi geri cek", fill="white", font=yazi_tipi)

# alt uyari
ciz.rectangle((10, 70, 310, 120), outline="red", width=2)
ciz.text((20, 85), "DIKKAT: Guney kapisinda cit kirildi, nobetci gonder", fill="white", font=yazi_tipi)

ciz.text((20, 140), "Dalga 7  |  Asker 19", fill="gray", font=yazi_tipi)
resim.save("uyari.png")
