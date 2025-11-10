package cli

import (
	"fmt"
	"log/slog"
	"os"
)

// Log represents the logger
type Log struct {
	verbose bool
	logger  *slog.Logger
}

// NewLog creates a new Log instance
func NewLog(verbose bool, json bool) *Log {
	var handler slog.Handler
	if json {
		handler = slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	} else {
		handler = slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})
	}
	return &Log{
		verbose: verbose,
		logger:  slog.New(handler),
	}
}

// Printf prints out formatted string into a log
func (l *Log) Printf(format string, v ...interface{}) {
	msg := fmt.Sprintf(format, v...)
	l.logger.Info(msg)
}

// Println prints out args into a log
func (l *Log) Println(args ...interface{}) {
	msg := fmt.Sprintln(args...)
	if len(msg) > 0 && msg[len(msg)-1] == '\n' {
		l.logger.Info(msg[:len(msg)-1])
	} else {
		l.logger.Info(msg)
	}
}

// Verbose shows if verbose print enabled
func (l *Log) Verbose() bool {
	return l.verbose
}

func (l *Log) fatal(args ...interface{}) {
	l.Println(args...)
	os.Exit(1)
}

func (l *Log) fatalErr(err error) {
	l.fatal("error:", err)
}
