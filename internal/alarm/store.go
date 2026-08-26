package alarm

import "sync"

type Store interface {
	Save(gateID, kind string, active bool) error
	Load(gateID, kind string) (bool, error)
}

type memoryStore struct {
	mu    sync.Mutex
	state map[string]bool
}

func newMemoryStore() *memoryStore {
	return &memoryStore{state: make(map[string]bool)}
}

func storeKey(gateID, kind string) string {
	return gateID + "\x00" + kind
}

func (m *memoryStore) Save(gateID, kind string, active bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state[storeKey(gateID, kind)] = active
	return nil
}

func (m *memoryStore) Load(gateID, kind string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state[storeKey(gateID, kind)], nil
}
