# Command YOLO

Repository ini menyediakan `cmd/yolo` untuk menjalankan Ultralytics YOLO secara lokal. Inferensi tidak membutuhkan API key atau layanan berbayar.

## Instalasi

Install Python 3 dan package Ultralytics:

```bash
python3 -m pip install ultralytics
```

Model default akan diunduh otomatis pada pemakaian pertama. Pastikan komputer memiliki koneksi internet saat download pertama.

## Task yang tersedia

| Task | Fungsi | Model default |
| --- | --- | --- |
| `detect` | Deteksi objek dengan bounding box | `yolo11n.pt` |
| `classify` | Klasifikasi gambar | `yolo11n-cls.pt` |
| `segment` | Deteksi dan polygon area setiap objek | `yolo11n-seg.pt` |
| `pose` | Deteksi keypoint tubuh manusia | `yolo11n-pose.pt` |
| `obb` | Deteksi objek dengan bounding box berotasi | `yolo11n-obb.pt` |
| `track` | Melacak objek antar-frame video | `yolo11n.pt` |

## Contoh penggunaan

Deteksi objek pada gambar:

```bash
go run ./cmd/yolo --source ./foto.jpg
```

Flag `--image` tetap tersedia sebagai alias kompatibilitas:

```bash
go run ./cmd/yolo --image ./foto.jpg
```

Klasifikasi gambar:

```bash
go run ./cmd/yolo --task classify --source ./foto.jpg
```

Instance segmentation:

```bash
go run ./cmd/yolo --task segment --source ./foto.jpg --output ./out/segment.jpg
```

Pose estimation:

```bash
go run ./cmd/yolo --task pose --source ./orang.jpg --output ./out/pose.jpg
```

Oriented bounding box:

```bash
go run ./cmd/yolo --task obb --source ./dokumen.jpg --output ./out/obb.jpg
```

Tracking objek pada video:

```bash
go run ./cmd/yolo --task track --source ./video.mp4
```

Confidence minimum dapat diubah:

```bash
go run ./cmd/yolo --task detect --source ./foto.jpg --conf 0.5
```

Gunakan model custom yang kompatibel:

```bash
go run ./cmd/yolo --task detect --source ./foto.jpg --model ./models/custom.pt
```

Atur batas waktu download model dan inferensi:

```bash
go run ./cmd/yolo --source ./foto.jpg --timeout 20m
```

## Format output

Output berupa JSON. Untuk gambar deteksi, contoh hasilnya:

```json
{
  "task": "detect",
  "model": "yolo11n.pt",
  "source": "./foto.jpg",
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

Task `segment` menambahkan `segmentation` berupa polygon. Task `pose` menambahkan `keypoints`. Task `obb` mengembalikan empat titik bounding box berotasi. Task `track` menambahkan `track_id` dan mengembalikan hasil per frame. Task `classify` mengembalikan daftar `classifications` teratas.

## Training model custom

Training custom belum menjadi subcommand Go. Ultralytics dapat digunakan langsung untuk training dataset sendiri:

```bash
yolo train model=yolo11n.pt data=dataset.yaml epochs=100 imgsz=640
```

Setelah menghasilkan `best.pt`, gunakan model tersebut pada command ini:

```bash
go run ./cmd/yolo --task detect --source ./foto.jpg --model ./runs/detect/train/weights/best.pt
```

## Catatan penggunaan dan lisensi

Model default cocok untuk eksperimen dan objek umum. Untuk objek khusus, gunakan model custom yang dilatih dengan dataset berlabel.

Ultralytics menggunakan AGPL-3.0 untuk penggunaan gratis. Penggunaan pada proyek proprietary, aplikasi internal perusahaan, SaaS, API komersial, atau produk tertutup dapat memerlukan lisensi Enterprise. Baca ketentuan pada [halaman lisensi Ultralytics](https://www.ultralytics.com/license).
