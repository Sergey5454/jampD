#!/bin/bash
# JampD Server — Быстрая установка на Ubuntu 24.04
# Запускать от root или с sudo

set -euo pipefail

echo "=== JampD Server Quick Installer ==="
echo ""

# Проверка root
if [ "$(id -u)" -ne 0 ]; then
    echo "ERROR: Run as root or with sudo"
    exit 1
fi

# Проверка Ubuntu
if ! grep -q "Ubuntu" /etc/os-release 2>/dev/null; then
    echo "WARNING: Not running on Ubuntu. This script is for Ubuntu 24.04."
    read -p "Continue anyway? [y/N] " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        exit 1
    fi
fi

# Поиск deb-пакета
DEB=$(ls -1t jampd-server_*.deb 2>/dev/null | head -1)
if [ -z "$DEB" ]; then
    echo "ERROR: No .deb package found"
    echo ""
    echo "Build it first:"
    echo "  1. Copy this script and jampd-server_*.deb to Ubuntu 24.04"
    echo "  2. Run: sudo bash install-jampd.sh"
    echo ""
    echo "Or build from source:"
    echo "  1. Install Go: apt-get install golang-go"
    echo "  2. Copy jampd source to Ubuntu"
    echo "  3. Run: cd debian && debuild -us -uc -b"
    exit 1
fi

echo "Found package: $DEB"
echo "Size: $(ls -lh "$DEB" | awk '{print $5}')"
echo ""

# Установка пакета
echo "Installing jampd-server..."
apt-get install -y -qq ./jampd-server_*.deb > /dev/null 2>&1 || dpkg -i ./jampd-server_*.deb
echo "  ✓ Package installed"

echo ""
echo "=== Setup Complete ==="
echo ""
echo "Server configuration: /etc/jampd/server.json"
echo "Server keys: /etc/jampd/keys.json"
echo "Logs: journalctl -u jampd-server -f"
echo ""
echo "To configure ACME (Let's Encrypt):"
echo "  sudo nano /etc/jampd/server.json"
echo "  # Set acme_domain to your domain"
echo "  sudo systemctl restart jampd-server"
echo ""
echo "To add client keys:"
echo "  echo '{\"keys\":[{\"key_id\":\"...\",\"public_key\":\"...\",\"active\":true}]}' > /etc/jampd/keys.json"
echo "  sudo systemctl restart jampd-server"
echo ""
echo "Web panel: https://<server-ip>:443"
