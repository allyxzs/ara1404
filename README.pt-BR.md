[English](README.md) · **Português** · [Español](README.es.md)

![demo](assets/demo.gif)

# <img src="assets/logo.svg" width="42" alt="logo"> ARA 1404 — Guia de Constelações

> Uma cúpula-mapa estelar que classifica as constelações da noite para o seu hemisfério, mês e hora.

## O que faz

Informe hemisfério, mês, hora local e latitude: ele estima o tempo sideral local, calcula a altitude de cada constelação do catálogo e classifica o que está bem posicionado — nascendo, culminando ou se pondo — com a estrela mais brilhante.

- Catálogo de 18 constelações dos dois hemisférios
- Altitude + nota de visibilidade por constelação
- Fase nascendo / culminando / se pondo
- Interface trilíngue (EN/PT/ES), local-first, zero dependências (stdlib Go)

![print](assets/print.png)

## Demo (determinística, offline)

```console
$ ./bin/ara1404 demo
ARA 1404 — Constellation Guide (demo: southern sky, December, 22h)
- Canis Major    star Sirius           altitude  51.4 deg  score  84.9  rising
- Orion          star Rigel            altitude  56.9 deg  score  79.5  rising
- Carina         star Canopus          altitude  49.9 deg  score  77.8  rising
- Taurus         star Aldebaran        altitude  49.5 deg  score  66.2  culminating
- Gemini         star Pollux           altitude  17.8 deg  score  31.8  rising
- Perseus        star Mirfak           altitude  21.0 deg  score  30.2  culminating
- Andromeda      star Alpheratz        altitude  15.9 deg  score  22.8  setting
LST 4.00 h · 7 well placed · best: Canis Major
```

![grafico](assets/grafico.svg)

## Como rodar

```console
./bin/ara1404 demo
./bin/ara1404 find exemplo/sky.json
./bin/ara1404 serve   # http://127.0.0.1:14040
```

Then open <http://127.0.0.1:14040> — English by default, with PT/ES
selector (preference saved in your browser).

## API local

| Rota | Descrição |
|---|---|
| `GET /` | Interface web trilíngue (EN padrão, PT, ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1404","porta":14040}` |
| `GET /api/demo` | Resultado da demo determinística em JSON |
| `POST /api/find` | Cálculo principal com o seu JSON |

Example input: [`exemplo/sky.json`](exemplo/sky.json).

## Testes

```console
make check
```

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1:14040`, sem telemetria, sem CDN e sem chamadas externas. Suas entradas nunca saem do computador.

## Limites honestos

Modelo de céu simplificado: tempo sideral aproximado, sem refração, poluição luminosa ou brilho da Lua. Para planejar e aprender — não substitui planetário completo nem efemérides.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
