package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/pink-tools/pink-core"
)

//go:embed context.md
var claudeContext string

var version = "dev"

const (
	serviceName      = "pink-tts"
	defaultLocalAddr = "localhost:7466"
	defaultSpeaker   = "baya"
	defaultSpeed     = 1.25
)

func main() {
	core.LoadEnv(serviceName)

	cfg := core.Config{
		Name:    serviceName,
		Version: version,
		Context: claudeContext,
		Usage: fmt.Sprintf(`pink-tts v%s - text to speech via pink-silero daemon

Usage:
  pink-tts tts "text" [options]     Generate speech, prints output path
  pink-tts --version                Show version
  pink-tts --help                   Show this help

TTS options:
  -o, --output <path>     Output WAV file (default: /tmp/pink-tts.wav)
  -s, --speaker <name>    Voice: baya (default), kseniya, xenia, aidar, eugene, random
  --speed <float>         Speed factor 0.5-3.0 (default: 1.25)

Environment:
  SILERO_LOCAL_ADDR       pink-silero daemon address (default: localhost:7466)

Requires pink-silero daemon running locally.
`, version),
		Commands: map[string]core.Command{
			"tts": {Desc: "Generate speech via pink-silero", Run: cmdTTS},
		},
	}
	core.HandleActions(&cfg, nil, nil)
	core.Run(cfg, nil)
}

type ttsRequest struct {
	Text    string  `json:"text"`
	Speaker string  `json:"speaker"`
	Speed   float64 `json:"speed"`
}

func siteroAddr() string {
	if v := os.Getenv("SILERO_LOCAL_ADDR"); v != "" {
		return v
	}
	return defaultLocalAddr
}

func cmdTTS(args []string) error {
	fs := flag.NewFlagSet("tts", flag.ExitOnError)

	defaultOut := filepath.Join(os.TempDir(), "pink-tts.wav")
	output := fs.String("output", defaultOut, "Output WAV file")
	fs.StringVar(output, "o", defaultOut, "Output WAV file")

	speaker := fs.String("speaker", defaultSpeaker, "Voice")
	fs.StringVar(speaker, "s", defaultSpeaker, "Voice")

	speed := fs.Float64("speed", defaultSpeed, "Speed factor 0.5-3.0")

	fs.Parse(args)

	if fs.NArg() < 1 {
		return errors.New("text argument required")
	}
	text := fs.Arg(0)

	body, err := json.Marshal(ttsRequest{Text: text, Speaker: *speaker, Speed: *speed})
	if err != nil {
		return err
	}

	url := "http://" + siteroAddr() + "/tts"
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("pink-silero unreachable at %s: %w (start with: pink-silero)", siteroAddr(), err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("pink-silero error %d: %s", resp.StatusCode, msg)
	}

	if err := os.MkdirAll(filepath.Dir(*output), 0755); err != nil {
		return err
	}
	f, err := os.Create(*output)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := io.Copy(f, resp.Body); err != nil {
		return err
	}
	fmt.Println(*output)
	return nil
}
