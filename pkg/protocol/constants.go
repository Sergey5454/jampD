package protocol

// Версии протокола
const (
	ProtocolVersion = "1.0"
	// ProtocolV1: handshake + binary framing
	// ProtocolV2: + session cipher (future, defence-in-depth)
)

// Окна и лимиты
const (
	ChallengeWindowSec = 60  // окно валидности challenge (секунды)
	PreAuthWindowSec   = 10  // окно pre-auth состояния на сервере (секунды)
	MaxSessionsPerIP   = 4   // макс. сессий pre-auth на IP
	RotationTimeoutMin = 5   // переходный период ротации ключа (минуты)
	HeartbeatInterval  = 30  // ping каждые 30с
	HeartbeatTimeout   = 90  // таймаут pong: 90с
)

// Типы сообщений (первый байт кадра)
const (
	MsgAuthRequest     = 1
	MsgAuthResponse    = 2
	MsgChallenge       = 3
	MsgSignRequest     = 4
	MsgSignResponse    = 5
	MsgTunnelUpgrade   = 6
	MsgVersionNegotiate = 7
	MsgVersionReject   = 8
	MsgRotateKeyRequest = 9
	MsgRotateKeyResponse = 10
)

// Фрейминг
const (
	FramingHeaderSize = 2 // 2-байтовый length prefix
	MaxFrameSize      = 65535 // 2^16 - 1
	DefaultMTU        = 1500 // Wintun default MTU
)

// Фрейминг формат:
// [2 bytes big-endian length][packet data]
// Длина включает все байты после заголовка, включая первый байт типа сообщения.
// Пример: len=256 → [0x01, 0x00][packet]
