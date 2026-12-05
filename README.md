# Automated Rootless Podman Host Provisioning & Hardening with Ansible

[![Continuous Integration](https://github.com/kauatwn/ansible-podman-host/actions/workflows/ci.yml/badge.svg)](https://github.com/kauatwn/ansible-podman-host/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.27-00ADD8?style=flat&logo=go)](https://golang.org/)
[![Ansible](https://img.shields.io/badge/Ansible-IaC-EE0000?style=flat&logo=ansible)](https://www.ansible.com/)
[![Podman](https://img.shields.io/badge/Podman-Rootless_Quadlets-892CA0?style=flat&logo=podman)](https://podman.io/)
[![Fedora](https://img.shields.io/badge/Fedora-44-51A2DA?style=flat&logo=fedora)](https://fedoraproject.org/)
[![Debian](https://img.shields.io/badge/Debian-13-A81D33?style=flat&logo=debian)](https://www.debian.org/)
[![Caddy](https://img.shields.io/badge/Reverse_Proxy-Caddy-1F88C0?style=flat&logo=caddy)](https://caddyserver.com/)
[![Molecule](https://img.shields.io/badge/Testing-Molecule-6B4FBB?style=flat&logo=ansible)](https://ansible.readthedocs.io/projects/molecule/)

Infraestrutura como Código (**IaC**) para provisionamento, *hardening* e deploy de uma API web em **Go** sobre servidores Linux (**Fedora 44** como plataforma principal e **Debian 13** validado em matriz multi-distro), utilizando **Ansible** e **Podman Rootless Quadlets**.

## Visão Geral

Este repositório funciona como um laboratório prático de administração de sistemas Linux (*SysAdmin*), segurança defensiva de containers e automação declarativa.

Em vez de depender de um daemon privilegiado rodando como `root`, o playbook configura o usuário administrativo (`sysadmin`) e um usuário de serviço sem privilégios (`appuser`) com faixas `subuid`/`subgid` e *lingering* ativado, constrói localmente uma imagem **OCI Distroless** da API Go e gerencia os containers via **Podman Quadlets** no `systemd --user`, expondo apenas o proxy reverso **Caddy** na porta `80`.

**Principais componentes:**

- **Ansible:** roles modulares (`ansible-lint` *compliant*), idempotentes (`changed=0`) e compatíveis com `RedHat` e `Debian`.
- **Podman Rootless & Quadlets:** containers em espaço de usuário (`appuser`) gerenciados nativamente via units `.container`, `.network` e `.volume`.
- **Segurança & Isolamento:** *drop-in* SSH, `firewalld`, `sysctl` (`ip_unprivileged_port_start=80`), imagem `distroless/static-debian13:nonroot` e rotulagem **SELinux** (`:ro,Z`).
- **Molecule & GitHub Actions:** testes E2E em containers efêmeros com `systemd` e pipeline de CI.

## Arquitetura

Arquitetura do provisionamento ilustrada abaixo:

![Arquitetura do Provisionamento](docs/architecture.png)

## Decisões Técnicas

### 1. Automação Modular e Multi-Distro

Coordenado por `ansible/playbooks/site.yml`, o provisionamento divide-se em três roles independentes:

- `security`: `firewalld`, *hardening* SSH e criação do usuário administrativo `sysadmin`.
- `podman`: instalação do Podman rootless, liberação da porta `80` via `sysctl`, criação do usuário `appuser` (`subuid`/`subgid`) e ativação do `loginctl enable-linger`.
- `containers`: build local da imagem OCI da API (`containers_repo_root`), renderização do `Caddyfile` e deploy dos Quadlets (`app.network`, `caddy-data.volume`, `caddy-config.volume`, `api.container` e `caddy.container`).

Parâmetros agnósticos ficam em `defaults/main.yml`, enquanto diferenças entre famílias (`shadow-utils` vs. `uidmap`/`dbus-user-session`/`slirp4netns`, `sshd` vs. `ssh`, `wheel` vs. `sudo`) são carregadas de `vars/RedHat.yml` e `vars/Debian.yml` via `include_vars`.

> [!NOTE]
> **Bootstrap sem Python via módulo `raw`:** Imagens minimalistas de cloud frequentemente não incluem o interpretador `python3` pré-instalado, o que impede a execução da fase padrão `gather_facts` do Ansible.
>
> Conforme recomendado pela documentação oficial do Ansible para *bootstrapping*, o `site.yml` inicia com `gather_facts: false` e instala o interpretador via `ansible.builtin.raw` (`dnf` ou `apt-get`) em `pre_tasks` antes de acionar os módulos declarativos convencionais.

### 2. Segurança e Isolamento Rootless

As medidas de segurança aplicadas no host e nos containers são resumidas na tabela abaixo:

| Camada | Configuração Aplicada |
| --- | --- |
| **SSH** | *Drop-in* `/etc/ssh/sshd_config.d/00-hardening.conf` bloqueando `root` e autenticação por senha |
| **Firewall (`firewalld`)** | Libera apenas `22/tcp` e `80/tcp` na zona pública |
| **Kernel (`sysctl`)** | `net.ipv4.ip_unprivileged_port_start=80` permite *bind* na porta `80` sem `root` ou `CAP_NET_BIND_SERVICE` |
| **Isolamento de Rede** | Apenas o Caddy publica porta no host (`80:80`); o container da API Go escuta na porta `8080` dentro da rede privada `app.network` (`aardvark-dns`) |
| **Imagem Distroless** | Build multi-stage estático (`CGO_ENABLED=0`) sobre `gcr.io/distroless/static-debian13:nonroot` (sem shell ou `root`) |
| **SELinux (`RedHat`)** | `Caddyfile` montado com `:ro,Z` para rotulagem privada automática em modo *Enforcing* |

### 3. Testes Automatizados (Molecule & CI)

O cenário `ansible/molecule/default/` adota o formato **Ansible-native** (executando `ansible-playbook` diretamente contra um inventário isolado com o conector `community.docker.docker`) para testar **Fedora 44** (`Dockerfile`) e **Debian 13** (`Dockerfile.debian`) em paralelo.

Os containers iniciam `/usr/sbin/init` (`systemd` como PID 1) com usuário `ansible` (`sudo` sem senha) para validar escalada de privilégios (`become: true`), serviços ativos, *hardening* SSH e requisição E2E `GET http://localhost/`.

> [!WARNING]
> **Trade-off de privilégios nos containers de teste:** Executar o `systemd` como PID 1, `firewalld` e **Podman rootless dentro de containers Docker** exige `privileged: true`, `cgroupns_mode: host`, propagação `mount --make-rshared /` no `prepare.yml`, `fuse-overlayfs` e restauração do bit `setuid` em `newuidmap`/`newgidmap` no Fedora (pois imagens OCI removem `filecaps`). Essas configurações são aplicadas **exclusivamente ao ambiente efêmero do Molecule** e nunca em produção.

## Estrutura do Repositório

```text
.
├── .github/
│   └── workflows/
│       └── ci.yml                  # Pipeline CI: testes Go, lint e Molecule multi-distro
├── cmd/
│   └── api/                        # Entrypoint da API HTTP em Go (slog + graceful shutdown)
├── internal/                       # Handlers e lógica interna da aplicação Go
├── ansible/
│   ├── ansible.cfg                 # Configurações de inventário, roles_path e pipelining
│   ├── requirements.yml            # Coleções Galaxy (ansible.posix, community.general, containers.podman, community.docker)
│   ├── inventory/
│   │   └── hosts.example.ini       # Modelo de inventário com faixas de documentação RFC 5737
│   ├── playbooks/
│   │   └── site.yml                # Playbook principal (bootstrap Python + orquestração das roles)
│   ├── roles/
│   │   ├── security/               # Firewall, drop-in SSH, usuário admin e vars/{RedHat,Debian}.yml
│   │   ├── podman/                 # Instalação Podman, sysctl porta 80, usuário appuser e linger
│   │   └── containers/             # Build OCI rootless, Caddyfile e units Quadlet (.container/.network/.volume)
│   └── molecule/
│       └── default/
│           ├── inventory/
│           │   ├── hosts.yml       # Inventário nativo das instâncias efêmeras (fedora-test, debian-test)
│           │   └── group_vars/
│           │       └── web.yml     # Conector community.docker.docker, ansible_user e containers_repo_root
│           ├── Dockerfile          # Imagem de teste Fedora 44 com systemd (PID 1) e setuid rootless
│           ├── Dockerfile.debian   # Imagem de teste Debian 13 com systemd (PID 1) e fuse-overlayfs
│           ├── molecule.yml        # Configuração Ansible-native e sequência de 11 etapas
│           ├── create.yml          # Build das imagens e subida dos containers com cgroups v2
│           ├── prepare.yml         # Geração de chave SSH efêmera, boot do systemd e mount rshared
│           ├── converge.yml        # Executa playbooks/site.yml nos containers de teste
│           ├── verify.yml          # Asserções de hardening, Quadlets ativos, isolamento de porta e HTTP E2E (:80)
│           ├── cleanup.yml         # Limpeza de arquivos temporários
│           └── destroy.yml         # Encerramento gracioso (SIGRTMIN+3) e remoção dos containers
├── Containerfile                   # Build multi-stage Go -> gcr.io/distroless/static-debian13:nonroot
├── go.mod
└── README.md
```

## Como Executar e Validar

### Pré-requisitos

- [Go 1.27+](https://go.dev/dl/)
- [Python 3.15+](https://www.python.org/)
- [Ansible](https://docs.ansible.com/) & [Ansible Molecule](https://docs.ansible.com/projects/molecule/)
- [Docker Engine](https://docs.docker.com/get-docker/) em execução

### 1. Provisionar um Servidor Linux (VM / Bare-Metal)

Configure o inventário local (`hosts.ini`) a partir do modelo e execute o provisionamento:

```bash
cd ansible
cp inventory/hosts.example.ini inventory/hosts.ini
# Edite inventory/hosts.ini informando o IP/hostname e a chave privada SSH (mantenha ansible_user=sysadmin)

# 1. Instalar as coleções necessárias do Ansible Galaxy
ansible-galaxy collection install -r requirements.yml

# 2. Validar conectividade SSH inicial (via raw, antes do bootstrap)
ansible -i inventory/hosts.ini web -e "ansible_user=<username>" -m ansible.builtin.raw -a "uname -a"

# 3. Primeiro provisionamento (usa o usuário inicial da VM antes de criar o 'sysadmin')
ansible-playbook -i inventory/hosts.ini playbooks/site.yml -e "ansible_user=<username>"

# 4. Validar conectividade e interpretador Python com o usuário administrativo ('sysadmin')
ansible -i inventory/hosts.ini web -m ansible.builtin.ping

# 5. Execuções seguintes (já conectando como 'sysadmin' e validando idempotência)
ansible-playbook -i inventory/hosts.ini playbooks/site.yml --check --diff

# 6. Provisionamento final (após validar idempotência)
ansible-playbook -i inventory/hosts.ini playbooks/site.yml
```

### 2. Validar Pós-Provisionamento

Após a execução do playbook, valide o estado dos serviços de sistema, as permissões do usuário *rootless* e as units geradas pelos Podman Quadlets:

```bash
# Conferir os serviços de sistema (SSH e firewalld) e regras de perímetro
systemctl status sshd firewalld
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

A partir da sua máquina local (fora do servidor), valide o fluxo HTTP através do proxy reverso (`:80`) e o bloqueio externo da porta interna da API (`:8080`):

```bash
curl -i http://<IP_OU_HOSTNAME_DO_SERVIDOR>/
curl -I --connect-timeout 3 http://<IP_OU_HOSTNAME_DO_SERVIDOR>:8080/
```

As verificações esperadas são resumidas na tabela abaixo:

| Verificação | Resultado Esperado |
| --- | --- |
| **Perímetro (`firewalld` & `sysctl`)** | Apenas `ssh` (`22`) e `http` (`80`) liberados; `ip_unprivileged_port_start = 80` e `Linger=yes` |
| **Units Quadlet (`systemctl --user`)** | `api.service` e `caddy.service` como `active (running)` e unit file `generated` |
| **Endpoint HTTP (`:80`)** | Status `200 OK`, cabeçalho `Via: 1.1 Caddy` e payload JSON retornado pela API |
| **Isolamento de Rede e Runtime** | Porta `8080` recusada externamente no host e containers rodando sob `appuser` (`nonroot`) |

### 3. Executar a Suíte de Testes (Molecule)

Para validar o playbook e as roles em containers efêmeros com `systemd`, execute:

```bash
cd ansible
molecule test
```

A etapa `verify` audita automaticamente em ambas as distribuições:

1. Diretivas `PermitRootLogin no` e `PasswordAuthentication no` ativas em `/etc/ssh/sshd_config.d/00-hardening.conf`.
2. Regras do `firewalld` permitindo apenas `ssh` e `http`.
3. Parâmetro `net.ipv4.ip_unprivileged_port_start=80` e arquivo de persistência `/var/lib/systemd/linger/appuser`.
4. Units `api.service` e `caddy.service` com `ActiveState=active` e `UnitFileState=generated` na instância `systemd --user`.
5. Bloqueio externo da porta `8080` no host e resposta `HTTP 200 OK` na porta `80` via Caddy.
