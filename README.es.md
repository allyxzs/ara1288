<p align="center"><img src="assets/demo.gif" alt="ARA 1288 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1288 logo" width="120"></p>

# ARA 1288 — Asistente de Proyectos Comerciales

**Hitos, cobros, seguimientos e informes separados en carriles de automatización con la próxima acción de cada uno — solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1288/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1288 automatiza el lado repetitivo de los proyectos comerciales: a partir de una lista de tareas con vencimientos, arma los carriles vencido / hoy / esta semana / después, puntúa la prioridad, totaliza cobros abiertos y vencidos y pone en cola la próxima acción (recordatorio de cobro, confirmación de hito, seguimiento, informe) de cada ítem abierto.

- Carriles de automatización (vencido / hoy / esta semana / después) con filtros por tipo
- Puntuación de prioridad y cola de próximas acciones; totales de cobros abiertos y vencidos
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinística sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1288](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo localmente

Sin dependencias externas. Solo biblioteca estándar. (Go, standard library only)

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

## Ejemplo de entrada

Mira [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1288","porta":12880}` |
| GET | `/api/demo` | cola demo determinística |
| POST | `/api/plan` | planifica `{"reference":...,"tasks":[...]}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Se ejecuta solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Este es un planificador local a partir de fechas e importes que aportas. **No** envía mensajes, no emite cobros, no cobra a nadie ni sustituye tu sistema de contabilidad/facturación; tú revisas y envías todo.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
