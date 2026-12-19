package crypto

import (
	"crypto/ed25519"
	"fmt"

	"golang.org/x/crypto/sha3"
)

// NewKeccak256 — pure Keccak-256 (до NIST), НЕ Ethereum padding
var NewKeccak256 = sha3.NewLegacyKeccak256

// ChallengeHash вычисляет Keccak256(Nonce || Timestamp || ServerID)
// Использует sha3.NewLegacyKeccak256() — pure Keccak-256 (до NIST),
// НЕ NIST SHA-3 (sha3.New256), НЕ Ethereum padding.
// Timestamp — 8 байт big-endian.
func ChallengeHash(nonce []byte, timestamp uint64, serverID string) ([]byte, error) {
	h := NewKeccak256()

	// Nonce
	_, err := h.Write(nonce)
	if err != nil {
		return nil, fmt.Errorf("write nonce: %w", err)
	}

	// Timestamp — 8 байт big-endian
	var tsBuf [8]byte
	putUint64BE(tsBuf[:], timestamp)
	_, err = h.Write(tsBuf[:])
	if err != nil {
		return nil, fmt.Errorf("write timestamp: %w", err)
	}

	// ServerID
	_, err = h.Write([]byte(serverID))
	if err != nil {
		return nil, fmt.Errorf("write server_id: %w", err)
	}

	return h.Sum(nil), nil
}

// SignChallenge подписывает challenge приватным ключом Ed25519
func SignChallenge(privKey ed25519.PrivateKey, nonce []byte, timestamp uint64, serverID string) ([]byte, error) {
	hash, err := ChallengeHash(nonce, timestamp, serverID)
	if err != nil {
		return nil, fmt.Errorf("compute challenge hash: %w", err)
	}
	return ed25519.Sign(privKey, hash), nil
}

// VerifyChallenge проверяет подпись Ed25519 над challenge
func VerifyChallenge(pubKey ed25519.PublicKey, signature []byte, nonce []byte, timestamp uint64, serverID string) (bool, error) {
	hash, err := ChallengeHash(nonce, timestamp, serverID)
	if err != nil {
		return false, fmt.Errorf("compute challenge hash: %w", err)
	}
	return ed25519.Verify(pubKey, hash, signature), nil
}

// SignData подписывает произвольные данные Ed25519
func SignData(privKey ed25519.PrivateKey, data []byte) []byte {
	return ed25519.Sign(privKey, data)
}

// VerifyData проверяет подпись Ed25519 над произвольными данными
func VerifyData(pubKey ed25519.PublicKey, signature []byte, data []byte) bool {
	return ed25519.Verify(pubKey, data, signature)
}

// putUint64BE записывает uint64 в 8 байт big-endian
func putUint64BE(buf []byte, n uint64) {
	buf[0] = byte(n >> 56)
	buf[1] = byte(n >> 48)
	buf[2] = byte(n >> 40)
	buf[3] = byte(n >> 32)
	buf[4] = byte(n >> 24)
	buf[5] = byte(n >> 16)
	buf[6] = byte(n >> 8)
	buf[7] = byte(n)
}
