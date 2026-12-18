[English](README.md) · [Português](README.pt-BR.md) · **Español**

![demo](assets/demo.gif)

# <img src="assets/logo.svg" width="42" alt="logo"> ARA 1404 — Guía de Constelaciones

> Una cúpula-mapa estelar que clasifica las constelaciones de la noche para tu hemisferio, mes y hora.

## Qué hace

Indica hemisferio, mes, hora local y latitud: estima el tiempo sidéreo local, calcula la altitud de cada constelación del catálogo y clasifica lo bien ubicado — saliendo, culminando o poniéndose — con su estrella más brillante.

- Catálogo de 18 constelaciones de ambos hemisferios
- Altitud + nota de visibilidad por constelación
- Fase saliendo / culminando / poniéndose
- Interfaz trilingüe (EN/PT/ES), local-first, cero dependencias (stdlib Go)

![print](assets/print.png)

## Demo (determinista, sin conexión)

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

## Cómo ejecutarlo

```console
./bin/ara1404 demo
./bin/ara1404 find exemplo/sky.json
./bin/ara1404 serve   # http://127.0.0.1:14040
```

Then open <http://127.0.0.1:14040> — English by default, with PT/ES
selector (preference saved in your browser).

## API local

| Ruta | Descripción |
|---|---|
| `GET /` | Interfaz web trilingüe (EN por defecto, PT, ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1404","porta":14040}` |
| `GET /api/demo` | Resultado de la demo determinista en JSON |
| `POST /api/find` | Cálculo principal con tu JSON |

Example input: [`exemplo/sky.json`](exemplo/sky.json).

## Pruebas

```console
make check
```

## Privacidad

Todo corre en tu máquina: el servidor escucha solo en `127.0.0.1:14040`, sin telemetría, sin CDN y sin llamadas externas. Tus datos nunca salen de la computadora.

## Límites honestos

Modelo de cielo simplificado: tiempo sidéreo aproximado, sin refracción, contaminación lumínica ni brillo lunar. Para planificar y aprender; no sustituye un planetario completo ni efemérides.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
