# Open-SOVA

> Dashboards open source para monitorar e entender o funcionamento de um servidor — construídos do zero, para aprender cada camada do caminho.

![status](https://img.shields.io/badge/status-em%20desenvolvimento-blue)
![license](https://img.shields.io/badge/license-a%20definir-lightgrey)

## 💡 A ideia

O Open-SOVA nasce da vontade de **enxergar o que acontece dentro de um servidor** de forma clara, em dashboards simples e úteis, sem depender de soluções prontas como Prometheus + Grafana por baixo dos panos.

O objetivo é duplo:

1. **Prático:** ter uma ferramenta leve para acompanhar a saúde e a segurança de um servidor.
2. **Educacional:** aprender construindo tudo — coleta, transporte, armazenamento, API e visualização — com uma abordagem 100% open source.

## 📊 O que queremos monitorar

| Área | Exemplos de métricas |
|---|---|
| **Processamento** | Uso de CPU (total e por núcleo), load average, memória, swap |
| **Segurança / acessos** | Tentativas de login (sucesso e falha) a partir dos logs do sistema (ex.: SSH), IPs de origem, frequência |
| **Rede** | Conexões ativas, tráfego de entrada/saída, portas em escuta |
| **Containers** | Lista de containers, estado, consumo de CPU/memória por container |
| **Extras (futuro)** | Disco, processos, alertas, histórico de eventos |

## 🏗️ Arquitetura (visão inicial)

```
┌──────────────────────────┐
│        Servidor          │
│  ┌────────────────────┐  │
│  │  Agente coletor    │  │   métricas, logs, containers
│  │       (Go)         │──┼──────────────┐
│  └────────────────────┘  │              │
└──────────────────────────┘              ▼
                                ┌───────────────────┐
                                │    API / Backend  │
                                │  (ingestão + REST)│
                                └─────────┬─────────┘
                                          │
                              ┌───────────┴───────────┐
                              ▼                       ▼
                     ┌─────────────────┐     ┌─────────────────┐
                     │  Armazenamento  │     │    Dashboard    │
                     │  (séries/logs)  │     │   (frontend)    │
                     └─────────────────┘     └─────────────────┘
```

**Fluxo:** o agente coleta os dados no servidor → envia para a API → a API valida e persiste → o dashboard consulta e exibe em tempo real e em histórico.

## 🧰 Tecnologias

> ✅ = decidido · 🧪 = proposta inicial, ainda sujeita a mudança durante o planejamento

### Agente coletor
- ✅ **Go** — binário único, leve, concorrência nativa e ótimo para rodar em servidores.
- 🧪 [`gopsutil`](https://github.com/shirou/gopsutil) — CPU, memória, disco e rede.
- 🧪 **Docker Engine API** — listar e acompanhar containers.
- 🧪 Leitura de logs (`/var/log/auth.log`, `journald`) para tentativas de login.

### Backend / API
- ✅ **C# / .NET** com arquitetura **MVC** (Controllers → Services → Repositories; o frontend Angular faz o papel das Views).
- ✅ **.NET 10** (SDK 10.0.116).
- ✅ **REST** — ingestão e consulta das métricas.
- 🧪 **SignalR** — atualização em tempo real.

### Armazenamento
- ✅ **SQLite** no início (simples, zero configuração), com possibilidade de evoluir para um banco de séries temporais.
- ✅ **Entity Framework Core** — comunicação da API com o banco.

### Frontend (dashboards)
- ✅ **Angular** + **TypeScript**
- 🧪 **PWA** — uso no celular, tablet (mesa ou parede) e mini telas.
- 🧪 Biblioteca de gráficos (ex.: Apache ECharts ou Chart.js)

### Infraestrutura
- 🧪 **Docker / Docker Compose** para empacotar e rodar o projeto
- 🧪 **GitHub Actions** para build e testes (futuro)

## 📁 Estrutura de pastas

```
open-sova/
├── agent/                  # agente coletor em Go
│   ├── collector/          # cpu.go, memory.go, average.go
│   ├── sender/             # sender.go, payload.go
│   ├── testserver/         # servidor de teste para o envio
│   ├── logs/               # tentativas de login (futuro)
│   ├── go.mod
│   └── main.go
├── api/                    # API em C# / .NET
│   ├── Controllers/        # MetricsController
│   ├── Services/           # regras de negócio e interfaces
│   ├── Repositories/       # acesso ao banco e interfaces
│   ├── Data/               # AppDbContext
│   ├── Models/             # request e entidade
│   ├── Migrations/         # gerada pelo EF
│   └── Program.cs
├── web/                    # frontend Angular (futuro)
├── deploy/                 # Dockerfiles e docker-compose (futuro)
├── docs/                   # decisões de arquitetura e anotações
└── README.md
```

## ▶️ Como rodar

### API

Dentro de `open-sova/`:

```bash
dotnet tool restore
dotnet tool run dotnet-ef database update --project api
dotnet run --project api -- --urls http://0.0.0.0:5080
```

### Agente

O agente deve enviar para `http://IP_DA_API:5080/api/metrics`.

```bash
cd agent
go run .
```

> A API ainda não tem autenticação nem HTTPS: use somente na rede local.

## 🔌 Endpoints

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/api/metrics` | Recebe uma coleta do agente (responde 201) |
| `GET` | `/api/metrics/latest` | Retorna a coleta mais recente |

## 🗺️ Roadmap

- [x] Definir a ideia e o escopo inicial
- [x] Criar o repositório e a estrutura de pastas
- [x] Fechar decisões de arquitetura e tecnologias
- [x] **MVP do agente:** coletar CPU e memória e imprimir no terminal
- [x] Enviar métricas do agente para a API
- [x] Persistir dados e consultar a última métrica
- [x] Endpoint de histórico e retenção de dados
- [x] Primeiro dashboard: CPU e memória em tempo real
- [x] Coleta de logs de login e painel de acessos
- [ ] Conexões de rede
- [ ] Visualização de containers
- [ ] Alertas e histórico

## 💭 Ideias para o futuro

### Nome dos programas em cada porta

Hoje o agente roda sem `sudo` e mostra o usuário dono de cada porta e o serviço **provável**, deduzido pelo número dela.

Para obter o nome real do programa, a ideia é criar um **ajudante pequeno, executado como root**:

- roda periodicamente no próprio servidor (ex.: um timer do systemd);
- grava em um arquivo a lista de portas e programas;
- não recebe nenhum dado ou comando pela rede;
- o agente continua sem `sudo` e apenas lê o arquivo.

No site, os nomes poderiam aparecer em um botão, sem pedir a senha de sudo.

## 🖥️ Plataformas

- **Primeiro:** servidores Ubuntu.
- **Futuro:** outros sistemas (como Debian) e vários servidores ao mesmo tempo.

## 🚧 Status

**Em desenvolvimento.** O fluxo agente → API → SQLite já funciona com CPU e memória. Os próximos passos são o histórico das métricas e o primeiro dashboard.

## 🤝 Contribuindo

Ainda é cedo para contribuições, mas ideias e sugestões são bem-vindas — abra uma *issue* para conversar.

## 📄 Licença

A definir (a intenção é usar uma licença open source, como MIT ou Apache 2.0).