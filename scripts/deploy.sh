#!/bin/bash
set -e

echo "--- deploy Blue/Green ---"

# 1. detectar ambiente atual do servidor
echo "Procurar ambiente ativo..."
ACTIVE_PORT=$(ssh $EC2_USER@$EC2_HOST "grep -o '127.0.0.1:808[01]' /etc/nginx/sites-enabled/app | cut -d: -f2")

if [ "$ACTIVE_PORT" == "8080" ]; then
  NEW_TARGET="green"
  PORT="8081"
  OLD_TARGET="blue"
else
  NEW_TARGET="blue"
  PORT="8080"
  OLD_TARGET="green"
fi

echo "Ambiente Ativo: $OLD_TARGET ($ACTIVE_PORT) -> Alvo: $NEW_TARGET ($PORT)"

# 2. gerar .env localmente
echo "Gerar .env..."
cat <<EOF > .env
APP_ENV=prod
PORT=$PORT
AWS_REGION=$AWS_REGION
AWS_S3_BUCKET=$AWS_S3_BUCKET
AWS_ACCESS_KEY=$AWS_ACCESS_KEY_ID
AWS_SECRET_KEY=$AWS_SECRET_ACCESS_KEY
EOF

# 3. enviar binarios e .env para o servidor
echo "Enviar arquivos para $EC2_HOST..."
# criar diretorio remoto se não existir
ssh $EC2_USER@$EC2_HOST "mkdir -p /opt/app/$NEW_TARGET"
# enviar binario e .env
scp .env $EC2_USER@$EC2_HOST:/etc/go-app.env
scp app $EC2_USER@$EC2_HOST:/opt/app/$NEW_TARGET/app

# 4. Comandos remotos de troca e validação
ssh $EC2_USER@$EC2_HOST << EOF
  set -e
  echo "Configura permissões do binario..."
  chmod +x /opt/app/$NEW_TARGET/app
  
  echo "Reiniciar serviço $NEW_TARGET..."
  systemctl restart go-api@$NEW_TARGET
  sleep 5

  echo "Health Check..."
  if ! curl -f http://127.0.0.1:$PORT/health; then
    echo "Erro no Health check! Abortando troca de trafego."
    exit 1
  fi

  echo "Trocando a porta no Nginx..."
  sed -i "s/127.0.0.1:808[01]/127.0.0.1:$PORT/" /etc/nginx/sites-enabled/app
  nginx -t && systemctl reload nginx

  echo "Derrubando serviço antigo ($OLD_TARGET)..."
  systemctl stop go-api@$OLD_TARGET
EOF

echo "Deploy concluído com sucesso: $NEW_TARGET"
