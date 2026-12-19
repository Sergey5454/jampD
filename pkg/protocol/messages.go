package protocol

// AuthRequest — клиент отправляет идентификатор ключа и запрос на challenge
type AuthRequest struct {
	KeyID string `json:"key_id"` // идентификатор ключа
}

// AuthResponse — сервер отвечает статусом и запросом challenge
type AuthResponse struct {
	OK          bool   `json:"ok"`
	ChallengeID string `json:"challenge_id,omitempty"` // ID challenge для запроса
	Error       string `json:"error,omitempty"`
}

// Challenge — сервер генерирует challenge = Keccak256(Nonce || Timestamp || ServerID)
type Challenge struct {
	ChallengeID string `json:"challenge_id"`
	Nonce       []byte `json:"nonce"`        // случайный nonce
	Timestamp   uint64 `json:"timestamp"`    // 8 байт big-endian
	ServerID    string `json:"server_id"`
}

// SignRequest — клиент подписывает challenge приватным ключом
type SignRequest struct {
	ChallengeID string `json:"challenge_id"`
	Signature   []byte `json:"signature"` // Ed25519 подпись (64 байта)
}

// SignResponse — сервер проверяет подпись
type SignResponse struct {
	OK          bool   `json:"ok"`
	TunnelToken string `json:"tunnel_token,omitempty"` // токен для апгрейда в туннель
	Error       string `json:"error,omitempty"`
}

// TunnelUpgrade — апгрейд в туннельный режим поверх WebSocket
type TunnelUpgrade struct {
	Token string `json:"token"`
}

// VersionNegotiate — клиент шлёт свою версию
type VersionNegotiate struct {
	ClientVersion string `json:"client_version"`
}

// VersionReject — сервер отвечает min() или reject
type VersionReject struct {
	OK            bool   `json:"ok"`
	ServerVersion string `json:"server_version,omitempty"`
	Error         string `json:"error,omitempty"`
}

// RotateKeyRequest — клиент запрашивает ротацию ключа
type RotateKeyRequest struct {
	NewPubKey []byte `json:"new_pub_key"` // новый публичный ключ Ed25519
}

// RotateKeyResponse — сервер подтверждает или отклоняет ротацию
type RotateKeyResponse struct {
	OK          bool   `json:"ok"`
	Transition  bool   `json:"transition"` // true = переходный период, старый ключ ещё действителен
	Error       string `json:"error,omitempty"`
}
