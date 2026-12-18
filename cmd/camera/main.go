package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

const pythonCamera = `
import json
import os
import sys
import time

import cv2

source = sys.argv[1]
mode = sys.argv[2]
max_seconds = float(sys.argv[3])
max_frames = int(sys.argv[4])
output_path = sys.argv[5]
headless = sys.argv[6] == "true"

try:
    from pyzbar.pyzbar import decode as decode_barcodes
except Exception:
    decode_barcodes = None
try:
    import pytesseract
except Exception:
    pytesseract = None

barcode_detector = cv2.QRCodeDetector()
face_cascade = cv2.CascadeClassifier(cv2.data.haarcascades + "haarcascade_frontalface_default.xml")

if os.path.isfile(source):
    frame = cv2.imread(source)
    if frame is None:
        raise RuntimeError("file gambar tidak dapat dibaca")
    frames = [frame]
    capture = None
else:
    try:
        camera_index = int(source)
    except ValueError:
        raise RuntimeError("--source harus berupa path gambar atau nomor webcam, misalnya 0")
    capture = cv2.VideoCapture(camera_index)
    if not capture.isOpened():
        raise RuntimeError("webcam tidak dapat dibuka")
    frames = None

started = time.time()
seen = {"barcodes": [], "qrcodes": [], "ocr": [], "faces": []}
last_frame = None
frame_count = 0

def add_unique(items, value):
    if value and value not in items:
        items.append(value)

def scan(frame):
    gray = cv2.cvtColor(frame, cv2.COLOR_BGR2GRAY)
    if mode in ("barcode", "qrcode", "all"):
        if mode in ("qrcode", "all"):
            try:
                ok, decoded, points, _ = barcode_detector.detectAndDecodeMulti(frame)
                if ok:
                    for value in decoded:
                        add_unique(seen["qrcodes"], value)
            except Exception:
                value, _, _ = barcode_detector.detectAndDecode(frame)
                add_unique(seen["qrcodes"], value)
        if mode in ("barcode", "all") and decode_barcodes is not None:
            for item in decode_barcodes(frame):
                add_unique(seen["barcodes"], item.data.decode("utf-8", errors="replace"))
    if mode in ("ocr", "all"):
        if pytesseract is not None:
            text = pytesseract.image_to_string(frame).strip()
            if text:
                add_unique(seen["ocr"], text)
    if mode in ("face", "all"):
        faces = face_cascade.detectMultiScale(gray, scaleFactor=1.1, minNeighbors=5, minSize=(30, 30))
        seen["faces"] = [{"x": int(x), "y": int(y), "width": int(w), "height": int(h)} for x, y, w, h in faces]

while True:
    if frames is not None:
        frame = frames[0]
    else:
        ok, frame = capture.read()
        if not ok:
            break
    last_frame = frame
    frame_count += 1
    scan(frame)
    found = bool(seen["barcodes"] or seen["qrcodes"] or seen["ocr"] or seen["faces"])
    if output_path:
        cv2.imwrite(output_path, frame)
    if not headless:
        cv2.imshow("felino camera - tekan q untuk keluar", frame)
        if cv2.waitKey(1) & 0xFF == ord("q"):
            break
    if frames is not None or (found and max_frames <= 0) or (max_frames > 0 and frame_count >= max_frames) or time.time() - started >= max_seconds:
        break

if capture is not None:
    capture.release()
if not headless:
    cv2.destroyAllWindows()

result = {
    "mode": mode,
    "source": source,
    "frames": frame_count,
    "barcodes": seen["barcodes"],
    "qrcodes": seen["qrcodes"],
    "ocr": seen["ocr"],
    "faces": seen["faces"],
    "notes": [],
}
if decode_barcodes is None and mode in ("barcode", "all"):
    result["notes"].append("pyzbar belum tersedia; barcode 1D dilewati")
if pytesseract is None and mode in ("ocr", "all"):
    result["notes"].append("pytesseract belum tersedia; OCR dilewati")
print(json.dumps(result, ensure_ascii=False))
`

var allowedModes = map[string]bool{
	"barcode": true,
	"qrcode":  true,
	"ocr":     true,
	"face":    true,
	"all":     true,
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	fs := flag.NewFlagSet("camera", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	source := fs.String("source", "0", "path gambar atau nomor webcam, default: 0")
	mode := fs.String("mode", "all", "mode: barcode, qrcode, ocr, face, atau all")
	headless := fs.Bool("headless", true, "tidak membuka window preview; cocok untuk server")
	once := fs.Bool("once", false, "berhenti setelah satu frame atau hasil terdeteksi")
	maxSeconds := fs.Duration("timeout", 30*time.Second, "batas waktu webcam")
	maxFrames := fs.Int("frames", 0, "batas frame; 0 berarti mengikuti timeout atau hasil")
	output := fs.String("output", "", "simpan frame terakhir ke file gambar")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}
	if !allowedModes[*mode] {
		return errors.New("mode harus barcode, qrcode, ocr, face, atau all")
	}
	if *once && *maxFrames == 0 {
		*maxFrames = 1
	}
	if *output != "" {
		if dir := filepath.Dir(*output); dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return fmt.Errorf("buat folder output: %w", err)
			}
		}
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		return errors.New("python3 tidak ditemukan; install Python 3 dan dependency camera")
	}
	ctx, cancel := context.WithTimeout(context.Background(), *maxSeconds+10*time.Second)
	defer cancel()
	args := []string{
		"-c", pythonCamera, *source, *mode,
		strconv.FormatFloat(maxSeconds.Seconds(), 'f', -1, 64),
		strconv.Itoa(*maxFrames), *output, strconv.FormatBool(*headless),
	}
	cmd := exec.CommandContext(ctx, python, args...)
	cmd.Stderr = os.Stderr
	outputJSON, err := cmd.Output()
	if ctx.Err() != nil {
		return fmt.Errorf("camera timeout setelah %s", *maxSeconds)
	}
	if err != nil {
		return fmt.Errorf("jalankan camera: %w", err)
	}
	var result any
	if err := json.Unmarshal(outputJSON, &result); err != nil {
		return fmt.Errorf("parse output camera: %w", err)
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}
