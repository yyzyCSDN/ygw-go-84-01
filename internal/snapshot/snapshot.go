package snapshot

import (
	"encoding/json"
	"os"
	"path/filepath"

	"gatehoist/internal/gate"
	"gatehoist/internal/model"
)

type Store struct {
	dir string
}

func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

func (s *Store) path() string {
	return filepath.Join(s.dir, "snapshot.json")
}

func (s *Store) Save(snap gate.Snapshot) error {
	data, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	return os.WriteFile(s.path(), data, 0644)
}

func (s *Store) Load() (gate.Snapshot, error) {
	data, err := os.ReadFile(s.path())
	if err != nil {
		if os.IsNotExist(err) {
			return gate.Snapshot{Gates: map[string]model.Gate{}}, nil
		}
		return gate.Snapshot{}, err
	}
	var snap gate.Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return gate.Snapshot{}, err
	}
	if snap.Gates == nil {
		snap.Gates = map[string]model.Gate{}
	}
	return snap, nil
}
