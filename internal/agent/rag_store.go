package agent

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/iglm/chase/internal/semsearch"
)

var (
	ragStoreMu    sync.Mutex
	ragStoreCache = map[string]*semsearch.LocalStore{}
)

func (a *Agent) ragStorePath() string {
	dir := a.Cerebro
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "chase-rag")
	}
	return filepath.Join(dir, "rag-store.jsonl")
}

// ragStore returns the persistent local RAG store backed by
// <Cerebro>/rag-store.jsonl (atomic 0600 writes via semsearch.LocalStore).
func (a *Agent) ragStore() *semsearch.LocalStore {
	path := a.ragStorePath()
	ragStoreMu.Lock()
	defer ragStoreMu.Unlock()
	if st, ok := ragStoreCache[path]; ok {
		return st
	}
	st, err := semsearch.LoadStore(path)
	if err != nil || st == nil {
		st = semsearch.NewLocalStore()
	}
	ragStoreCache[path] = st
	return st
}

// saveRAGStore persists the agent's LocalStore atomically to disk.
func (a *Agent) saveRAGStore() error {
	path := a.ragStorePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return a.ragStore().Save(path)
}
