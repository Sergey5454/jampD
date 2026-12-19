#!/bin/bash
# JampD Server Installer for Ubuntu 24.04
# Этот скрипт настраивает систему для запуска jampd-server.
# Бинарник и конфиг создаются самим сервером при первом запуске.

set -euo pipefail

SERVER_BINARY="/usr/local/bin/jampd-server"
SERVICE_FILE="/etc/systemd/system/jampd-server.service"
CONFIG_DIR="/etc/jampd"
FAIL2BAN_JAIL="/etc/fail2ban/jail.d/jampd.conf"

echo "=== JampD Server Installer for Ubuntu 24.04 ==="

# Проверка root
if [ "$(id -u)" -ne 0 ]; then
    echo "ERROR: This script must be run as root"
    exit 1
fi

# Проверка ufw
echo "[1/8] Checking ufw..."
if ufw status 2>/dev/null | grep -q "active"; then
    echo "ERROR: ufw is active. Please disable it or open port 443 before installing."
    echo "Run: ufw disable"
    exit 1
fi

# Проверка портов 80 и 443
echo "[2/8] Checking ports 80 and 443..."
if ss -tlnp | grep -qE ':80 |:443 '; then
    echo "ERROR: Port 80 or 443 is already in use."
    echo "Run: ss -tlnp | grep -E ':80 |:443 '"
    exit 1
fi

# Установка fail2ban
echo "[3/8] Installing fail2ban..."
if ! dpkg -l fail2ban | grep -q "^ii"; then
    apt-get update -qq
    apt-get install -y -qq fail2ban
else
    echo "fail2ban already installed"
fi

# Настройка fail2ban для sshd
echo "[4/8] Configuring fail2ban for sshd..."
cat > "$FAIL2BAN_JAIL" << 'EOF'
[sshd]
enabled = true
port = 22
filter = sshd
logpath = /var/log/auth.log
maxretry = 3
bantime = 3600
findtime = 600
EOF

systemctl enable --now fail2ban
echo "fail2ban configured and enabled"

# Создание каталога конфигурации
echo "[5/8] Creating config directory $CONFIG_DIR..."
mkdir -p "$CONFIG_DIR"
chown root:root "$CONFIG_DIR"
chmod 0700 "$CONFIG_DIR"

# Создание пустого keys.json
echo "[6/8] Creating empty keys.json..."
echo '{}' > "$CONFIG_DIR/keys.json"
chmod 0600 "$CONFIG_DIR/keys.json"

# Установка бинарника
echo "[7/8] Installing server binary..."
if [ ! -f "$SERVER_BINARY" ]; then
    echo "ERROR: Server binary not found at $SERVER_BINARY"
    echo "Build it first with: go build -o $SERVER_BINARY ./cmd/jampd-server"
    exit 1
fi
chmod 755 "$SERVER_BINARY"
echo "Server binary installed"

# Создание systemd unit
echo "[8/8] Installing systemd service..."
cat > "$SERVICE_FILE" << 'EOF'
[Unit]
Description=JampD Server
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/jampd-server --config /etc/jampd/server.json
Restart=on-fail
RestartSec=5
WantedBy=multi-user.service

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now jampd-server
echo "Systemd service installed and enabled"

# Проверка активности
echo ""
echo "=== Installation Complete ==="
if systemctl is-active --quiet jampd-server; then
    echo "✓ jampd-server is running"
else
    echo "✗ jampd-server failed to start"
    echo "Check logs: journalctl -u jampd-server --no-pager | tail -20"
    exit 1
fi

echo ""
echo "Server is listening on port 443 (TLS) and 80 (ACME HTTP-01)"
echo "Config directory: $CONFIG_DIR"
echo "Logs: journalctl -u jampd-server -f"
