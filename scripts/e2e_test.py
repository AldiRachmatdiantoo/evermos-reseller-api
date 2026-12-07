"""Uji end-to-end seluruh endpoint Evermos Mini Project.

Cara pakai (server harus sudah jalan):
    python scripts/e2e_test.py
    python scripts/e2e_test.py --base http://localhost:8000/api/v1 --db evermos_mini

Script membuat user baru setiap dijalankan (no telp & email unik), lalu
menjadikan salah satunya admin lewat perintah mysql. Hanya butuh Python 3.
"""

import argparse
import json
import shutil
import struct
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.request
import uuid
import zlib

passed, failed = 0, 0


def check(name, cond, detail=""):
    global passed, failed
    if cond:
        passed += 1
        print(f"  PASS  {name}")
    else:
        failed += 1
        print(f"  FAIL  {name}  {detail}")


def png(size=4):
    raw = b"".join(b"\x00" + b"\xff\x00\x00" * size for _ in range(size))

    def chunk(t, x):
        return struct.pack(">I", len(x)) + t + x + struct.pack(">I", zlib.crc32(t + x) & 0xFFFFFFFF)

    ihdr = struct.pack(">IIBBBBB", size, size, 8, 2, 0, 0, 0)
    return b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", ihdr) + chunk(b"IDAT", zlib.compress(raw)) + chunk(b"IEND", b"")


class API:
    def __init__(self, base):
        self.base = base.rstrip("/")

    def call(self, method, path, token=None, json_body=None, form=None, files=None):
        url = path if path.startswith("http") else self.base + path
        headers, data = {}, None
        if token:
            headers["token"] = token
        if json_body is not None:
            data = json.dumps(json_body).encode()
            headers["Content-Type"] = "application/json"
        elif form is not None or files:
            boundary = uuid.uuid4().hex
            parts = []
            for k, v in (form or {}).items():
                parts.append(f'--{boundary}\r\nContent-Disposition: form-data; name="{k}"\r\n\r\n{v}\r\n'.encode())
            for field, name, content in files or []:
                parts.append(
                    f'--{boundary}\r\nContent-Disposition: form-data; name="{field}"; filename="{name}"\r\n'
                    f"Content-Type: application/octet-stream\r\n\r\n".encode() + content + b"\r\n"
                )
            data = b"".join(parts) + f"--{boundary}--\r\n".encode()
            headers["Content-Type"] = f"multipart/form-data; boundary={boundary}"
        req = urllib.request.Request(url, data=data, method=method, headers=headers)
        try:
            with urllib.request.urlopen(req, timeout=30) as r:
                return r.status, self._decode(r.read())
        except urllib.error.HTTPError as e:
            return e.code, self._decode(e.read())

    @staticmethod
    def _decode(b):
        try:
            return json.loads(b)
        except ValueError:
            return b


def run_sql(mysql, db, sql):
    subprocess.run([mysql, "-uroot", db, "-e", sql], check=True)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", default="http://localhost:8000/api/v1")
    ap.add_argument("--db", default="evermos_mini")
    ap.add_argument("--mysql", default=shutil.which("mysql") or "C:/laragon/bin/mysql/mysql-8.0.30-winx64/bin/mysql.exe")
    args = ap.parse_args()
    api = API(args.base)
    sfx = str(int(time.time() * 1000))[-8:]

    def user(n, prov="31", kota="3171"):
        return {
            "nama": f"Tester{n}", "kata_sandi": "rahasia123", "no_telp": f"08{n}{sfx}",
            "tanggal_Lahir": "17/08/1999", "pekerjaan": "QA", "email": f"t{n}.{sfx}@mail.com",
            "id_provinsi": prov, "id_kota": kota,
        }

    seller, buyer = user(1), user(2)

    print("== Auth")
    s, r = api.call("POST", "/auth/register", json_body=seller)
    check("register seller", s == 200 and r["data"] == "Register Succeed", r)
    s, r = api.call("POST", "/auth/register", json_body=buyer)
    check("register buyer", s == 200, r)
    s, r = api.call("POST", "/auth/register", json_body=seller)
    check("email/no telp duplikat ditolak", s == 409, r)
    s, r = api.call("POST", "/auth/register", json_body=user(3, "11", "3171"))
    check("kota di luar provinsi ditolak", s == 400, r)
    s, r = api.call("POST", "/auth/login", json_body={"no_telp": seller["no_telp"], "kata_sandi": "salah"})
    check("login sandi salah 401", s == 401, r)

    def login(u):
        s, r = api.call("POST", "/auth/login", json_body={"no_telp": u["no_telp"], "kata_sandi": u["kata_sandi"]})
        return r["data"]

    sd, bd = login(seller), login(buyer)
    ts, tb = sd["token"], bd["token"]
    check("login berisi token & nama wilayah", ts and sd["id_kota"]["name"] != "", sd.get("id_kota"))
    check("kata sandi tidak ikut di response", "kata_sandi" not in sd)

    print("== User")
    s, r = api.call("GET", "/user")
    check("GET /user tanpa token 401", s == 401)
    s, r = api.call("GET", "/user", token="token-palsu")
    check("GET /user token palsu 401", s == 401)
    s, r = api.call("GET", "/user", token=ts)
    check("GET /user profil sendiri", s == 200 and r["data"]["email"] == seller["email"], r)
    s, r = api.call("PUT", "/user", token=ts, json_body={"email": buyer["email"]})
    check("PUT /user pakai email user lain ditolak", s == 409, r)
    s, r = api.call("PUT", "/user", token=ts, json_body={"pekerjaan": "Penjual"})
    check("PUT /user update sendiri", s == 200 and r["data"]["pekerjaan"] == "Penjual", r)

    print("== Wilayah")
    s, r = api.call("GET", "/provcity/listprovincies")
    check("list provinsi", s == 200 and len(r["data"]) > 30)
    s, r = api.call("GET", "/provcity/listcities/31")
    check("list kota", s == 200 and len(r["data"]) > 0)
    s, r = api.call("GET", "/provcity/detailprovince/31")
    check("detail provinsi", s == 200 and r["data"]["id"] == "31")
    s, r = api.call("GET", "/provcity/detailcity/3171")
    check("detail kota", s == 200 and r["data"]["province_id"] == "31")

    print("== Alamat")
    s, r = api.call("POST", "/user/alamat", token=tb, json_body={
        "judul_alamat": "Rumah", "nama_penerima": "Pembeli", "no_telp": buyer["no_telp"], "detail_alamat": "Jl. Uji 1"})
    check("buat alamat", s == 200 and isinstance(r["data"], int), r)
    alamat_buyer = r["data"]
    s, r = api.call("POST", "/user/alamat", token=ts, json_body={
        "judul_alamat": "Gudang", "nama_penerima": "Penjual", "no_telp": seller["no_telp"], "detail_alamat": "Jl. Uji 2"})
    alamat_seller = r["data"]
    s, r = api.call("GET", "/user/alamat?judul_alamat=rum", token=tb)
    check("list + filter alamat", s == 200 and len(r["data"]) == 1, r)
    s, r = api.call("PUT", f"/user/alamat/{alamat_buyer}", token=tb, json_body={"detail_alamat": "Jl. Uji 10"})
    check("update alamat sendiri", s == 200 and r["data"]["detail_alamat"] == "Jl. Uji 10", r)
    for m in ("GET", "PUT", "DELETE"):
        s, r = api.call(m, f"/user/alamat/{alamat_buyer}", token=ts, json_body={"detail_alamat": "x"} if m == "PUT" else None)
        check(f"{m} alamat user lain ditolak", s == 404, r)

    print("== Toko")
    s, r = api.call("GET", "/toko/my", token=ts)
    check("toko otomatis dibuat saat register", s == 200 and r["data"]["nama_toko"] == "Toko Tester1", r)
    toko_seller = r["data"]["id"]
    s, r = api.call("GET", "/toko/my", token=tb)
    toko_buyer = r["data"]["id"]
    s, r = api.call("GET", "/toko?page=1&limit=2&nama=Tester", token=ts)
    check("list toko + pagination", s == 200 and r["data"]["limit"] == 2 and len(r["data"]["data"]) <= 2, r)
    s, r = api.call("PUT", f"/toko/{toko_seller}", token=ts, form={"nama_toko": "Toko Uji"}, files=[("photo", "a.png", png())])
    check("update toko + upload foto", s == 200 and r["data"]["url_foto"].endswith(".png"), r)
    st, _ = api.call("GET", r["data"]["url_foto"]) if s == 200 else (0, None)
    check("foto toko bisa diakses", st == 200)
    s, r = api.call("PUT", f"/toko/{toko_seller}", token=tb, form={"nama_toko": "hack"})
    check("update toko user lain ditolak", s == 403, r)
    s, r = api.call("PUT", f"/toko/{toko_seller}", token=ts, files=[("photo", "x.png", b"<?php echo 1;")])
    check("file bukan gambar ditolak", s == 400, r)

    print("== Kategori")
    s, r = api.call("POST", "/category", token=ts, json_body={"nama_category": "Uji"})
    check("non-admin tidak bisa tambah kategori", s == 403, r)
    run_sql(args.mysql, args.db, f"UPDATE user SET is_admin = 1 WHERE notelp = '{seller['no_telp']}'")
    s, r = api.call("POST", "/category", token=ts, json_body={"nama_category": f"Kategori {sfx}"})
    check("admin tambah kategori", s == 200, r)
    cat = r["data"]
    s, r = api.call("PUT", f"/category/{cat}", token=ts, json_body={"nama_category": f"Kategori Uji {sfx}"})
    check("admin update kategori", s == 200, r)
    s, r = api.call("DELETE", f"/category/{cat}", token=tb)
    check("non-admin tidak bisa hapus kategori", s == 403, r)
    s, r = api.call("GET", f"/category?search={sfx}")
    check("list kategori publik + search", s == 200 and len(r["data"]) == 1, r)
    s, r = api.call("GET", f"/category/{cat}")
    check("detail kategori", s == 200 and r["data"]["id"] == cat, r)

    print("== Produk")
    s, r = api.call("POST", "/product", token=ts, form={
        "nama_produk": f"Produk Uji {sfx}", "category_id": cat, "harga_reseller": 10000,
        "harga_konsumen": 15000, "stok": 5, "deskripsi": "barang uji"},
        files=[("photos", "a.png", png()), ("photos", "b.png", png(8))])
    check("buat produk + 2 foto", s == 200, r)
    prod = r["data"]
    s, r = api.call("POST", "/product", token=ts, form={
        "nama_produk": "X", "category_id": cat, "harga_reseller": 1, "harga_konsumen": 2})
    check("produk tanpa foto ditolak", s == 400, r)
    s, r = api.call("GET", f"/product?nama_produk={sfx}&category_id={cat}&toko_id={toko_seller}&min_harga=15000&max_harga=15000&page=1&limit=10")
    check("list produk dengan semua filter", s == 200 and len(r["data"]["data"]) == 1, r)
    s, r = api.call("GET", f"/product/{prod}")
    check("detail produk lengkap", s == 200 and len(r["data"]["photos"]) == 2 and r["data"]["toko"]["id"] == toko_seller, r)
    s, r = api.call("PUT", f"/product/{prod}", token=tb, form={"stok": 0})
    check("update produk user lain ditolak", s == 403, r)
    s, r = api.call("DELETE", f"/product/{prod}", token=tb)
    check("hapus produk user lain ditolak", s == 403, r)
    s, r = api.call("DELETE", f"/category/{cat}", token=ts)
    check("kategori yang dipakai produk tidak bisa dihapus", s == 409, r)

    print("== Transaksi")
    def trx(token, alamat, items):
        return api.call("POST", "/trx", token=token, json_body={
            "method_bayar": "COD", "alamat_kirim": alamat,
            "detail_trx": [{"product_id": p, "kuantitas": q} for p, q in items]})

    s, r = trx(tb, alamat_seller, [(prod, 1)])
    check("alamat milik orang lain ditolak", s == 400, r)
    s, r = trx(ts, alamat_seller, [(prod, 1)])
    check("beli produk sendiri ditolak", s == 400, r)
    s, r = trx(tb, alamat_buyer, [(prod, 1), (999999, 1)])
    check("item tidak valid ditolak", s == 400, r)
    s, r = api.call("GET", f"/product/{prod}")
    check("rollback: stok tidak berubah", r["data"]["stok"] == 5, r["data"]["stok"])
    s, r = trx(tb, alamat_buyer, [(prod, 1), (prod, 1)])
    check("buat transaksi", s == 200, r)
    trx_id = r["data"]
    s, r = api.call("GET", f"/product/{prod}")
    check("stok berkurang 2", r["data"]["stok"] == 3, r["data"]["stok"])

    api.call("PUT", f"/product/{prod}", token=ts, form={"nama_produk": "Nama Baru", "harga_konsumen": 99000})
    s, r = api.call("GET", f"/trx/{trx_id}", token=tb)
    d = r["data"]["detail_trx"][0] if s == 200 else {}
    check("detail transaksi pakai snapshot log_produk",
          s == 200 and d["product"]["harga_konsumen"] == 15000 and d["kuantitas"] == 2 and r["data"]["harga_total"] == 30000, r)
    s, r = api.call("GET", f"/trx/{trx_id}", token=ts)
    check("transaksi user lain tidak terlihat", s == 404, r)
    s, r = api.call("GET", "/trx?page=1&limit=10", token=tb)
    check("list transaksi milik sendiri", s == 200 and len(r["data"]["data"]) == 1, r)

    results = []
    def buy():
        results.append(trx(tb, alamat_buyer, [(prod, 1)])[0])
    threads = [threading.Thread(target=buy) for _ in range(6)]
    [t.start() for t in threads]
    [t.join() for t in threads]
    s, r = api.call("GET", f"/product/{prod}")
    check("6 pembelian paralel, stok 3: tepat 3 berhasil",
          results.count(200) == 3 and r["data"]["stok"] == 0, (results, r["data"]["stok"]))

    s, r = api.call("DELETE", f"/product/{prod}", token=ts)
    check("pemilik hapus produk", s == 200, r)
    s, r = api.call("GET", f"/trx/{trx_id}", token=tb)
    check("riwayat transaksi tetap ada setelah produk dihapus", s == 200, r)

    print(f"\nHasil: {passed} lulus, {failed} gagal")
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
