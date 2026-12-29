#!/usr/bin/env bash
# set +e: não interrompe o diagnóstico se algum comando falhar (ex.: serviço parado)
set +e
# -u: erro se usar variável não definida | pipefail: propaga erro dentro de pipes (|)
set -uo pipefail

diagnose() {
  # local: impede que essas variáveis vazem para fora da função
  local container="$1"
  local system_units user_units uid

  # Guard clause: pula o container se ele não existir
  # grep: -F (texto literal) -x (linha exata) -q (silencioso, só checa se achou)
  if ! docker ps -a --format '{{.Names}}' | grep -Fxq "$container"; then
    echo "=== [${container}] Container not found, skipping ==="
    return 0
  fi

  case "$container" in
    debian-app-test)
      system_units=(ssh ufw node_exporter)
      user_units=(api.service caddy.service podman-auto-update.timer)
      ;;
    fedora-monitor-test)
      system_units=(sshd firewalld)
      user_units=(prometheus.service grafana.service)
      ;;
    *)
      system_units=(sshd firewalld node_exporter)
      user_units=(api.service caddy.service podman-auto-update.timer)
      ;;
  esac

  echo "=== [${container}] System Units Status ==="
  docker exec "$container" systemctl status "${system_units[@]}" --no-pager

  echo "=== [${container}] Rootless Quadlet User Units Status ==="
  # Guard clause: verifica se 'appuser' existe e já captura o UID em um único comando
  # 2>/dev/null esconde a mensagem de erro caso o usuário ainda não tenha sido criado
  if ! uid="$(docker exec "$container" id -u appuser 2>/dev/null)"; then
    echo "User 'appuser' not found in ${container}, skipping user units."
    return 0
  fi

  # XDG_RUNTIME_DIR e DBUS_SESSION_BUS_ADDRESS são necessários para o systemctl --user
  # encontrar a sessão rootless do appuser ao rodar via docker exec
  docker exec -u appuser \
    -e "XDG_RUNTIME_DIR=/run/user/${uid}" \
    -e "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/${uid}/bus" \
    "$container" systemctl --user status "${user_units[@]}" --no-pager

  docker exec -u appuser "$container" podman ps -a
}

echo "=== Running Test Containers ==="
docker ps -a

for container in fedora-app-test debian-app-test fedora-monitor-test; do
  diagnose "$container"
done