# Command YOLO

Repository ini menyediakan `cmd/yolo` untuk menerka objek pada gambar secara lokal memakai Ultralytics YOLO. Inferensi tidak membutuhkan API key atau layanan berbayar.

## Prasyarat

Install Python 3 dan package Ultralytics:

```bash
python3 -m pip install ultralytics
```

Pada pemakaian pertama, Ultralytics akan mengunduh model `yolo11n.pt`. Model tersebut adalah model deteksi umum yang ringan. Pastikan komputer memiliki koneksi internet saat download pertama.

## Menjalankan

```bash
go run ./cmd/yolo --image ./foto.jpg
```

Output berupa JSON:

```json
{
  "model": "yolo11n.pt",
  "image": "./foto.jpg",
  "count": 1,
  "objects": [
    {
      "class_id": 0,
      "class": "person",
      "confidence": 0.934512,
      "box": [12.4, 20.1, 300.8, 480.2]
    }
  ]
}
```

Simpan gambar dengan bounding box:

```bash
go run ./cmd/yolo --image ./foto.jpg --output ./out/foto-detected.jpg
```

Naikkan atau turunkan confidence minimum:

```bash
go run ./cmd/yolo --image ./foto.jpg --conf 0.5
```

Gunakan model lain yang kompatibel dengan Ultralytics:

```bash
go run ./cmd/yolo --image ./foto.jpg --model ./models/custom.pt
```

Command ini menjalankan Python sebagai proses lokal dari Go. Path gambar, model, dan output dikirim sebagai argumen proses, bukan melalui shell, sehingga input tidak dieksekusi sebagai command.
