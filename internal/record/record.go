package record

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/cespare/xxhash/v2"

	"gatehoist/internal/model"
)

type Journal struct {
	mu        sync.Mutex
	dir       string
	current   *os.File
	openCount int
	seq       int64
}

func NewJournal(dir string) *Journal {
	return &Journal{dir: dir}
}

func (j *Journal) path() string {
	return filepath.Join(j.dir, "events.log")
}

func (j *Journal) openForWrite() error {
	if j.current != nil {
		return nil
	}
	f, err := os.OpenFile(j.path(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	j.current = f
	j.openCount++
	return nil
}

func (j *Journal) closeCurrent() error {
	if j.current == nil {
		return nil
	}
	err := j.current.Close()
	j.current = nil
	if err != nil {
		return err
	}
	if j.openCount > 0 {
		j.openCount--
	}
	return nil
}

func (j *Journal) Write(ev model.Event) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.openForWrite(); err != nil {
		return err
	}
	j.seq++
	ev.Seq = j.seq
	ev.At = time.Now().Unix()
	ev.Hash = xxhash.Sum64String(ev.Detail)
	line, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	if _, err := j.current.Write(append(line, '\n')); err != nil {
		return err
	}
	return j.closeCurrent()
}

func (j *Journal) HandleCount() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.openCount
}

func (j *Journal) Rotate() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.closeCurrent(); err != nil {
		return err
	}
	old := j.path()
	backup := fmt.Sprintf("%s.%d", old, time.Now().UnixNano())
	if err := os.Rename(old, backup); err != nil && !os.IsNotExist(err) {
		return err
	}
	return j.openForWrite()
}

func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.closeCurrent()
}

type Recorder struct {
	journal *Journal
	run     *RunLog
}

func NewRecorder(dir string) *Recorder {
	return &Recorder{journal: NewJournal(dir), run: NewRunLog(dir)}
}

func (r *Recorder) RecordRun(gateID, action string) error {
	if err := r.run.Append(fmt.Sprintf("%s %s", gateID, action)); err != nil {
		return fmt.Errorf("record run append: %w", err)
	}
	if err := r.run.Sync(); err != nil {
		return fmt.Errorf("record run sync: %w", err)
	}
	if err := r.run.Close(); err != nil {
		return fmt.Errorf("record run close: %w", err)
	}
	return nil
}

func (r *Recorder) WriteEvent(ev model.Event) error {
	return r.journal.Write(ev)
}

func (r *Recorder) RunHandleCount() int {
	return r.run.HandleCount()
}

func (r *Recorder) JournalHandleCount() int {
	return r.journal.HandleCount()
}

func (r *Recorder) Close() error {
	if err := r.journal.Close(); err != nil {
		return err
	}
	return r.run.Close()
}
