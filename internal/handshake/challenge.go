package handshake

import (
	"crypto/ed25519"
	"fmt"
	"time"

	"github.com/jamp/jampD/internal/crypto"
	"github.com/jamp/jampD/pkg/protocol"
)

// ChallengeGenerator генерирует challenge для клиента
type ChallengeGenerator struct {
	serverID string
	window   time.Duration // окно валидности
}

// NewChallengeGenerator создаёт генератор challenge
func NewChallengeGenerator(serverID string) *ChallengeGenerator {
	return &ChallengeGenerator{
		serverID: serverID,
		window:   protocol.ChallengeWindowSec * time.Second,
	}
}

// Generate создает новый challenge
func (cg *ChallengeGenerator) Generate() (*protocol.Challenge, error) {
	nonce := make([]byte, 32)
	// TODO: использовать crypto/rand
	for i := range nonce {
		nonce[i] = byte(i)
	}

	ts := uint64(time.Now().Unix())

	return &protocol.Challenge{
		ChallengeID: fmt.Sprintf("%d", time.Now().UnixNano()),
		Nonce:       nonce,
		Timestamp:   ts,
		ServerID:    cg.serverID,
	}, nil
}

// Verify проверяет подпись challenge
func (cg *ChallengeGenerator) Verify(challenge *protocol.Challenge, signature []byte, pubKey ed25519.PublicKey) (bool, error) {
	// Проверяем время (окно 60 секунд)
	challengeTime := time.Unix(int64(challenge.Timestamp), 0)
	if time.Since(challengeTime) > protocol.ChallengeWindowSec*time.Second {
		return false, fmt.Errorf("challenge expired: %d seconds old", int(time.Since(challengeTime).Seconds()))
	}

	// Проверяем подпись
	return crypto.VerifyChallenge(pubKey, signature, challenge.Nonce, challenge.Timestamp, challenge.ServerID)
}

// IsExpired проверяет, истёк ли challenge
func (cg *ChallengeGenerator) IsExpired(challenge *protocol.Challenge) bool {
	challengeTime := time.Unix(int64(challenge.Timestamp), 0)
	return time.Since(challengeTime) > cg.window
}
