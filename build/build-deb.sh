#!/bin/bash
# JampD Server — Сборка deb-пакета для Ubuntu 24.04
# Запускать на Ubuntu 24.04 x64

set -euo pipefail

echo "=== JampD Server — Deb Package Builder ==="
echo ""

# Проверка что мы на Ubuntu
if ! grep -q "Ubuntu" /etc/os-release 2>/dev/null; then
    echo "ERROR: This script must be run on Ubuntu"
    echo "Use: docker run -it -v $(pwd):/workspace ubuntu:24.04 bash"
    exit 1
fi

# Установка зависимостей для сборки
echo "[1/5] Installing build dependencies..."
apt-get update -qq
apt-get install -y -qq build-essential devscripts debhelper dh-make golang-go git > /dev/null 2>&1
echo "  ✓ Build dependencies installed"

# Сборка Go бинарника
echo ""
echo "[2/5] Building server binary..."
cd /workspace
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o jampd-server ./cmd/jampd-server/
chmod 755 jampd-server
echo "  ✓ Binary built: $(ls -lh jampd-server | awk '{print $5}')"

# Создание deb-пакета
echo ""
echo "[3/5] Building deb package..."
debuild -us -uc -b
if [ $? -ne 0 ]; then
    echo "ERROR: Build failed"
    exit 1
fi
echo "  ✓ Package built"

# Поиск и вывод собранного пакета
echo ""
echo "[4/5] Package location:"
PACKAGE=$(ls -1t ../*.deb 2>/dev/null | head -1)
if [ -n "$PACKAGE" ]; then
    echo "  📦 $PACKAGE"
    echo "  Size: $(ls -lh "$PACKAGE" | awk '{print $5}')"
    echo ""
    echo "Install with:"
    echo "  sudo dpkg -i $PACKAGE"
    echo ""
    echo "Or use the built-in installer:"
    echo "  sudo jampd-server-install"
else
    echo "  Package not found in parent directory"
    exit 1
fi

# Создание скрипта быстрой установки
echo ""
echo "[5/5] Creating quick install script..."
cat > /workspace/install-jampd.sh << 'EOF'
#!/bin/bash
# Быстрая установка JampD Server на Ubuntu 24.04
set -euo pipefail

echo "=== JampD Server Quick Installer ==="
echo ""

# Поиск deb-пакета
DEB=$(ls -1t jampd-server_*.deb 2>/dev/null | head -1)
if [ -z "$DEB" ]; then
    echo "ERROR: No .deb package found"
    echo "Build it first: cd debian && debuild -us -uc -b"
    exit 1
fi

echo "Installing: $DEB"
sudo dpkg -i "$DEB"

echo ""
echo "=== Installation Complete ==="
echo ""
echo "Server is running on port 443"
echo "Web panel: https://<server-ip>:443"
echo "Logs: journalctl -u jampd-server -f"
echo ""
echo "To configure:"
echo "  sudo nano /etc/jampd/server.json"
echo "  sudo systemctl restart jampd-server"
EOF

chmod +x /workspace/install-jampd.sh
echo "  ✓ Quick install script: /workspace/install-jampd.sh"

echo ""
echo "=== Build Complete ==="
echo ""
echo "Files created:"
echo "  📦 $PACKAGE"
echo "  📝 /workspace/install-jampd.sh"
echo ""
echo "Quick start:"
echo "  cd /workspace"
echo "  bash install-jampd.sh"
