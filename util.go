package main

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"time"
)

type FfprobeOutput struct {
	Format  Format   `json:"format"`
	Streams []Stream `json:"streams"`
}

type Format struct {
	Duration string `json:"duration"`
}

type Stream struct {
	CodecType string `json:"codec_type"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}

type VideoInfo struct {
	Width    int
	Height   int
	Duration float64
}

func getVideoInfo(input string) (VideoInfo, error) {
	videoInfo := VideoInfo{
		Width:    0,
		Height:   0,
		Duration: 0,
	}

	cmd := exec.Command("ffprobe",
		"-v", "error",
		"-show_format",
		"-show_streams",
		"-of", "json",
		input,
	)

	var output bytes.Buffer
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		return videoInfo, fmt.Errorf("run ffprobe: %w", err)
	}

	var ffprobeOutput FfprobeOutput
	if err := json.Unmarshal(output.Bytes(), &ffprobeOutput); err != nil {
		return videoInfo, fmt.Errorf("unmarshal ffprobe output: %w", err)
	}

	duration, err := strconv.ParseFloat(ffprobeOutput.Format.Duration, 64)
	if err != nil {
		return videoInfo, fmt.Errorf("parse duration from ffprobe output: %w", err)
	}
	videoInfo.Duration = duration

	for _, stream := range ffprobeOutput.Streams {
		if stream.CodecType == "video" {
			videoInfo.Width = stream.Width
			videoInfo.Height = stream.Height
			return videoInfo, nil
		}
	}

	return videoInfo, fmt.Errorf("find video stream in file")
}

func calculateWidth(originalWidth, originalHeight, height int) int {
	width := (height * originalWidth) / originalHeight
	if width%2 != 0 {
		width++
	}
	return width
}

func getVideoHash(input string) (string, error) {
	file, err := os.Open(input)
	if err != nil {
		return "", fmt.Errorf("open input for hashing: %w", err)
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("copy input for hashing: %w", err)
	}

	return hex.EncodeToString(hash.Sum(nil))[:8], nil
}

func formatTime(seconds float64) string {
	d := time.Duration(seconds * float64(time.Second))
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second
	ms := (d - s*time.Second) / time.Millisecond
	return fmt.Sprintf("%02d:%02d:%02d.%03d", h, m, s, ms)
}
