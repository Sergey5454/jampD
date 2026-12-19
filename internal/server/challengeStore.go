package server

import (
	"sync"
	"time"

	"github.com/jamp/jampD/pkg/protocol"
)

// ChallengeStore хранит active challenge
type ChallengeStore struct {
	mu         sync.RWMutex
	challenges map[string]*ChallengeEntry
}

type ChallengeEntry struct {
	nonce     []byte
	timestamp uint64
	keyID     string
	pubKey    []byte
	createdAt time.Time
}

// NewChallengeStore создает store
func NewChallengeStore() *ChallengeStore {
	return &ChallengeStore{
		challenges: make(map[string]*ChallengeEntry),
	}
}

// Set добавляет challenge
func (cs *ChallengeStore) Set(id string, entry *ChallengeEntry) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.challenges[id] = entry
}

// Get получает challenge
func (cs *ChallengeStore) Get(id string) *ChallengeEntry {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return cs.challenges[id]
}

// Delete удаляет challenge
func (cs *ChallengeStore) Delete(id string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	delete(cs.challenges, id)
}

// Cleanup удаляет истёкшие challenges
func (cs *ChallengeStore) Cleanup() {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	now := time.Now()
	for id, entry := range cs.challenges {
		if now.Sub(entry.createdAt) > protocol.ChallengeWindowSec*time.Second {
			delete(cs.challenges, id)
		}
	}
}
