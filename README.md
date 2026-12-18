**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# <img src="assets/logo.svg" width="42" alt="logo"> ARA 1404 — Constellation Guide

> A star-map dome that ranks tonight's constellations for your hemisphere, month and hour.

## What it does

Give it a hemisphere, month, local hour and latitude: it estimates local sidereal time, computes each catalog constellation's altitude, and ranks what is well placed — rising, culminating or setting — with its brightest star.

- 18-constellation catalog across both hemispheres
- Altitude + visibility score per constellation
- Rising / culminating / setting phase
- Trilingual UI (EN/PT/ES), local-first, zero dependencies (Go stdlib)

![print](assets/print.png)

## Demo (deterministic, offline)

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

## Run it

```console
./bin/ara1404 demo
./bin/ara1404 find exemplo/sky.json
./bin/ara1404 serve   # http://127.0.0.1:14040
```

Then open <http://127.0.0.1:14040> — English by default, with PT/ES
selector (preference saved in your browser).

## Local API

| Route | Description |
|---|---|
| `GET /` | Trilingual web UI (EN default, PT, ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1404","porta":14040}` |
| `GET /api/demo` | Deterministic demo result as JSON |
| `POST /api/find` | Main computation with your JSON |

Example input: [`exemplo/sky.json`](exemplo/sky.json).

## Tests

```console
make check
```

## Privacy

Everything runs on your machine: the server binds only to `127.0.0.1:14040`, there is no telemetry, no CDN and no external network call. Your inputs never leave the computer.

## Honest limits

Simplified sky model: approximate sidereal time, no refraction, light pollution or Moon glare. For planning and learning — not a substitute for a full planetarium or ephemeris.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
