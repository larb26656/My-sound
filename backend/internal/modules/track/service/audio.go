package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

// audioDuration probes a local copy because formats such as MP4 require seeking.
func audioDuration(ctx context.Context, input io.Reader) (int, error) {
	f, err := os.CreateTemp("", "my-sound-audio-*")
	if err != nil {
		return 0, fmt.Errorf("create audio probe file: %w", err)
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if _, err := io.Copy(f, input); err != nil {
		_ = f.Close()
		return 0, fmt.Errorf("copy audio for probing: %w", err)
	}
	if err := f.Close(); err != nil {
		return 0, fmt.Errorf("close audio probe file: %w", err)
	}
	probeCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(probeCtx, "ffprobe", "-v", "error", "-protocol_whitelist", "file,pipe", "-select_streams", "a:0", "-show_entries", "stream=duration:format=duration", "-of", "json", f.Name())
	data, err := cmd.Output()
	if err != nil {
		if probeCtx.Err() != nil {
			return 0, fmt.Errorf("probe audio: %w", probeCtx.Err())
		}
		if _, ok := err.(*exec.ExitError); ok {
			return 0, apperr.InvalidInput.New("Could not read audio duration")
		}
		return 0, fmt.Errorf("run ffprobe: %w", err)
	}
	var result struct {
		Streams []struct {
			Duration string `json:"duration"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return 0, fmt.Errorf("parse ffprobe output: %w", err)
	}
	if len(result.Streams) == 0 {
		return 0, apperr.InvalidInput.New("File has no audio stream")
	}
	value := result.Streams[0].Duration
	if value == "" || value == "N/A" {
		value = result.Format.Duration
	}
	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 || seconds > float64(math.MaxInt32) {
		return 0, apperr.InvalidInput.New("Could not read audio duration")
	}
	return int(math.Round(seconds)), nil
}
