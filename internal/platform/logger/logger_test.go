package logger

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOpenCreatesNamedJournalFile(t *testing.T) {
	startedAt := time.Date(2026, 12, 29, 9, 45, 35, 338000000, time.FixedZone("MSK", 3*3600))
	log, err := Open(false, false, startedAt)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		_ = log.Close()
		_ = os.Remove(log.Path())
	})

	want := "pandocster-log-2026-12-29T09-45-35.3380+0300.json"
	if filepath.Base(log.Path()) != want {
		t.Fatalf("file name = %q, want %q", filepath.Base(log.Path()), want)
	}
	if _, err := os.Stat(log.Path()); err != nil {
		t.Fatalf("journal file missing: %v", err)
	}
}

func TestWritesNDJSONAndDropsDebug(t *testing.T) {
	startedAt := time.Date(2026, 12, 29, 9, 45, 33, 391000000, time.FixedZone("MSK", 3*3600))
	log, err := Open(false, false, startedAt)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		_ = log.Close()
		_ = os.Remove(log.Path())
	})

	if err := log.Debug("logger", "hidden", nil); err != nil {
		t.Fatalf("Debug() error = %v", err)
	}
	if err := log.Info("bootstrap", "started", map[string]any{"step": 1}); err != nil {
		t.Fatalf("Info() error = %v", err)
	}
	if err := log.Error("bootstrap", "failed", nil); err != nil {
		t.Fatalf("Error() error = %v", err)
	}
	if err := log.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	records := readRecords(t, log.Path())
	if len(records) != 2 {
		t.Fatalf("record count = %d, want 2", len(records))
	}
	if records[0]["level"] != "INFO" || records[0]["loggerName"] != "bootstrap" {
		t.Fatalf("info record = %#v", records[0])
	}
	if _, ok := records[0]["stackTrace"]; ok {
		t.Fatalf("INFO record must not contain stackTrace")
	}
	if records[1]["level"] != "ERROR" {
		t.Fatalf("error record = %#v", records[1])
	}
	if records[1]["stackTrace"] == "" {
		t.Fatalf("ERROR record must contain stackTrace")
	}
}

func TestDebugWritesWhenEnabled(t *testing.T) {
	log, err := Open(true, false, time.Now())
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		_ = log.Close()
		_ = os.Remove(log.Path())
	})

	if err := log.Debug("logger", "visible", nil); err != nil {
		t.Fatalf("Debug() error = %v", err)
	}
	if err := log.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	records := readRecords(t, log.Path())
	if len(records) != 1 || records[0]["level"] != "DEBUG" {
		t.Fatalf("records = %#v", records)
	}
}

func TestVerboseWritesStderrLine(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("Pipe() error = %v", err)
	}
	original := os.Stderr
	os.Stderr = writer
	t.Cleanup(func() {
		os.Stderr = original
	})

	log, err := Open(false, true, time.Now())
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		_ = log.Close()
		_ = os.Remove(log.Path())
	})

	if err := log.Warn("configstore", "unknown key", nil); err != nil {
		t.Fatalf("Warn() error = %v", err)
	}
	_ = writer.Close()
	output := make([]byte, 512)
	n, _ := reader.Read(output)
	line := string(output[:n])
	if !strings.HasPrefix(line, "WARN ") || !strings.Contains(line, " unknown key") {
		t.Fatalf("verbose line = %q", line)
	}
}

func readRecords(t *testing.T, path string) []map[string]any {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("Open journal: %v", err)
	}
	defer file.Close()

	var records []map[string]any
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var record map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			t.Fatalf("json: %v", err)
		}
		records = append(records, record)
	}
	return records
}
