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
	"strings"
	"time"
)

const pythonDetector = `
import json
import sys

from ultralytics import YOLO

image_path = sys.argv[1]
model_path = sys.argv[2]
confidence = float(sys.argv[3])
output_path = sys.argv[4]

model = YOLO(model_path)
results = model.predict(source=image_path, conf=confidence, verbose=False)
result = results[0]
objects = []

if result.boxes is not None:
    names = result.names
    for box in result.boxes:
        class_id = int(box.cls[0].item())
        objects.append({
            "class_id": class_id,
            "class": names[class_id],
            "confidence": round(float(box.conf[0].item()), 6),
            "box": [round(float(value), 2) for value in box.xyxy[0].tolist()],
        })

if output_path:
    result.save(filename=output_path)

print(json.dumps({
    "model": model_path,
    "image": image_path,
    "count": len(objects),
    "objects": objects,
}, ensure_ascii=False))
`

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	fs := flag.NewFlagSet("yolo", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	imagePath := fs.String("image", "", "path gambar yang akan dianalisis")
	modelPath := fs.String("model", "yolo11n.pt", "model YOLO, default: yolo11n.pt")
	confidence := fs.Float64("conf", 0.25, "confidence minimum, rentang 0 sampai 1")
	outputPath := fs.String("output", "", "path opsional untuk menyimpan gambar beranotasi")
	timeout := fs.Duration("timeout", 10*time.Minute, "batas waktu inferensi dan download model")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}
	if strings.TrimSpace(*imagePath) == "" {
		return errors.New("flag --image wajib diisi")
	}
	if *confidence < 0 || *confidence > 1 {
		return errors.New("flag --conf harus berada pada rentang 0 sampai 1")
	}
	if _, err := os.Stat(*imagePath); err != nil {
		return fmt.Errorf("baca gambar %s: %w", *imagePath, err)
	}
	if *outputPath != "" {
		if dir := filepath.Dir(*outputPath); dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return fmt.Errorf("buat folder output: %w", err)
			}
		}
	}

	python, err := exec.LookPath("python3")
	if err != nil {
		return errors.New("python3 tidak ditemukan; install Python 3 dan package ultralytics terlebih dahulu")
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	args := []string{
		"-c", pythonDetector,
		*imagePath,
		*modelPath,
		strconv.FormatFloat(*confidence, 'f', -1, 64),
		*outputPath,
	}
	cmd := exec.CommandContext(ctx, python, args...)
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return fmt.Errorf("inferensi YOLO timeout setelah %s", *timeout)
	}
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
			return fmt.Errorf("YOLO gagal: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return fmt.Errorf("jalankan YOLO: %w", err)
	}

	var result any
	if err := json.Unmarshal(output, &result); err != nil {
		return fmt.Errorf("parse output YOLO: %w", err)
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}
