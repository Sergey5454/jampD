package app

import (
	"context"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/jamp/jampD/internal/crypto"
	"github.com/jamp/jampD/internal/handshake"
	"github.com/jamp/jampD/internal/tunnel"
	"github.com/jamp/jampD/internal/transport"
)

// AppState представляет состояние приложения
type AppState int

const (
	StateDisconnected AppState = iota
	StateConnecting
	StateConnected
	StateReconnecting
	StateError
)

// AppConfig конфигурация приложения
type AppConfig struct {
	ServerAddr   string
	KeyPath      string
	Fingerprint  string
	Reconnect    bool
	MaxBackoff   time.Duration
	MinBackoff   time.Duration
}

// App — главный оркестратор клиента JampD
type App struct {
	mu          sync.RWMutex
	state       AppState
	config      AppConfig
	keyPair     *crypto.KeyPair
	keystore    *crypto.Keystore
	handshake   *handshake.HandshakeManager
	tunnel      *tunnel.WintunAdapter
	routes      *tunnel.RouteManager
	killswitch  *tunnel.KillSwitch
	dnsProxy    *tunnel.DNSProxy
	wsConn      *transport.WebSocketConnection
	ctx         context.Context
	cancel      context.CancelFunc
	reconnectCh chan struct{}
}

// NewApp создает новое приложение
func NewApp(config AppConfig) (*App, error) {
	ctx, cancel := context.WithCancel(context.Background())

	a := &App{
		state:       StateDisconnected,
		config:      config,
		ctx:         ctx,
		cancel:      cancel,
		reconnectCh: make(chan struct{}, 1),
	}

	// Инициализация keystore
	var err error
	a.keystore, err = crypto.NewKeystore()
	if err != nil {
		return nil, fmt.Errorf("create keystore: %w", err)
	}

	// Загрузка ключа
	if a.keystore.Exists() {
		kp, err := a.keystore.Load()
		if err != nil {
			return nil, fmt.Errorf("load key: %w", err)
		}
		a.keyPair = kp
	}

	return a, nil
}

// Start запускает приложение
func (a *App) Start() error {
	a.setState(StateConnecting)

	// Инициализация handshake
	fp := transport.GetDefaultFingerprint()
	pinManager := transport.NewPinManager()
	a.handshake = handshake.NewHandshakeManager(a.keyPair, pinManager, fp)

	// Запуск туннеля
	tun, err := tunnel.NewWintunAdapter("JampD")
	if err != nil {
		return fmt.Errorf("create tunnel: %w", err)
	}
	a.tunnel = tun

	if err := tun.Open(); err != nil {
		return fmt.Errorf("open tunnel: %w", err)
	}

	// Настройка маршрутов
	a.routes = tunnel.NewRouteManager(tun, nil)
	if err := a.routes.SetupFullTunnel(nil); err != nil {
		return fmt.Errorf("setup routes: %w", err)
	}

	// Kill-switch
	a.killswitch = tunnel.NewKillSwitch()
	if err := a.killswitch.Enable(nil); err != nil {
		return fmt.Errorf("enable killswitch: %w", err)
	}

	// DNS proxy
	a.dnsProxy = tunnel.NewDNSProxy("")
	if err := a.dnsProxy.Start(); err != nil {
		log.Printf("DNS proxy start failed (non-critical): %v", err)
	}

	// Подключение
	if err := a.connect(); err != nil {
		log.Printf("connect failed: %v", err)
		if a.config.Reconnect {
			a.setState(StateReconnecting)
			go a.reconnectLoop()
		} else {
			a.setState(StateError)
		}
		return err
	}

	a.setState(StateConnected)
	log.Printf("App connected")
	return nil
}

// Stop останавливает приложение
func (a *App) Stop() error {
	a.cancel()

	// Останавливаем компоненты в обратном порядке
	if a.dnsProxy != nil {
		a.dnsProxy.Stop()
	}
	if a.killswitch != nil {
		a.killswitch.Disable()
	}
	if a.routes != nil {
		a.routes.TeardownFullTunnel()
	}
	if a.tunnel != nil {
		a.tunnel.Close()
	}
	if a.wsConn != nil {
		a.wsConn.Close()
	}

	a.setState(StateDisconnected)
	log.Printf("App stopped")
	return nil
}

// connect выполняет подключение к серверу
func (a *App) connect() error {
	a.setState(StateConnecting)

	wsConn, err := a.handshake.Execute(a.ctx, a.config.ServerAddr)
	if err != nil {
		return fmt.Errorf("handshake: %w", err)
	}

	a.wsConn = wsConn
	return nil
}

// reconnectLoop выполняет цикл переподключения с exponential backoff
func (a *App) reconnectLoop() {
	backoff := a.config.MinBackoff
	maxBackoff := a.config.MaxBackoff

	for {
		select {
		case <-a.ctx.Done():
			return
		case <-time.After(backoff):
			log.Printf("Reconnecting in %v...", backoff)

			if err := a.connect(); err != nil {
				log.Printf("Reconnect failed: %v", err)
				// Exponential backoff
				backoff = time.Duration(float64(backoff) * math.Pow(2, 1))
				if backoff > maxBackoff {
					backoff = maxBackoff
				}
				continue
			}

			// Успешное подключение — сбрасываем backoff
			backoff = a.config.MinBackoff
			a.setState(StateConnected)
			log.Printf("Reconnected successfully")
			return
		}
	}
}

// setState устанавливает состояние приложения
func (a *App) setState(state AppState) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.state = state
}

// GetState возвращает текущее состояние
func (a *App) GetState() AppState {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.state
}

// IsConnected возвращает true, если подключено
func (a *App) IsConnected() bool {
	return a.GetState() == StateConnected
}

// TriggerReconnect запускает переподключение
func (a *App) TriggerReconnect() {
	select {
	case a.reconnectCh <- struct{}{}:
	default:
	}
}
