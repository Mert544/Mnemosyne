import sys

sys.path.insert(0, "yayin")
from hesap import odenecek

assert odenecek(50) == 50
assert odenecek(200) == 180
print("Tüm testler geçti")
