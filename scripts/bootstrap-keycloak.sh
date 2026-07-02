#!/bin/bash
set -e

echo "=== Iniciando Setup do Keycloak ==="

# 1. Autenticar no Keycloak CLI (kcadm.sh) dentro do container
echo "Autenticando como admin..."
sudo docker exec job-match-keycloak /opt/keycloak/bin/kcadm.sh config credentials \
  --server http://localhost:8080 \
  --realm master \
  --user admin \
  --password admin

# 2. Criar o Realm "job-match" se ele não existir
echo "Criando realm 'job-match'..."
if sudo docker exec job-match-keycloak /opt/keycloak/bin/kcadm.sh get realms/job-match >/dev/null 2>&1; then
  echo "Realm 'job-match' já existe!"
else
  sudo docker exec job-match-keycloak /opt/keycloak/bin/kcadm.sh create realms -s realm=job-match -s enabled=true
  echo "Realm 'job-match' criado com sucesso."
fi

# 3. Criar o client "backend-service" se ele não existir
echo "Criando client 'backend-service'..."
CLIENT_ID=$(sudo docker exec job-match-keycloak /opt/keycloak/bin/kcadm.sh get clients -r job-match --fields id,clientId | grep -B 1 '"clientId" : "backend-service"' | grep '"id"' | awk -F '"' '{print $4}' || true)

if [ -n "$CLIENT_ID" ]; then
  echo "Client 'backend-service' já existe (ID: $CLIENT_ID)!"
else
  sudo docker exec job-match-keycloak /opt/keycloak/bin/kcadm.sh create clients -r job-match \
    -s clientId=backend-service \
    -s enabled=true \
    -s publicClient=false \
    -s secret=your-client-secret \
    -s directAccessGrantsEnabled=true \
    -s standardFlowEnabled=true
  echo "Client 'backend-service' criado com sucesso com o segredo 'your-client-secret'."
fi

echo "=== Setup do Keycloak Concluído com Sucesso! ==="
