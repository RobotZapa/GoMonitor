#!/bin/bash
set -e

APP_NAME="ping-monitor"
INSTALL_DIR="/opt/$APP_NAME"
SERVICE_FILE="/etc/systemd/system/$APP_NAME.service"
USER=$(whoami)  # user to run the service as
GO_FILE="main.go"
ADDITONAL_FILES=("index.html" "go.sum" "go.mod")

echo "Installing $APP_NAME..."

# 1. Ask for configuration
read -p "Enter the port for the service (default 8080): " PORT
PORT=${PORT:-8080}

read -p "The number of seconds between refreshing (default 10): " INTERVAL
INTERVAL=${INTERVAL:-10}

read -p "Enter comma-separated hosts to ping (default 8.8.8.8,1.1.1.1): " HOSTS
HOSTS=${HOSTS:-8.8.8.8,1.1.1.1}

# 2. Create install directory
sudo mkdir -p "$INSTALL_DIR"

# 3. Copy Go and frontend files
sudo cp "$GO_FILE" "$INSTALL_DIR/"
for file in "${ADDITONAL_FILES[@]}"; do
    sudo cp "$file" "$INSTALL_DIR/"
done

# 4. Build the Go binary
cd "$INSTALL_DIR"
echo "Initializing Go module..."
go mod init example.com/$APP_NAME || true
echo "Tidying modules..."
go mod tidy
echo "Building Go binary..."
go build -o "$APP_NAME" "$GO_FILE"

# 5. Create systemd service file with user-specified port and hosts
echo "Creating systemd service at $SERVICE_FILE..."
sudo tee "$SERVICE_FILE" > /dev/null <<EOL
[Unit]
Description=$APP_NAME Service
After=network.target

[Service]
Type=simple
User=$USER
WorkingDirectory=$INSTALL_DIR
ExecStart=$INSTALL_DIR/$APP_NAME -hosts="$HOSTS" -interval=$INTERVAL -port=$PORT
Restart=always
RestartSec=5
StandardOutput=append:$INSTALL_DIR/$APP_NAME.log
StandardError=append:$INSTALL_DIR/$APP_NAME.err

[Install]
WantedBy=multi-user.target
EOL

# 6. Reload systemd, enable and start service
echo "Reloading systemd..."
sudo systemctl daemon-reload
sudo systemctl enable "$APP_NAME"
sudo systemctl start "$APP_NAME"

echo "$APP_NAME installed and started successfully!"
echo "Port: $PORT"
echo "Hosts: $HOSTS"
echo "Logs: $INSTALL_DIR/$APP_NAME.log"
