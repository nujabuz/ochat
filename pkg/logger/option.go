package logger

import "io"

type option func(l *logger)

func SetOutput(out io.Writer) option {
	return func(l *logger) { l.output = out }
}

func SetLevel(level string) option {
	return func(l *logger) { l.level = level }
}
