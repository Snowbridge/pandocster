package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

const (
	fileTimeLayout    = "2006-01-02T15-04-05.0000-0700"
	recordTimeLayout  = "2006-01-02T15:04:05.000-07:00"
	consoleTimeLayout = "2006:01:02 15:04:05.000-07:00"
)

// Logger writes one process run journal.
type Logger struct {
	debug     bool
	file      *os.File
	path      string
	handler   slog.Handler
	closeOnce sync.Once
	closeErr  error
}

// Open creates the run journal in the OS temporary directory.
func Open(debug bool, verbose bool, startedAt time.Time) (*Logger, error) {
	name := fmt.Sprintf("pandocster-log-%s.json", startedAt.Format(fileTimeLayout))
	path := filepath.Join(os.TempDir(), name)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}

	fileHandler := &ndjsonHandler{file: file, debug: debug}
	var handler slog.Handler = fileHandler
	if verbose {
		handler = slog.NewMultiHandler(fileHandler, &consoleHandler{
			writer: os.Stderr,
			debug:  debug,
		})
	}

	return &Logger{
		debug:   debug,
		file:    file,
		path:    path,
		handler: handler,
	}, nil
}

// Path returns the journal file path.
func (l *Logger) Path() string {
	return l.path
}

// Debug writes a DEBUG record when debug is enabled.
func (l *Logger) Debug(loggerName string, message string, attrs map[string]any) error {
	return l.write("DEBUG", loggerName, message, attrs, false)
}

// Info writes an INFO record.
func (l *Logger) Info(loggerName string, message string, attrs map[string]any) error {
	return l.write("INFO", loggerName, message, attrs, false)
}

// Warn writes a WARN record.
func (l *Logger) Warn(loggerName string, message string, attrs map[string]any) error {
	return l.write("WARN", loggerName, message, attrs, false)
}

// Error writes an ERROR record with a stack trace.
func (l *Logger) Error(loggerName string, message string, attrs map[string]any) error {
	return l.write("ERROR", loggerName, message, attrs, true)
}

// Close closes the journal file.
func (l *Logger) Close() error {
	l.closeOnce.Do(func() {
		l.closeErr = l.file.Close()
	})
	return l.closeErr
}

func (l *Logger) write(level string, loggerName string, message string, attrs map[string]any, withStack bool) error {
	if level == "DEBUG" && !l.debug {
		return nil
	}

	recordAttrs := []slog.Attr{
		slog.String("loggerName", loggerName),
	}
	if withStack {
		recordAttrs = append(recordAttrs, slog.String("stackTrace", captureStack()))
	}
	for key, value := range attrs {
		recordAttrs = append(recordAttrs, slog.Any(key, value))
	}

	var slogLevel slog.Level
	switch level {
	case "DEBUG":
		slogLevel = slog.LevelDebug
	case "WARN":
		slogLevel = slog.LevelWarn
	case "ERROR":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	record := slog.NewRecord(time.Now(), slogLevel, message, 0)
	record.AddAttrs(recordAttrs...)
	if !l.handler.Enabled(context.Background(), slogLevel) {
		return nil
	}
	return l.handler.Handle(context.Background(), record)
}

func captureStack() string {
	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	return string(buf[:n])
}

type ndjsonHandler struct {
	file  *os.File
	debug bool
	attrs []slog.Attr
}

func (h *ndjsonHandler) Enabled(_ context.Context, level slog.Level) bool {
	if level == slog.LevelDebug && !h.debug {
		return false
	}
	return true
}

func (h *ndjsonHandler) Handle(_ context.Context, rec slog.Record) error {
	payload := map[string]any{
		"level":      levelName(rec.Level),
		"loggerName": "",
		"timestamp":  rec.Time.Format(recordTimeLayout),
		"message":    rec.Message,
	}

	apply := func(attr slog.Attr) {
		switch attr.Key {
		case "loggerName":
			payload["loggerName"] = attr.Value.String()
		case "stackTrace":
			if rec.Level == slog.LevelError {
				payload["stackTrace"] = attr.Value.String()
			}
		default:
			payload[attr.Key] = attr.Value.Any()
		}
	}
	for _, attr := range h.attrs {
		apply(attr)
	}
	rec.Attrs(func(attr slog.Attr) bool {
		apply(attr)
		return true
	})

	line, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = h.file.Write(append(line, '\n'))
	return err
}

func (h *ndjsonHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.attrs = append(append([]slog.Attr{}, h.attrs...), attrs...)
	return &clone
}

func (h *ndjsonHandler) WithGroup(_ string) slog.Handler {
	return h
}

type consoleHandler struct {
	writer io.Writer
	debug  bool
	attrs  []slog.Attr
}

func (h *consoleHandler) Enabled(_ context.Context, level slog.Level) bool {
	if level == slog.LevelDebug && !h.debug {
		return false
	}
	return true
}

func (h *consoleHandler) Handle(_ context.Context, rec slog.Record) error {
	line := fmt.Sprintf("%s %s %s\n", levelName(rec.Level), rec.Time.Format(consoleTimeLayout), rec.Message)
	_, err := io.WriteString(h.writer, line)
	return err
}

func (h *consoleHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.attrs = append(append([]slog.Attr{}, h.attrs...), attrs...)
	return &clone
}

func (h *consoleHandler) WithGroup(_ string) slog.Handler {
	return h
}

func levelName(level slog.Level) string {
	switch {
	case level <= slog.LevelDebug:
		return "DEBUG"
	case level <= slog.LevelInfo:
		return "INFO"
	case level <= slog.LevelWarn:
		return "WARN"
	default:
		return "ERROR"
	}
}
