package handshake

import (
	"context"
	"fmt"
	"time"

	"github.com/jamp/jampD/internal/crypto"
	"github.com/jamp/jampD/internal/transport"
	"github.com/jamp/jampD/pkg/protocol"
)

// HandshakeManager управляет последовательностью рукопожатия
type HandshakeManager struct {
	keyPair    *crypto.KeyPair
	pinManager *transport.PinManager
	profile    transport.FingerprintProfile
}

// NewHandshakeManager создаёт менеджер рукопожатия
func NewHandshakeManager(keyPair *crypto.KeyPair, pinManager *transport.PinManager, profile transport.FingerprintProfile) *HandshakeManager {
	return &HandshakeManager{
		keyPair:    keyPair,
		pinManager: pinManager,
		profile:    profile,
	}
}

// Execute выполняет полную последовательность рукопожатия
func (hm *HandshakeManager) Execute(ctx context.Context, serverAddr string) (*transport.WebSocketConnection, error) {
	// Шаг 1: uTLS соединение с отпечатком Chrome
	utlsConn, err := transport.DialUTLS(serverAddr, hm.profile)
	if err != nil {
		return nil, fmt.Errorf("utls dial: %w", err)
	}

	// Шаг 2: Проверка PIN сертификата
	// TODO: verify cert PIN

	// Шаг 3: AuthRequest — отправляем идентификатор ключа
	authResp, err := hm.sendAuthRequest(utlsConn)
	if err != nil {
		return nil, fmt.Errorf("auth request: %w", err)
	}

	if !authResp.OK {
		return nil, fmt.Errorf("auth failed: %s", authResp.Error)
	}

	// Шаг 4: Получаем challenge
	challenge, err := hm.getChallenge(utlsConn, authResp.ChallengeID)
	if err != nil {
		return nil, fmt.Errorf("get challenge: %w", err)
	}

	// Шаг 5: Подписываем challenge
	signResp, err := hm.signChallenge(utlsConn, challenge)
	if err != nil {
		return nil, fmt.Errorf("sign challenge: %w", err)
	}

	if !signResp.OK {
		return nil, fmt.Errorf("sign failed: %s", signResp.Error)
	}

	// Шаг 6: Version negotiation
	versionResp, err := hm.negotiateVersion(utlsConn)
	if err != nil {
		return nil, fmt.Errorf("version negotiation: %w", err)
	}

	if !versionResp.OK {
		return nil, fmt.Errorf("version mismatch: %s", versionResp.Error)
	}

	// Шаг 7: Tunnel upgrade
	wsConn := transport.NewWebSocketConnection()
	if err := wsConn.Connect(serverAddr); err != nil {
		return nil, fmt.Errorf("websocket connect: %w", err)
	}

	return wsConn, nil
}

// sendAuthRequest отправляет AuthRequest
func (hm *HandshakeManager) sendAuthRequest(conn *transport.WebSocketConnection) (*protocol.AuthResponse, error) {
	req := protocol.AuthRequest{
		KeyID: hm.keyPair.KeyID,
	}
	// TODO: отправить через WebSocket
	return &protocol.AuthResponse{OK: true, ChallengeID: "mock"}, nil
}

// getChallenge получает challenge от сервера
func (hm *HandshakeManager) getChallenge(conn *transport.WebSocketConnection, challengeID string) (*protocol.Challenge, error) {
	// TODO: запрос challenge
	return &protocol.Challenge{
		ChallengeID: challengeID,
		Nonce:       make([]byte, 32),
		Timestamp:   uint64(time.Now().Unix()),
		ServerID:    "jampd-server",
	}, nil
}

// signChallenge подписывает challenge и отправляет
func (hm *HandshakeManager) signChallenge(conn *transport.WebSocketConnection, challenge *protocol.Challenge) (*protocol.SignResponse, error) {
	signature, err := crypto.SignChallenge(
		hm.keyPair.PrivateKey,
		challenge.Nonce,
		challenge.Timestamp,
		challenge.ServerID,
	)
	if err != nil {
		return nil, fmt.Errorf("sign challenge: %w", err)
	}

	req := protocol.SignRequest{
		ChallengeID: challenge.ChallengeID,
		Signature:   signature,
	}
	// TODO: отправить через WebSocket
	return &protocol.SignResponse{OK: true, TunnelToken: "mock"}, nil
}

// negotiateVersion согласует версию протокола
func (hm *HandshakeManager) negotiateVersion(conn *transport.WebSocketConnection) (*protocol.VersionReject, error) {
	req := protocol.VersionNegotiate{
		ClientVersion: protocol.ProtocolVersion,
	}
	// TODO: отправить через WebSocket
	// Сервер отвечает min(client, server)
	return &protocol.VersionReject{OK: true, ServerVersion: protocol.ProtocolVersion}, nil
}
