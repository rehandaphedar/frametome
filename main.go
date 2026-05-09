package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type Job struct {
	Input      string
	Output     string
	Prefix     string
	PathPrefix string
	Filename   string

	Interval float64
	Columns  int
	Rows     int

	Height  int
	Width   int
	Quality int

	Duration float64
	Hash     string
}

func main() {
	job := &Job{}

	flag.StringVar(&job.Input, "input", "video.mp4", "Input video file")
	flag.StringVar(&job.Output, "output", "tracks/thumbnails", "Output directory")
	flag.StringVar(&job.Prefix, "prefix", "sprites", "Prefix for sprite sheets")
	flag.StringVar(&job.PathPrefix, "path_prefix", "tracks/thumbnails", "Path to be prefixed before the sprite sheet in the WebVTT track")
	flag.StringVar(&job.Filename, "filename", "index.vtt", "Filename for track")

	flag.Float64Var(&job.Interval, "interval", 1.0, "Interval between thumbnails (seconds)")
	flag.IntVar(&job.Columns, "columns", 10, "Columns per sprite sheet")
	flag.IntVar(&job.Rows, "rows", 10, "Rows per sprite sheet")

	flag.IntVar(&job.Height, "height", 144, "Height of each tile (px)")
	flag.IntVar(&job.Quality, "quality", 75, "Quality for sprite sheets")

	flag.Parse()

	videoInfo, err := getVideoInfo(job.Input)
	if err != nil {
		log.Fatal(err)
	}

	job.Width = calculateWidth(videoInfo.Width, videoInfo.Height, job.Height)
	job.Duration = videoInfo.Duration
	if job.Duration < job.Interval {
		clampedInterval := job.Duration / 2
		log.Printf("interval %f > duration %f, clamping to %f", job.Interval, job.Duration, clampedInterval)
		job.Interval = clampedInterval
	}

	job.Hash, err = getVideoHash(job.Input)
	if err != nil {
		log.Fatal(err)
	}

	if err := generateSprites(job); err != nil {
		log.Fatal(err)
	}
	if err := generateTrack(job); err != nil {
		log.Fatal(err)
	}
}

func generateSprites(job *Job) error {
	vf := []string{}
	vf = append(vf, fmt.Sprintf("fps=1/%.2f", job.Interval))
	vf = append(vf, fmt.Sprintf("scale=%d:%d", job.Width, job.Height))
	vf = append(vf, fmt.Sprintf("tile=%dx%d", job.Columns, job.Rows))

	args := []string{
		"-y",
		"-skip_frame", "nokey",
		"-an", "-sn",
		"-i", job.Input,
		"-vf", strings.Join(vf, ","),
		"-c:v", "libwebp",
		"-q:v", strconv.Itoa(job.Quality),
		filepath.Join(job.Output, fmt.Sprintf("%s_%s_%%03d.webp", job.Prefix, job.Hash)),
	}

	cmd := exec.Command("ffmpeg", args...)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run ffmpeg: %w, %s", err, stderr.String())
	}
	return nil
}

func generateTrack(job *Job) error {
	tilesPerSprite := job.Columns * job.Rows
	totalSprites := int(math.Ceil(job.Duration / job.Interval))

	var content strings.Builder
	content.WriteString("WEBVTT\n\n")

	for i := range totalSprites {
		startTime := float64(i) * job.Interval
		endTime := startTime + job.Interval

		startTimeFormatted := formatTime(startTime)
		endTimeFormatted := formatTime(endTime)

		spriteIndex := (i / tilesPerSprite) + 1
		positionInSprite := i % tilesPerSprite

		spriteFilepathFormatted := filepath.Join(job.PathPrefix, fmt.Sprintf("%s_%s_%03d.webp", job.Prefix, job.Hash, spriteIndex))

		x := (positionInSprite % job.Columns) * job.Width
		y := (positionInSprite / job.Columns) * job.Height

		fmt.Fprintf(&content, "%s --> %s\n", startTimeFormatted, endTimeFormatted)
		fmt.Fprintf(&content, "%s#xywh=%d,%d,%d,%d\n\n", spriteFilepathFormatted, x, y, job.Width, job.Height)
	}

	if err := os.WriteFile(filepath.Join(job.Output, job.Filename), []byte(content.String()), 0644); err != nil {
		return fmt.Errorf("write track: %w", err)
	}

	return nil
}
