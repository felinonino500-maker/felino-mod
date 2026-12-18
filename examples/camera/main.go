package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"log"
	"os"

	"gocv.io/x/gocv"
)

func main() {
	device := flag.Int("device", 0, "nomor device webcam")
	cascadePath := flag.String("cascade", "", "path Haar Cascade wajah; kosong memakai path OpenCV umum")
	imagePath := flag.String("image", "", "path gambar opsional sebagai pengganti webcam")
	outputPath := flag.String("output", "", "simpan frame terakhir ke file")
	noWindow := flag.Bool("headless", false, "jalankan tanpa window; tekan Ctrl+C untuk berhenti")
	flag.Parse()

	cascade := *cascadePath
	if cascade == "" {
		cascade = defaultCascadePath()
	}
	classifier := gocv.NewCascadeClassifier()
	defer classifier.Close()
	if !classifier.Load(cascade) {
		log.Fatalf("Haar Cascade tidak dapat dimuat: %s", cascade)
	}

	window := gocv.NewWindow("Felino Camera - tekan q untuk keluar")
	defer window.Close()
	if *noWindow {
		window.Close()
	}

	frame := gocv.NewMat()
	defer frame.Close()

	var webcam *gocv.VideoCapture
	if *imagePath == "" {
		var err error
		webcam, err = gocv.OpenVideoCapture(*device)
		if err != nil {
			log.Fatalf("buka webcam %d: %v", *device, err)
		}
		defer webcam.Close()
	} else {
		frame = gocv.IMRead(*imagePath, gocv.IMReadColor)
		if frame.Empty() {
			log.Fatalf("gambar tidak dapat dibaca: %s", *imagePath)
		}
	}

	qr := gocv.NewQRCodeDetector()
	defer qr.Close()
	seenQR := ""

	for {
		if webcam != nil {
			if ok := webcam.Read(&frame); !ok || frame.Empty() {
				continue
			}
		}

		gray := gocv.NewMat()
		gocv.CvtColor(frame, &gray, gocv.ColorBGRToGray)
		faces := classifier.DetectMultiScale(gray)
		gray.Close()
		for _, face := range faces {
			gocv.Rectangle(&frame, face, color.RGBA{R: 0, G: 220, B: 80, A: 0}, 2)
			gocv.PutText(&frame, "face", image.Pt(face.Min.X, face.Min.Y-8), gocv.FontHersheySimplex, 0.6, color.RGBA{R: 0, G: 220, B: 80, A: 0}, 2)
		}

		points := gocv.NewMat()
		straight := gocv.NewMat()
		decoded := qr.DetectAndDecode(frame, &points, &straight)
		points.Close()
		straight.Close()
		if decoded != "" && decoded != seenQR {
			seenQR = decoded
			fmt.Printf("QR code: %s\n", decoded)
		}
		if decoded != "" {
			gocv.PutText(&frame, "QR: "+decoded, image.Pt(20, 35), gocv.FontHersheySimplex, 0.65, color.RGBA{R: 30, G: 80, B: 220, A: 0}, 2)
		}

		if *outputPath != "" {
			if ok := gocv.IMWrite(*outputPath, frame); !ok {
				log.Printf("gagal menyimpan frame: %s", *outputPath)
			}
		}
		if *imagePath != "" || *noWindow {
			fmt.Printf("faces=%d qr=%t\n", len(faces), decoded != "")
			break
		}
		window.IMShow(frame)
		if window.WaitKey(1) == int('q') {
			break
		}
	}
}

func defaultCascadePath() string {
	candidates := []string{
		"/usr/share/opencv4/haarcascades/haarcascade_frontalface_default.xml",
		"/usr/share/opencv/haarcascades/haarcascade_frontalface_default.xml",
		"/opt/homebrew/opt/opencv/share/opencv4/haarcascades/haarcascade_frontalface_default.xml",
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return candidates[0]
}
