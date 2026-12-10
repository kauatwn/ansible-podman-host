# Automated Rootless Podman Host Provisioning & Hardening with Ansible

[![Continuous Integration](https://github.com/kauatwn/ansible-podman-host/actions/workflows/ci.yml/badge.svg)](https://github.com/kauatwn/ansible-podman-host/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat&logo=go)](https://golang.org/)
[![Ansible](https://img.shields.io/badge/Ansible-IaC-EE0000?style=flat&logo=ansible)](https://www.ansible.com/)
[![Podman](https://img.shields.io/badge/Podman-Rootless_Quadlets-892CA0?style=flat&logo=podman)](https://podman.io/)
[![Fedora](https://img.shields.io/badge/Fedora-44-51A2DA?style=flat&logo=fedora)](https://fedoraproject.org/)
[![Debian](https://img.shields.io/badge/Debian-13-A81D33?style=flat&logo=debian)](https://www.debian.org/)
[![Caddy](https://img.shields.io/badge/Reverse_Proxy-Caddy-1F88C0?style=flat&logo=caddy)](https://caddyserver.com/)
[![Observability](https://img.shields.io/badge/Observability-Prometheus_%26_Grafana-E6522C?style=flat&logo=prometheus)](https://prometheus.io/)
[![Molecule](https://img.shields.io/badge/Testing-Molecule-6B4FBB?style=flat&logo=ansible)](https://ansible.readthedocs.io/projects/molecule/)

Infraestrutura como Código (**IaC**) para provisionamento, *hardening*, observabilidade e deploy **multi-host** sobre servidores Linux (**Fedora 44** como plataforma principal e **Debian 13** validado em matriz multi-distro), utilizando **Ansible** e **Podman Rootless Quadlets**.

## Visão Geral

Este repositório funciona como um laboratório prático de administração de sistemas Linux (*SysAdmin*), segurança defensiva de containers, observabilidade e automação declarativa em topologia distribuída.

A infraestrutura separa a camada de borda/aplicação da camada de monitoramento, aplicando políticas de privilégio mínimo em todos os nós:

- **Nó de Aplicação & Borda (`web`):** Configura o usuário administrativo (`sysadmin`) e o usuário de serviço sem privilégios (`appuser`) com faixas `subuid`/`subgid` e *lingering* ativado, constrói localmente uma imagem **OCI Distroless** da API em **Go** e gerencia os containers via **Podman Quadlets** no `systemd --user`, expondo apenas o proxy reverso **Caddy** na porta `80` e exportando métricas de sistema via `node_exporter`.
- **Nó de Observabilidade (`monitoring`):** Centraliza a coleta de métricas com **Prometheus** (realizando *scrape* dos hosts gerenciados) e provisiona dashboards declarativos no **Grafana** via arquivos YAML e JSON, sem configuração manual na interface web.

**Principais componentes:**

- **Ansible Multi-Host:** inventário segmentado por função (`web` e `monitoring`), playbooks componíveis (`site.yml` orquestrando `common.yml`, `web.yml` e `monitoring.yml`), `group_vars` dedicados, roles modulares (`ansible-lint` *compliant*), idempotentes (`changed=0`) e compatíveis com `RedHat` e `Debian`.
- **Podman Rootless & Quadlets:** containers em espaço de usuário (`appuser`) gerenciados nativamente via units `.container`, `.network` e `.volume`.
- **Segurança & Isolamento:** *drop-in* SSH, `firewalld` segmentado por grupo, `sysctl` (`ip_unprivileged_port_start=80`), imagem `distroless/static-debian13:nonroot` e rotulagem **SELinux** (`:ro,Z`) validada em modo `Enforcing`.
- **Observabilidade as Code:** `node_exporter` nos nós gerenciados, Prometheus e Grafana provisionados de forma declarativa.
- **Validação Multi-Camada:** testes E2E automatizados com **Molecule** no GitHub Actions, microVMs locais (OrbStack) e validação em VM com kernel dedicado e SELinux `Enforcing`.

## Arquitetura

Arquitetura multi-host do provisionamento ilustrada abaixo:

![Arquitetura do Provisionamento](docs/architecture.svg)

## Decisões Técnicas

### 1. Topologia Multi-Host e Composição de Playbooks

A orquestração é estruturada em playbooks especializados por responsabilidade, permitindo provisionar a infraestrutura inteira de uma vez ou executar camadas isoladamente:

- `playbooks/site.yml`: playbook principal (*entrypoint*) que importa em sequência `common.yml`, `web.yml` e `monitoring.yml`.
- `playbooks/common.yml` (`all`): aplica *hardening* base de SSH, regras fundamentais de `firewalld`, criação do usuário `sysadmin` e instalação do `node_exporter` em todos os nós.
- `playbooks/web.yml` (`web`): configura o ambiente Podman rootless (`appuser`, `subuid`/`subgid`, `linger`, `sysctl`), realiza o build da imagem OCI da API Go e implanta os Quadlets e o proxy reverso Caddy.
- `playbooks/monitoring.yml` (`monitoring`): provisiona o Prometheus (descobrindo os alvos do grupo `web` dinamicamente via inventário) e o Grafana com *datasources* e dashboards pré-carregados.

As variáveis são organizadas por escopo em `inventory/group_vars/` (`all.yml`, `web.yml` e `monitoring.yml`), enquanto diferenças entre famílias de distribuição (`shadow-utils` vs. `uidmap`/`dbus-user-session`/`slirp4netns`, `sshd` vs. `ssh`, `wheel` vs. `sudo`) ficam isoladas em `vars/RedHat.yml` e `vars/Debian.yml` dentro de cada role.

> [!NOTE]
> **Bootstrap sem Python via módulo `raw`:** Imagens minimalistas de cloud frequentemente não incluem o interpretador `python3` pré-instalado, o que impede a execução da fase padrão `gather_facts` do Ansible.
>
> Conforme recomendado pela documentação oficial do Ansible para *bootstrapping*, o `common.yml` inicia com `gather_facts: false` e instala o interpretador via `ansible.builtin.raw` (`dnf` ou `apt-get`) em `pre_tasks` antes de acionar os módulos declarativos convencionais.

### 2. Segurança, Isolamento Rootless e SELinux

As medidas de segurança aplicadas nos hosts e nos containers são resumidas na tabela abaixo:

| Camada | Configuração Aplicada |
| --- | --- |
| **SSH** | *Drop-in* `/etc/ssh/sshd_config.d/00-hardening.conf` bloqueando `root` e autenticação por senha |
| **Firewall (`firewalld`)** | Segmentação por grupo: `web` libera `22/tcp` e `80/tcp` (além de `9100/tcp` restrito ao nó de monitoramento); `monitoring` libera `22/tcp` e `3000/tcp` |
| **Kernel (`sysctl`)** | `net.ipv4.ip_unprivileged_port_start=80` permite *bind* na porta `80` sem `root` ou `CAP_NET_BIND_SERVICE` |
| **Isolamento de Rede** | Apenas o Caddy publica porta no host (`80:80`); o container da API Go escuta na porta `8080` dentro da rede privada `app.network` (`aardvark-dns`) |
| **Imagem Distroless** | Build multi-stage estático (`CGO_ENABLED=0`) sobre `gcr.io/distroless/static-debian13:nonroot` (sem shell ou `root`) |
| **SELinux (`RedHat`)** | Volumes montados com `:ro,Z` para rotulagem privada automática, validados com SELinux em modo `Enforcing` |

### 3. Observabilidade Declarativa (Prometheus & Grafana)

Para evitar deriva de configuração (*configuration drift*) e configuração manual via interface web, a stack de observabilidade é inteiramente descrita em código:

- **Service Discovery via Inventário:** O template do Prometheus itera automaticamente sobre os hosts do grupo `web` definidos no inventário Ansible para configurar os alvos de *scrape* do `node_exporter` (`:9100`).
- **Grafana File Provisioning:** Datasources e provedores de dashboards são carregados automaticamente via `/etc/grafana/provisioning/`, utilizando dashboards exportados no formato **Classic JSON** (`schemaVersion: 39+`), compatível com provisionamento baseado em sistema de arquivos.

### 4. Estratégia de Validação (CI → MicroVM → Kernel Dedicado)

O projeto é validado em três camadas complementares:

1. **Molecule + GitHub Actions (`ansible/molecule/default/`):** Executa testes E2E automatizados no formato **Ansible-native** (conector `community.docker.docker`) em paralelo sobre **Fedora 44** e **Debian 13**, validando idempotência, regras de segurança, Quadlets ativos e resposta HTTP.
2. **MicroVMs Locais (OrbStack):** Iteração rápida durante o desenvolvimento das roles e testes de integração multi-host entre nós.
3. **VM com Kernel Dedicado (`Fedora-Cloud-Base`):** Validação realista em hipervisor completo com kernel isolado e **SELinux em modo `Enforcing`**, confirmando ausência de bloqueios AVC nos containers rootless e tráfego externo validado a partir do host macOS.

> [!WARNING]
> **Trade-off de privilégios nos containers de teste do Molecule:** Executar o `systemd` como PID 1, `firewalld` e **Podman rootless dentro de containers Docker** exige `privileged: true`, `cgroupns_mode: host`, propagação `mount --make-rshared /` no `prepare.yml`, `fuse-overlayfs` e restauração do bit `setuid` em `newuidmap`/`newgidmap` no Fedora (pois imagens OCI removem `filecaps`). Essas configurações são aplicadas **exclusivamente ao ambiente efêmero do Molecule** e nunca em produção.

## Estrutura do Repositório

```text
.
├── .github/
│   └── workflows/
│       └── ci.yml                  # Pipeline CI: testes Go, lint e Molecule multi-distro
├── cmd/
│   └── api/                        # Entrypoint da API HTTP em Go
├── internal/                       # Handlers e lógica interna da aplicação Go
├── docs/                           # Diagrama da arquitetura multi-host
├── ansible/
│   ├── ansible.cfg                 # Configurações de inventário, roles_path e pipelining
│   ├── requirements.yml            # Coleções Galaxy
│   ├── inventory/
│   │   ├── hosts.example.ini       # Modelo de inventário multi-host
│   │   └── group_vars/
│   │       ├── all.yml             # Variáveis globais
│   │       ├── web.yml             # Variáveis dos nós de aplicação
│   │       └── monitoring.yml      # Variáveis do nó de observabilidade
│   ├── playbooks/
│   │   ├── site.yml                # Playbook principal
│   │   ├── common.yml              # Bootstrap Python (raw), hardening base e node_exporter (all)
│   │   ├── web.yml                 # Provisionamento Podman rootless e deploy dos containers (web)
│   │   └── monitoring.yml          # Provisionamento Prometheus e Grafana declarativos (monitoring)
│   ├── roles/
│   │   ├── security/               # Firewall segmentado, drop-in SSH, usuário admin e vars/{RedHat,Debian}.yml
│   │   ├── node_exporter/          # Instalação e unit systemd do coletor de métricas de host
│   │   ├── podman/                 # Instalação Podman, sysctl porta 80, usuário appuser e linger
│   │   ├── containers/             # Build OCI rootless, Caddyfile e units Quadlet
│   │   └── monitoring/             # Prometheus (scrape multi-host) e Grafana (provisioning YAML + dashboards JSON)
│   └── molecule/
│       └── default/                # Suíte E2E Ansible-native
├── Containerfile                   # Build multi-stage
├── go.mod
└── README.md
```

## Como Executar e Validar

### Pré-requisitos

- [Go 1.27+](https://go.dev/dl/)
- [Python 3.15+](https://www.python.org/)
- [Ansible](https://docs.ansible.com/) & [Ansible Molecule](https://docs.ansible.com/projects/molecule/)
- [Docker Engine](https://docs.docker.com/get-docker/) em execução (para a suíte Molecule)

### 1. Provisionar o Ambiente Multi-Host

Configure o inventário local (`hosts.ini`) definindo os nós nos grupos `[web]` e `[monitoring]` a partir do modelo e execute o provisionamento:

```bash
cd ansible
cp inventory/hosts.example.ini inventory/hosts.ini
# Edite inventory/hosts.ini informando os IPs/hostnames de [web] e [monitoring] e a chave privada SSH

# 1. Instalar as coleções necessárias do Ansible Galaxy
ansible-galaxy collection install -r requirements.yml

# 2. Validar conectividade SSH inicial em todos os nós (via raw, antes do bootstrap)
ansible -i inventory/hosts.ini all -e "ansible_user=$(whoami)" -m ansible.builtin.raw -a "uname -a"

# 3. Primeiro provisionamento (usa o usuário inicial das VMs antes de criar o 'sysadmin')
ansible-playbook -i inventory/hosts.ini playbooks/site.yml -e "ansible_user=$(whoami)"

# 4. Validar conectividade e interpretador Python com o usuário administrativo ('sysadmin')
ansible -i inventory/hosts.ini all -m ansible.builtin.ping

# 5. Execuções seguintes (conectando como 'sysadmin' e validando idempotência)
ansible-playbook -i inventory/hosts.ini playbooks/site.yml --check --diff

# 6. Provisionamento final (após validar idempotência)
ansible-playbook -i inventory/hosts.ini playbooks/site.yml
```

### 2. Validar Pós-Provisionamento

**No nó de aplicação (`web`):**

```bash
# Conferir serviços de sistema, telemetria e regras de perímetro
systemctl status sshd firewalld node_exporter
sudo firewall-cmd --list-all

# Confirmar liberação da porta 80 no kernel e sessão persistente (linger) do appuser
sysctl net.ipv4.ip_unprivileged_port_start
loginctl show-user appuser -p Linger

# Inspecionar os serviços Quadlet na sessão systemd --user do appuser
APP_UID=$(id -u appuser)
sudo -u appuser XDG_RUNTIME_DIR="/run/user/${APP_UID}" DBUS_SESSION_BUS_ADDRESS="unix:path=/run/user/${APP_UID}/bus" systemctl --user status api.service caddy.service --no-pager

# Confirmar que os containers estão rodando sem privilégios de root
sudo -iu appuser podman ps
```

**A partir da sua máquina local (validação externa de ponta a ponta):**

```bash
# Validar proxy reverso (:80) e bloqueio externo da porta interna da API (:8080)
curl -i http://<IP_HOST_WEB>/
curl -I --connect-timeout 3 http://<IP_HOST_WEB>:8080/

# Validar acesso ao Grafana (:3000) no nó de monitoramento
curl -I http://<IP_HOST_MONITORING>:3000/
```

As verificações esperadas são resumidas na tabela abaixo:

| Camada / Nó | Verificação | Resultado Esperado |
| --- | --- | --- |
| **Perímetro (`all`)** | `firewalld`, `sshd` e `SELinux` | Apenas portas autorizadas por grupo; login `root` e senha bloqueados; SELinux `Enforcing` (RedHat) |
| **Runtime (`web`)** | `sysctl` & `systemd --user` | `ip_unprivileged_port_start = 80`, `Linger=yes`, `api.service` e `caddy.service` `active (running)` |
| **Borda HTTP (`web`)** | `GET :80` vs. `GET :8080` | Status `200 OK` com `Via: 1.1 Caddy` na porta `80`; porta `8080` recusada externamente |
| **Observabilidade (`monitoring`)** | `node_exporter`, Prometheus & Grafana | Targets do grupo `web` com status `UP` no Prometheus e interface do Grafana acessível na porta `3000` |

### 3. Executar a Suíte de Testes (Molecule)

Para validar o playbook e as roles em containers efêmeros com `systemd`, execute:

```bash
cd ansible
molecule test
```

A etapa `verify` audita automaticamente em ambas as distribuições:

1. Diretivas `PermitRootLogin no` e `PasswordAuthentication no` ativas em `/etc/ssh/sshd_config.d/00-hardening.conf`.
2. Regras do `firewalld` aplicadas conforme o grupo do host.
3. Parâmetro `net.ipv4.ip_unprivileged_port_start=80` e arquivo de persistência `/var/lib/systemd/linger/appuser`.
4. Units `api.service` e `caddy.service` com `ActiveState=active` e `UnitFileState=generated` na instância `systemd --user`.
5. Bloqueio externo da porta `8080` no host e resposta `HTTP 200 OK` na porta `80` via Caddy.
