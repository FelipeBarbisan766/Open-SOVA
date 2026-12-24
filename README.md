# Open-SOVA

> Dashboards open source para monitorar e entender o funcionamento de um servidor — construídos do zero, para aprender cada camada do caminho.

![status](https://img.shields.io/badge/status-planejamento-yellow)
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
- 🧪 **REST + SignalR** — consulta de histórico e atualização em tempo real.

### Armazenamento
- 🧪 **SQLite** no início (simples, zero configuração), com possibilidade de evoluir para um banco de séries temporais.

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
├── agent/              # agente coletor em Go
│   ├── collector/      # CPU, memória, rede e containers
│   ├── logs/           # tentativas de login
│   └── sender/         # envio para a API
├── api/                # API em C# / .NET
│   ├── Controllers/    # recebem as requisições
│   ├── Services/       # regras de negócio
│   ├── Repositories/   # acesso ao banco
│   └── Models/         # entidades
├── web/                # frontend Angular
├── deploy/             # Dockerfiles e docker-compose
├── docs/               # decisões de arquitetura e anotações
└── README.md
```

## 🗺️ Roadmap

- [x] Definir a ideia e o escopo inicial
- [x] Criar o repositório e a estrutura de pastas
- [x] Fechar decisões de arquitetura e tecnologias
- [x] **MVP do agente:** coletar CPU e memória e imprimir no terminal
- [x] Enviar métricas do agente para a API
- [ ] Persistir dados e expor endpoints de consulta
- [ ] Primeiro dashboard: CPU e memória em tempo real
- [ ] Coleta de logs de login e painel de acessos
- [ ] Conexões de rede
- [ ] Visualização de containers
- [ ] Alertas e histórico

## 🖥️ Plataformas

- **Primeiro:** servidores Ubuntu.
- **Futuro:** outros sistemas (como Debian) e vários servidores ao mesmo tempo.

## 🚧 Status

Projeto em **fase de planejamento**. Por enquanto estamos definindo arquitetura, tecnologias e escopo antes de escrever o código.

## 🤝 Contribuindo

Ainda é cedo para contribuições, mas ideias e sugestões são bem-vindas — abra uma *issue* para conversar.

## 📄 Licença

A definir (a intenção é usar uma licença open source, como MIT ou Apache 2.0).
