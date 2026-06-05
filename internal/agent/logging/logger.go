package logging

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

func Open(path string) (*log.Logger, func() error, error) {
	if strings.TrimSpace(path) == "" || path == "-" {
		return log.New(os.Stderr, "[workstation-agent] ", log.LstdFlags|log.Lmicroseconds), func() error { return nil }, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, nil, err
	}
	writer, err := newRotatingFileWriter(path, logMaxBytes(), logMaxFiles())
	if err != nil {
		return nil, nil, err
	}
	multi := io.MultiWriter(os.Stderr, writer)
	return log.New(multi, "[workstation-agent] ", log.LstdFlags|log.Lmicroseconds), writer.Close, nil
}

type rotatingFileWriter struct {
	path     string
	maxBytes int64
	maxFiles int
	file     *os.File
	size     int64
	mu       sync.Mutex
}

func newRotatingFileWriter(path string, maxBytes int64, maxFiles int) (*rotatingFileWriter, error) {
	writer := &rotatingFileWriter{path: path, maxBytes: maxBytes, maxFiles: maxFiles}
	if err := writer.open(); err != nil {
		return nil, err
	}
	return writer, nil
}

func (w *rotatingFileWriter) open() error {
	file, err := os.OpenFile(w.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return err
	}
	w.file = file
	w.size = info.Size()
	return nil
}

func (w *rotatingFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.maxBytes > 0 && w.size+int64(len(p)) > w.maxBytes {
		if err := w.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *rotatingFileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	return w.file.Close()
}

func (w *rotatingFileWriter) rotate() error {
	if w.file != nil {
		if err := w.file.Close(); err != nil {
			return err
		}
		w.file = nil
	}
	if w.maxFiles <= 0 {
		_ = os.Remove(w.path)
		return w.open()
	}
	oldest := w.path + "." + strconv.Itoa(w.maxFiles)
	_ = os.Remove(oldest)
	for index := w.maxFiles - 1; index >= 1; index-- {
		from := w.path + "." + strconv.Itoa(index)
		to := w.path + "." + strconv.Itoa(index+1)
		_ = os.Rename(from, to)
	}
	_ = os.Rename(w.path, w.path+".1")
	return w.open()
}

func logMaxBytes() int64 {
	value, err := strconv.ParseInt(strings.TrimSpace(os.Getenv("WORKSTATION_AGENT_LOG_MAX_BYTES")), 10, 64)
	if err != nil || value <= 0 {
		return 10 * 1024 * 1024
	}
	return value
}

func logMaxFiles() int {
	value, err := strconv.Atoi(strings.TrimSpace(os.Getenv("WORKSTATION_AGENT_LOG_MAX_FILES")))
	if err != nil || value < 0 {
		return 5
	}
	return value
}
