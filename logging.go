package main

import (
	"bytes"
	"errors"
	"log"
	"strings"
)

type logLevel int

const (
	levelInfo logLevel = iota
	levelWarning
	levelError
)

var logPrefixes = [...]string{"[INFO]: ", "[WARNING]: ", "[ERROR]: "}

func parseLogLevel(value string) (logLevel, error) {
	switch strings.ToUpper(value) {
	case "INFO":
		return levelInfo, nil
	case "WARNING":
		return levelWarning, nil
	case "ERROR":
		return levelError, nil
	default:
		return levelInfo, errors.New("expected INFO, WARNING, or ERROR")
	}
}

// levelFilter filters standard log output, including calls from the bot's submodules.
// The sink applies timestamps after filtering so they do not interfere with the prefix.
type levelFilter struct {
	minimum logLevel
	sink    *log.Logger
}

func (f levelFilter) Write(p []byte) (int, error) {
	for level, prefix := range logPrefixes {
		if bytes.HasPrefix(p, []byte(prefix)) {
			if logLevel(level) < f.minimum {
				return len(p), nil
			}
			return len(p), f.sink.Output(2, string(p))
		}
	}

	// Treat standard log messages without a severity prefix as informational.
	if f.minimum > levelInfo {
		return len(p), nil
	}
	return len(p), f.sink.Output(2, logPrefixes[levelInfo]+string(p))
}

func configureLogging(level logLevel) {
	sink := log.New(log.Writer(), log.Prefix(), log.Flags())
	log.SetFlags(0)
	log.SetPrefix("")
	log.SetOutput(levelFilter{minimum: level, sink: sink})
}
