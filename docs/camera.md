# Modul camera

`cmd/camera` membaca source webcam atau file gambar secara lokal. Mode yang tersedia adalah barcode, QR code, OCR, deteksi wajah, dan `all`.

Deteksi wajah hanya menemukan lokasi wajah pada gambar. Modul ini tidak melakukan face recognition atau mencocokkan identitas seseorang.

## Instalasi

Install dependency Python:

```bash
python3 -m pip install opencv-python pyzbar pytesseract
```

OCR membutuhkan binary Tesseract OCR pada sistem operasi. Pada Ubuntu/Debian:

```bash
sudo apt-get install tesseract-ocr libzbar0
```

`pyzbar` digunakan untuk barcode 1D. QR code memakai detector OpenCV. Semua pemrosesan berjalan lokal tanpa API key.

## Webcam

Scan semua mode selama maksimal 30 detik atau sampai hasil ditemukan:

```bash
go run ./cmd/camera --mode all --source 0
```

Scan mode tertentu:

```bash
go run ./cmd/camera --mode barcode --source 0
go run ./cmd/camera --mode qrcode --source 0
go run ./cmd/camera --mode ocr --source 0
go run ./cmd/camera --mode face --source 0
```

Gunakan webcam kedua dengan `--source 1`. Untuk berhenti setelah satu frame:

```bash
go run ./cmd/camera --mode all --source 0 --once
```

`--headless` default aktif agar command dapat digunakan pada server tanpa GUI. Untuk membuka preview kamera, gunakan:

```bash
go run ./cmd/camera --mode all --source 0 --headless=false
```

## File gambar

```bash
go run ./cmd/camera --mode all --source ./foto.jpg
```

Simpan frame terakhir:

```bash
go run ./cmd/camera --mode qrcode --source 0 --output ./out/frame.jpg
```

Atur timeout atau jumlah frame:

```bash
go run ./cmd/camera --mode ocr --source 0 --timeout 60s
go run ./cmd/camera --mode face --source 0 --frames 10
```

## Output

Command menghasilkan JSON dengan field `barcodes`, `qrcodes`, `ocr`, `faces`, dan `notes`. Contoh:

```json
{
  "mode": "all",
  "source": "./foto.jpg",
  "frames": 1,
  "barcodes": ["8991234567890"],
  "qrcodes": ["https://example.com"],
  "ocr": ["Nomor Pesanan 123"],
  "faces": [{"x": 82, "y": 44, "width": 120, "height": 120}],
  "notes": []
}
```

Jika `pyzbar` atau `pytesseract` belum tersedia, mode terkait tetap berjalan dan memberi catatan pada `notes`. Deteksi wajah menggunakan Haar Cascade OpenCV dan tidak menyimpan data biometrik.
