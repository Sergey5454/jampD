# JampD — Encrypted Network Tunnel

Мультиплатформенный сетевой клиент, который поднимает TUN-интерфейс и направляет весь трафик системы через зашифрованный туннель до шлюза на VPS.

## Архитектура

```
cmd/jampd/           → GUI/трей-приложение клиента
cmd/jampd-server/    → сервер (точка входа)
internal/app/        → жизненный цикл, оркестрация
internal/server/     → встроенный сервер (TLS, auth, API)
internal/tunnel/     → TUN интерфейс и маршруты
internal/transport/  → uTLS + WebSocket + бинарный фрейминг
internal/handshake/  → протокол рукопожатия (Ed25519 + Keccak256)
internal/crypto/     → криптография (Ed25519, keystore)
internal/fingerprint/ → header-level fingerprinting
internal/config/     → конфигурация и профили
internal/ui/         → трей-иконка + веб-панель
internal/diagnostics/ → тест утечек, логирование, отчёты
pkg/protocol/        → общие типы протокола
```

## Стэк

- **Язык:** Go 1.21+
- **Транспорт:** uTLS (Chrome fingerprint) + WebSocket + ALPN h2
- **Аутентификация:** Ed25519 + Keccak256 challenge/response
- **TUN:** Wintun (Windows 10/11)
- **Шифрование:** TLS-транспорт + self-signed cert + PIN verification
- **Сервер:** Ubuntu 24.04, systemd, встроенный ACME (Let's Encrypt)

## Установка

### Зависимости

```bash
# Go 1.21+
go mod download
```

### Сборка

```bash
# Клиент (Windows)
go build -o jampd.exe ./cmd/jampd/

# Сервер (Linux)
GOOS=linux GOARCH=amd64 go build -o jampd-server ./cmd/jampd-server/
```

### Установка сервера (Ubuntu 24.04)

```bash
sudo bash installer/server/install-ubuntu-24.04.sh
```

## Структура проекта

```
jampD/
├── cmd/
│   ├── jampd/              # Клиент (GUI/трей)
│   └── jampd-server/       # Сервер
├── internal/
│   ├── app/                # Оркестрация
│   ├── server/             # Встроенный сервер
│   ├── tunnel/             # TUN + маршруты
│   ├── transport/          # uTLS + WebSocket
│   ├── handshake/          # Рукопожатие
│   ├── crypto/             # Криптография
│   ├── fingerprint/        # Fingerprinting
│   ├── config/             # Конфигурация
│   ├── ui/                 # UI (трей + веб)
│   └── diagnostics/        # Диагностика
├── pkg/
│   └── protocol/           # Протокол
├── platform/               # Платформенные обёртки
├── installer/              # Установщики
├── build/                  # Скрипты сборки
└── docs/                   # Документация
```

## Лицензия

MIT

## Статус

v0.1 — alpha. Проект в активной разработке.
