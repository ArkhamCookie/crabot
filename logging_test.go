package main

import (
	"bytes"
	"log"
	"testing"
)

func TestLevelFilter(t *testing.T) {
	tests := []struct {
		level string
		want  string
	}{
		{"info", "[INFO]: started\n[INFO]: third-party message\n[WARNING]: unsupported choice\n[ERROR]: failed\n"},
		{"WARNING", "[WARNING]: unsupported choice\n[ERROR]: failed\n"},
		{"Error", "[ERROR]: failed\n"},
	}
	for _, tt := range tests {
		t.Run(tt.level, func(t *testing.T) {
			level, err := parseLogLevel(tt.level)
			if err != nil {
				t.Fatal(err)
			}
			var buf bytes.Buffer
			logger := log.New(levelFilter{level, log.New(&buf, "", 0)}, "", 0)
			logger.Println("[INFO]: started")
			logger.Println("third-party message")
			logger.Println("[WARNING]: unsupported choice")
			logger.Println("[ERROR]: failed")
			if got := buf.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseLogLevelRejectsUnsupportedLevel(t *testing.T) {
	if _, err := parseLogLevel("debug"); err == nil {
		t.Fatal("expected an error for an unsupported log level")
	}
}
