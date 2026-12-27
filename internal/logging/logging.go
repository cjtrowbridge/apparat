// Configures structured logging and redacts sensitive fields.
// Uses package-local contracts and Go standard-library types.
package logging

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Logger struct {
	mu        *sync.Mutex
	path      string
	maxBytes  int64
	retention int
}

type LastRun struct {
	path string
}

type Event struct {
	Time        string         `json:"time"`
	Component   string         `json:"component"`
	Event       string         `json:"event"`
	DeviceID    string         `json:"device_id,omitempty"`
	ProjectID   string         `json:"project_id,omitempty"`
	JobID       string         `json:"job_id,omitempty"`
	TaskID      string         `json:"task_id,omitempty"`
	Correlation string         `json:"correlation_id,omitempty"`
	Fields      map[string]any `json:"fields,omitempty"`
}

func New(path string, maxBytes int64, retention int) Logger {
	if maxBytes <= 0 {
		maxBytes = 1 << 20
	}
	if retention <= 0 {
		retention = 3
	}
	return Logger{mu: new(sync.Mutex), path: path, maxBytes: maxBytes, retention: retention}
}

func (logger Logger) Write(event Event) error {
	if event.Time == "" {
		event.Time = time.Now().UTC().Format(time.RFC3339Nano)
	}
	event.Fields = Redact(event.Fields)
	// Copies share the rotation lock, including concurrent HTTP callbacks.
	if logger.mu != nil {
		logger.mu.Lock()
		defer logger.mu.Unlock()
	}
	{
		err := os.MkdirAll(filepath.Dir(logger.path), 0o700)
		if err != nil {
			return err
		}
	}
	{
		err := logger.rotateIfNeeded()
		if err != nil {
			return err
		}
	}
	file, err := os.OpenFile(logger.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = file.Write(append(data, '\n'))
	return err
}

func StartLastRun(path string, fields map[string]any) (LastRun, error) {
	log := LastRun{path: path}
	{
		err := os.MkdirAll(filepath.Dir(path), 0o700)
		if err != nil {
			return log, err
		}
	}
	{
		err := os.WriteFile(path, nil, 0o600)
		if err != nil {
			return log, err
		}
	}
	return log, log.Write("info", "runtime", "process_start", "created last_run.log", fields)
}

func (log LastRun) Write(level string, component string, event string, message string, fields map[string]any) error {
	if log.path == "" {
		return nil
	}
	entry := map[string]any{
		"time":      time.Now().UTC().Format(time.RFC3339Nano),
		"level":     level,
		"component": component,
		"event":     event,
		"message":   message,
		"fields":    Redact(fields),
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(log.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		_ = file.Close()
	}()
	_, err = file.Write(append(data, '\n'))
	return err
}

func (logger Logger) rotateIfNeeded() error {
	info, err := os.Stat(logger.path)
	if err != nil {
		return nil
	}
	if info.Size() < logger.maxBytes {
		return nil
	}
	for i := logger.retention - 1; i >= 1; i-- {
		old := logger.path + "." + strconvItoa(i)
		newer := logger.path + "." + strconvItoa(i+1)
		_ = os.Rename(old, newer)
	}
	return os.Rename(logger.path, logger.path+".1")
}

func strconvItoa(value int) string {
	return fmt.Sprintf("%d", value)
}
