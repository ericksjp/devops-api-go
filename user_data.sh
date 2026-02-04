#!/bin/bash
set -e

# variaveis
APP_NAME="go-app"
APP_USER="appuser"
APP_DIR="/opt/app"
BIN_PATH="$APP_DIR/app"
SERVICE_FILE="/etc/systemd/system/go-app@.service"

## instala nginx e dependencias
apt update
apt install -y \
  nginx \
  ca-certificates \
  curl \
  unzip

# cria usuario do app
if ! id "$APP_USER" &>/dev/null; then
  useradd -r -s /bin/false "$APP_USER"
fi

# cria pasta do app e ajusta permissoes
mkdir -p "$APP_DIR"
chown -R "$APP_USER:$APP_USER" "$APP_DIR"

# cria serviço para rodar aplicação
cat <<EOF > "$SERVICE_FILE"
[Unit]
Description=Go API (%i)
After=network.target

[Service]
User=appuser
Group=appuser
ExecStart=/opt/app/%i/app
Restart=always
RestartSec=5
EnvironmentFile=/etc/go-app.env
ConditionPathExists=/opt/app/%i/app

[Install]
WantedBy=multi-user.target
EOF

# recarrega systemd e habilita serviços    
systemctl daemon-reload
systemctl enable $APP_NAME@blue
systemctl enable $APP_NAME@green

# configura nginx para atuar como proxy reverso, apontando para o processo no systemd
cat <<'EOF' > /etc/nginx/sites-available/app
server {
    listen 80;
    server_name _;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
EOF

# habilita configuração do nginx
ln -sf /etc/nginx/sites-available/app /etc/nginx/sites-enabled/app
rm -f /etc/nginx/sites-enabled/default

# testa configuração do nginx e habilita serviço
nginx -t
systemctl enable nginx

echo "Server bootstrap complete"
