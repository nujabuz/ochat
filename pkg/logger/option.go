package logger

import "io"

type Option func(l *logger)

func SetOutput(out io.Writer) Option {
	return func(l *logger) { l.output = out }
}

func SetLevel(level string) Option {
	return func(l *logger) { l.level = level }
}
