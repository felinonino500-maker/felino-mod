# Contoh aplikasi camera GoCV

Contoh ini menggunakan GoCV untuk membuka webcam, menampilkan preview, mendeteksi wajah dengan Haar Cascade, dan membaca QR code. Contoh berjalan sebagai nested Go module karena GoCV membutuhkan OpenCV native dan CGO.

## Prasyarat Linux

Install OpenCV, pkg-config, dan data Haar Cascade:

```bash
sudo apt-get update
sudo apt-get install -y libopencv-dev opencv-data pkg-config
```

GoCV `v0.43.0` mendukung OpenCV 4.x. Pastikan compiler C/C++ dan CGO tersedia:

```bash
gcc --version
g++ --version
go env CGO_ENABLED
```

## Menjalankan dari repository root

Masuk ke folder contoh:

```bash
cd examples/camera
go run .
```

Tekan `q` pada window preview untuk keluar.

Gunakan webcam lain:

```bash
go run . --device 1
```

Gunakan file gambar dan simpan hasil anotasi:

```bash
go run . --image ./foto.jpg --output ./out/foto.jpg
```

Jalankan tanpa window, cocok untuk mengambil satu frame dari webcam:

```bash
go run . --headless --output ./out/frame.jpg
```

Jika Haar Cascade berada di lokasi lain:

```bash
go run . --cascade /path/to/haarcascade_frontalface_default.xml
```

## Catatan

- Preview webcam menggunakan `gocv.OpenVideoCapture` dan `gocv.NewWindow`.
- QR code dibaca dengan OpenCV `QRCodeDetector`.
- Wajah hanya dideteksi lokasinya. Contoh ini tidak melakukan pengenalan identitas.
- OCR belum dimasukkan ke contoh GoCV ini karena memerlukan engine terpisah seperti Tesseract. Tambahkan `gosseract` jika OCR diperlukan.
- Jika OpenCV tidak terdeteksi oleh `pkg-config`, atur `PKG_CONFIG_PATH` sesuai lokasi file `opencv4.pc`.
- Folder ini tidak dijalankan oleh `go test ./...` dari module root karena merupakan nested module dengan dependency native sendiri.
