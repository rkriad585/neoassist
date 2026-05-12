package voice

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"neoassist/internal/config"
)

func TestTranscribeRunsConfiguredCommand(t *testing.T) {
	t.Setenv("GO_WANT_VOICE_HELPER_PROCESS", "1")

	audioFile := filepath.Join(t.TempDir(), "note.wav")
	if err := os.WriteFile(audioFile, []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}

	service := NewService(config.VoiceSettings{
		TranscriberCommand: os.Args[0],
		TranscriberArgs: []string{
			"-test.run=TestVoiceHelperProcess",
			"--",
			"{input}",
			"{language}",
			"{prompt}",
		},
		Language:       "en",
		Prompt:         "Summarize developer notes",
		TimeoutSeconds: 30,
	})

	transcript, err := service.Transcribe(context.Background(), Request{
		InputPath: audioFile,
		Language:  "fr",
		Prompt:    "Focus on command-line intent",
	})
	if err != nil {
		t.Fatal(err)
	}

	expected := "transcript:note.wav|fr|Focus on command-line intent"
	if strings.TrimSpace(transcript.Text) != expected {
		t.Fatalf("expected %q, got %q", expected, transcript.Text)
	}
}

func TestTranscribeRequiresCommand(t *testing.T) {
	service := NewService(config.VoiceSettings{})
	audioFile := filepath.Join(t.TempDir(), "note.wav")
	if err := os.WriteFile(audioFile, []byte("fake"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Transcribe(context.Background(), Request{InputPath: audioFile}); err == nil {
		t.Fatal("expected an error when no transcriber command is configured")
	}
}

func TestVoiceHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_VOICE_HELPER_PROCESS") != "1" {
		return
	}

	index := 0
	for i, value := range os.Args {
		if value == "--" {
			index = i + 1
			break
		}
	}
	args := os.Args[index:]
	if len(args) < 3 {
		fmt.Fprint(os.Stderr, "expected input, language, and prompt")
		os.Exit(2)
	}
	fmt.Fprintf(os.Stdout, "transcript:%s|%s|%s", filepath.Base(args[0]), args[1], args[2])
	os.Exit(0)
}
