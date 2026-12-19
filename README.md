# JampD — Encrypted Network Tunnel

**A multipatform network client that creates a TUN interface and routes all system traffic through an encrypted tunnel to a VPS gateway.**

---

## English

### Overview

JampD is a network client that establishes a fully encrypted tunnel from your machine to a VPS server. It bypasses DPI (Deep Packet Inspection) by masquerading as regular browser HTTPS traffic using uTLS with real Chrome fingerprints.

**Key features:**
- **DPI evasion** — uTLS with Chrome fingerprint, WebSocket transport, ALPN h2
- **Full-tunnel routing** — all traffic (including DNS) goes through the encrypted tunnel
- **Ed25519 authentication** — challenge/response with Keccak256, no passwords
- **Self-signed or ACME certificates** — Let's Encrypt support for domain-based setups
- **Kill-switch** — blocks all traffic when the tunnel drops (routing-based)
- **Geo-spoofing** — header-level timezone, language, and browser fingerprint
- **Web control panel** — local web UI for status, diagnostics, and settings
- **Cross-platform architecture** — Windows 10/11 first, Linux/macOS ports planned

### Architecture

```
Client (Windows 10/11)                Server (Ubuntu 24.04)
┌─────────────────────┐               ┌──────────────────────┐
│  uTLS + WebSocket   │──TLS 443──→  │  Embedded HTTPS      │
│  Chrome fingerprint │  :443        │  /auth /challenge     │
│                     │              │  /sign /tunnel        │
│  TUN (Wintun)       │←──tunnel──   │  ACME (Let's Encrypt)│
│  Full-tunnel routes │  encrypted   │  Ed25519 auth         │
│  Kill-switch        │              │  Geo profile          │
│  DNS proxy          │              │  Backup/restore       │
└─────────────────────┘               └──────────────────────┘
```

### Quick Start

```bash
# 1. Install Go 1.21+
winget install GoLang.Go

# 2. Clone and build
git clone https://github.com/your-org/jampd.git
cd jampd
go build -o jampd-server.exe ./cmd/jampd-server/
go build -o jampd.exe ./cmd/jampd/

# 3. Start server
./jampd-server.exe --config server.json

# 4. Start client (on Windows, as Administrator)
./jampd.exe
```

### Server Setup (Ubuntu 24.04)

```bash
# Install server (requires root)
sudo bash installer/server/install-ubuntu-24.04.sh

# The script will:
# - Check ports 80/443 are free
# - Install fail2ban (sshd only)
# - Create /etc/jampd directory
# - Install systemd service
# - Verify the server is running
```

### Configuration

**server.json** (server configuration):
```json
{
  "listen_addr": ":443",
  "server_id": "my-server",
  "acme_domain": "vpn.example.com",
  "config_path": "/etc/jampd/server.json"
}
```

**keys.json** (client keys):
```json
{
  "keys": [
    {
      "key_id": "abc123...",
      "public_key": "base64-encoded-public-key",
      "active": true
    }
  ]
}
```

### Ports

| Port | Protocol | Purpose |
|------|----------|---------|
| 443 | TLS + WebSocket | Encrypted tunnel + web panel |
| 80 | HTTP | ACME HTTP-01 challenge (optional) |

### Security

- **Transport encryption:** TLS 1.3 (uTLS with Chrome fingerprint)
- **Authentication:** Ed25519 challenge/response (Keccak256)
- **Key storage:** File-based keystore (0600 permissions)
- **Certificate:** Self-signed (default) or Let's Encrypt via ACME
- **Kill-switch:** Blocks traffic on tunnel disconnect (routing-based)

### Building

```bash
# Client (Windows)
go build -o jampd.exe ./cmd/jampd/

# Server (Linux)
GOOS=linux GOARCH=amd64 go build -o jampd-server ./cmd/jampd-server/

# All packages
go build ./...
```

### Ubuntu 24.04 DEB Package

Build and install as a native Debian package with automatic setup:

```bash
# Build on Ubuntu 24.04
cd debian
debuild -us -uc -b

# Install
cd ..
sudo bash install-jampd.sh
```

The deb package includes:
- `jampd-server` binary in `/usr/local/bin/`
- systemd service (auto-starts on boot)
- fail2ban configuration for sshd
- Configuration directory `/etc/jampd/` with secure permissions
- Post-install script that sets up everything automatically

**Dependencies:** fail2ban (auto-installed)

### Project Structure

```
jampD/
├── cmd/
│   ├── jampd/              # Client (GUI/tray)
│   └── jampd-server/       # Server
├── internal/
│   ├── app/                # Orchestration + reconnection
│   ├── server/             # HTTPS server + auth + ACME
│   ├── tunnel/             # TUN + routes + kill-switch
│   ├── transport/          # uTLS + WebSocket + framing
│   ├── handshake/          # Challenge/response protocol
│   ├── crypto/             # Ed25519 + keystore
│   ├── fingerprint/        # Header-level geo-spoofing
│   ├── config/             # Configuration management
│   ├── ui/                 # System tray + web panel
│   └── diagnostics/        # Leak tests + logging
├── pkg/protocol/           # Wire protocol types
├── installer/              # Ubuntu 24.04 installer
├── build/                  # Windows build scripts
└── docs/                   # Documentation
```

### License

MIT

---

## Русский

### Описание

JampD — сетевой клиент, который создаёт зашифрованный туннель от вашего компьютера до сервера на VPS. Обходит DPI (Deep Packet Inspection), маскируясь под обычный браузерный HTTPS-трафик с помощью uTLS с отпечатком Chrome.

**Ключевые возможности:**
- **Обход DPI** — uTLS с отпечатком Chrome, WebSocket-транспорт, ALPN h2
- **Полный туннель** — весь трафик (включая DNS) идёт через зашифрованный туннель
- **Аутентификация Ed25519** — challenge/response с Keccak256, без паролей
- **Сертификаты** — самоподписанные (по умолчанию) или Let's Encrypt через ACME
- **Kill-switch** — блокирует весь трафик при разрыве туннеля (на уровне маршрутов)
- **Подмена геолокации** — часовой пояс, язык и браузерный отпечаток на уровне заголовков
- **Веб-панель** — локальная веб-морда для статуса, диагностики и настроек
- **Кроссплатформенная архитектура** — Windows 10/11, порты на Linux/macOS в планах

### Архитектура

```
Клиент (Windows 10/11)                Сервер (Ubuntu 24.04)
┌─────────────────────┐               ┌──────────────────────┐
│  uTLS + WebSocket   │──TLS 443──→  │  Встроенный HTTPS    │
│  Отпечаток Chrome   │  :443        │  /auth /challenge     │
│                     │              │  /sign /tunnel        │
│  TUN (Wintun)       │←──туннель──  │  ACME (Let's Encrypt)│
│  Полный туннель     │  зашифрованный│  Ed25519 аутентиф.  │
│  Kill-switch        │              │  Профиль гео          │
│  DNS-прокси         │              │  Бэкап/восстановление │
└─────────────────────┘               └──────────────────────┘
```

### Быстрый старт

```bash
# 1. Установить Go 1.21+
winget install GoLang.Go

# 2. Собрать и запустить
git clone https://github.com/your-org/jampd.git
cd jampd
go build -o jampd-server.exe ./cmd/jampd-server/
go build -o jampd.exe ./cmd/jampd/

# 3. Запустить сервер
./jampd-server.exe --config server.json

# 4. Запустить клиент (в Windows — от администратора)
./jampd.exe
```

### Установка сервера (Ubuntu 24.04)

```bash
# Установка сервера (требует root)
sudo bash installer/server/install-ubuntu-24.04.sh

# Скрипт выполнит:
# - Проверит, что порты 80/443 свободны
# - Установит fail2ban (только sshd)
# - Создаст директорию /etc/jampd
# - Установит systemd-сервис
# - Проверит, что сервер запущен
```

### Конфигурация

**server.json** (конфигурация сервера):
```json
{
  "listen_addr": ":443",
  "server_id": "my-server",
  "acme_domain": "vpn.example.com",
  "config_path": "/etc/jampd/server.json"
}
```

**keys.json** (клиентские ключи):
```json
{
  "keys": [
    {
      "key_id": "abc123...",
      "public_key": "base64-открытый-ключ",
      "active": true
    }
  ]
}
```

### Порты

| Порт | Протокол | Назначение |
|------|----------|------------|
| 443 | TLS + WebSocket | Зашифрованный туннель + веб-панель |
| 80 | HTTP | ACME HTTP-01 challenge (опционально) |

### Безопасность

- **Шифрование транспорта:** TLS 1.3 (uTLS с отпечатком Chrome)
- **Аутентификация:** Ed25519 challenge/response (Keccak256)
- **Хранение ключей:** Файловое хранилище (права 0600)
- **Сертификат:** Самоподписанный (по умолчанию) или Let's Encrypt через ACME
- **Kill-switch:** Блокирует трафик при разрыве туннеля (на уровне маршрутов)

### Сборка

```bash
# Клиент (Windows)
go build -o jampd.exe ./cmd/jampd/

# Сервер (Linux)
GOOS=linux GOARCH=amd64 go build -o jampd-server ./cmd/jampd-server/

# Все пакеты
go build ./...
```

### Структура проекта

```
jampD/
├── cmd/
│   ├── jampd/              # Клиент (GUI/трей)
│   └── jampd-server/       # Сервер
├── internal/
│   ├── app/                # Оркестрация + переподключение
│   ├── server/             # HTTPS-сервер + auth + ACME
│   ├── tunnel/             # TUN + маршруты + kill-switch
│   ├── transport/          # uTLS + WebSocket + фрейминг
│   ├── handshake/          # Протокол challenge/response
│   ├── crypto/             # Ed25519 + хранилище ключей
│   ├── fingerprint/        # Подмена гео на уровне заголовков
│   ├── config/             # Управление конфигурацией
│   ├── ui/                 # Системный трей + веб-панель
│   └── diagnostics/        # Тесты утечек + логирование
├── pkg/protocol/           # Типы wire-протокола
├── installer/              # Установщик Ubuntu 24.04
├── build/                  # Скрипты сборки Windows
└── docs/                   # Документация
```

### Лицензия

MIT
