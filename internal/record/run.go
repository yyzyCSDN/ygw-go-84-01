package record

import (
	"os"
	"path/filepath"
	"sync"
	"time"
)

type RunLog struct {
	mu      sync.Mutex
	dir     string
	current *os.File
	handles int
}

func NewRunLog(dir string) *RunLog {
	return &RunLog{dir: dir}
}

func (r *RunLog) path() string {
	return filepath.Join(r.dir, "run.log")
}

func (r *RunLog) open() error {
	if r.current != nil {
		return nil
	}
	f, err := os.OpenFile(r.path(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	r.current = f
	r.handles++
	return nil
}

func (r *RunLog) close() error {
	if r.current == nil {
		return nil
	}
	err := r.current.Close()
	r.current = nil
	if err != nil {
		return err
	}
	if r.handles > 0 {
		r.handles--
	}
	return nil
}

func (r *RunLog) Append(text string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.open(); err != nil {
		return err
	}
	line := time.Now().Format("2006-01-02T15:04:05") + " " + text + "\n"
	if _, err := r.current.WriteString(line); err != nil {
		return err
	}
	return r.close()
}

func (r *RunLog) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.close()
}

func (r *RunLog) Sync() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.current == nil {
		return nil
	}
	return r.current.Sync()
}

func (r *RunLog) HandleCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.handles
}
