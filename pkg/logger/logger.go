// Package logger
package logger

import (
	"io"
	"os"
	"strings"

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
	l := &logger{
		level:  "info",
		output: os.Stdout,
	}

	for _, opt := range opts {
		opt(l)
	}

	level, err := zerolog.ParseLevel(strings.ToLower(l.level))
	if err != nil || level == zerolog.NoLevel {
		level = zerolog.InfoLevel
	}

	zlog := zerolog.New(l.output).Level(level).With().Timestamp().Logger()
	l.log = &zlog

	return l
}

func (l *logger) Debug(format string, a ...any) { l.msg(zerolog.DebugLevel, format, a...) }
func (l *logger) Info(format string, a ...any)  { l.msg(zerolog.InfoLevel, format, a...) }
func (l *logger) Warn(format string, a ...any)  { l.msg(zerolog.WarnLevel, format, a...) }
func (l *logger) Error(format string, a ...any) { l.msg(zerolog.ErrorLevel, format, a...) }
func (l *logger) Fatal(format string, a ...any) { l.msg(zerolog.FatalLevel, format, a...) }

func (l *logger) msg(level zerolog.Level, format string, a ...any) {
	if len(a) == 0 {
		l.log.WithLevel(level).Msg(format)
	} else {
		l.log.WithLevel(level).Msgf(format, a...)
	}
}
