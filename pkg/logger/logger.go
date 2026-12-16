// Package logger
package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

type Interface interface {
	Debug(format string, a ...any)
	Info(format string, a ...any)
	Warn(format string, a ...any)
	Error(format string, a ...any)
	Fatal(format string, a ...any)
}

type logger struct {
	log *zerolog.Logger

	level  string
	output io.Writer
}

func New(opts ...option) Interface {
	log := &logger{
		log: nil,

		level:  "info",
		output: os.Stdout,
	}

	for _, opt := range opts {
		opt(log)
	}

	var level zerolog.Level
	switch log.level {
	case "debug":
		level = zerolog.DebugLevel
	case "info":
		level = zerolog.InfoLevel
	case "warn":
		level = zerolog.WarnLevel
	case "error":
		level = zerolog.ErrorLevel
	default:
		level = zerolog.InfoLevel
	}

	zerolog.SetGlobalLevel(level)
	zerolog.TimeFieldFormat = time.RFC3339

	zlog := zerolog.New(log.output).With().Timestamp().Logger()

	return &logger{log: &zlog}
}

func (l *logger) Debug(format string, a ...any) { l.log.Debug().Msgf(format, a...) }
func (l *logger) Info(format string, a ...any)  { l.log.Info().Msgf(format, a...) }
func (l *logger) Warn(format string, a ...any)  { l.log.Warn().Msgf(format, a...) }
func (l *logger) Error(format string, a ...any) { l.log.Error().Msgf(format, a...) }
func (l *logger) Fatal(format string, a ...any) { l.log.Fatal().Msgf(format, a...) }
