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

source_path = sys.argv[1]
model_path = sys.argv[2]
task = sys.argv[3]
confidence = float(sys.argv[4])
output_path = sys.argv[5]

model = YOLO(model_path)
if task == "track":
    results = model.track(source=source_path, conf=confidence, verbose=False, stream=True)
else:
    results = model.predict(source=source_path, conf=confidence, verbose=False, stream=True)

frames = []
for frame_number, result in enumerate(results):
    frame = {"frame": frame_number, "objects": []}
    names = result.names

    if result.probs is not None:
        top5 = result.probs.top5
        top5conf = result.probs.top5conf.tolist()
        frame["classifications"] = [
            {"class_id": int(class_id), "class": names[int(class_id)], "confidence": round(float(score), 6)}
            for class_id, score in zip(top5, top5conf)
        ]

    boxes = result.boxes if result.boxes is not None else result.obb
    if boxes is not None:
        for index, box in enumerate(boxes):
            class_id = int(box.cls[0].item())
            item = {
                "class_id": class_id,
                "class": names[class_id],
                "confidence": round(float(box.conf[0].item()), 6),
            }
            if task == "obb" or result.obb is not None:
                item["box"] = [[round(float(value), 2) for value in point] for point in box.xyxyxyxy[0].tolist()]
            else:
                item["box"] = [round(float(value), 2) for value in box.xyxy[0].tolist()]
            if task == "track" and box.id is not None:
                item["track_id"] = int(box.id[0].item())
            if result.masks is not None and index < len(result.masks.xy):
                item["segmentation"] = [[round(float(value), 2) for value in point] for point in result.masks.xy[index].tolist()]
            if result.keypoints is not None and index < len(result.keypoints.data):
                item["keypoints"] = [
                    [round(float(value), 2) for value in point]
                    for point in result.keypoints.data[index].tolist()
                ]
            frame["objects"].append(item)

    if output_path and frame_number == 0:
        result.save(filename=output_path)
    frames.append(frame)

payload = {
    "task": task,
    "model": model_path,
    "source": source_path,
    "frames": frames,
}
if len(frames) == 1:
    payload["count"] = len(frames[0].get("objects", []))
    payload["objects"] = frames[0].get("objects", [])
    if "classifications" in frames[0]:
        payload["classifications"] = frames[0]["classifications"]
print(json.dumps(payload, ensure_ascii=False))
`

var allowedTasks = map[string]string{
	"detect":   "yolo11n.pt",
	"classify": "yolo11n-cls.pt",
	"segment":  "yolo11n-seg.pt",
	"pose":     "yolo11n-pose.pt",
	"obb":      "yolo11n-obb.pt",
	"track":    "yolo11n.pt",
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	fs := flag.NewFlagSet("yolo", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	imagePath := fs.String("image", "", "path gambar; alias kompatibilitas untuk --source")
	sourcePath := fs.String("source", "", "path gambar atau video yang dianalisis")
	task := fs.String("task", "detect", "task: detect, classify, segment, pose, obb, atau track")
	modelPath := fs.String("model", "", "model YOLO; default mengikuti task")
	confidence := fs.Float64("conf", 0.25, "confidence minimum, rentang 0 sampai 1")
	outputPath := fs.String("output", "", "path opsional gambar hasil anotasi; untuk source gambar")
	timeout := fs.Duration("timeout", 10*time.Minute, "batas waktu inferensi dan download model")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}
	if *sourcePath == "" {
		*sourcePath = *imagePath
	}
	if strings.TrimSpace(*sourcePath) == "" {
		return errors.New("flag --source atau --image wajib diisi")
	}
	defaultModel, ok := allowedTasks[*task]
	if !ok {
		return fmt.Errorf("task tidak dikenal %q; pilih: detect, classify, segment, pose, obb, track", *task)
	}
	if *confidence < 0 || *confidence > 1 {
		return errors.New("flag --conf harus berada pada rentang 0 sampai 1")
	}
	if _, err := os.Stat(*sourcePath); err != nil {
		return fmt.Errorf("baca source %s: %w", *sourcePath, err)
	}
	if *modelPath == "" {
		*modelPath = defaultModel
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
		*sourcePath,
		*modelPath,
		*task,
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
