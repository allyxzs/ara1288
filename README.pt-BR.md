<p align="center"><img src="assets/demo.gif" alt="ARA 1288 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1288 logo" width="120"></p>

# ARA 1288 — Assistente de Projetos Comerciais

**Marcos, cobranças, acompanhamentos e relatórios separados em faixas de automação com a próxima ação de cada um — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1288/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1288 automatiza o lado repetitivo dos projetos comerciais: a partir de uma lista de tarefas com vencimentos, monta as faixas atrasado / hoje / esta semana / depois, pontua a prioridade, totaliza cobranças abertas e vencidas e enfileira a próxima ação (lembrete de cobrança, confirmação de marco, acompanhamento, relatório) de cada item aberto.

- Faixas de automação (atrasado / hoje / esta semana / depois) com filtros por tipo
- Pontuação de prioridade e fila de próximas ações; totais de cobranças abertas e vencidas
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1288](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go, standard library only)

```bash
./bin/ara1288 demo
./bin/ara1288 plan exemplo/tarefas.json
./bin/ara1288 grafico assets/grafico.svg
./bin/ara1288 serve   # http://127.0.0.1:12880
make check
```

## Demo determinística

```text
ARA 1288 — Commercial Projects Assistant (demo, 2026-12-17)
- [overdue] Invoice #1042 — Aurora                 invoice due 2026-12-14 priority 111 -> send_invoice_reminder
- [overdue] Milestone: Beta go-live                milestone due 2026-12-16 priority 106 -> confirm_milestone
- [today] Follow up Cedar brand approval         followup due 2026-12-17 priority 90 -> follow_up_client
- [week] Invoice #1043 — Delta                  invoice due 2026-12-19 priority 76 -> send_invoice_reminder
- [week] Weekly report — Echo                   report due 2026-12-21 priority 66 -> prepare_report
- [later] Milestone: Aurora phase 2 kickoff      milestone due 2026-12-28 priority 34 -> confirm_milestone
7 tasks · overdue 2 · today 1 · week 2 · later 1 · done 1 · open invoices 31500 (overdue 18000)
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1288","porta":12880}` |
| GET | `/api/demo` | fila demo determinística |
| POST | `/api/plan` | planeja `{"reference":...,"tasks":[...]}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Este é um planejador local a partir de datas e valores que você fornece. Ele **não** envia mensagens, não emite cobranças, não cobra ninguém nem substitui seu sistema de contabilidade/faturamento; você revisa e envia tudo.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
