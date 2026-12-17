# ARA 1048 — Drinking Water Guardian

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Protect the water before the risk becomes an emergency.

## What it does

Scores each water source across contamination, drought, leakage and algae (weighted 35/20/20/25), lights a green/amber/red semaphore per source and lists concrete prevention actions for the dominant risks. The hero is a risk matrix, not a generic chart.

![print](assets/print.png)

![chart](assets/grafico.svg)

## Deterministic demo

```text
Reservoir North  risk 27.0/100  green
Well East        risk 31.8/100  amber
River Intake     risk 54.8/100  amber
overall 37.9/100 — prevention: inspect intake, algae watch
```

## Run

```sh
./bin/ara1048 demo
./bin/ara1048 avaliar exemplo/entrada.json
./bin/ara1048 grafico assets/grafico.svg
./bin/ara1048 serve   # http://127.0.0.1:10480
./bin/ara1048 --version
```

The web interface is complete in English, Portuguese and Spanish (EN/PT/ES selector, preference saved in localStorage, English by default).

## Local API

- `GET /api/health` → `{"ok":true,"agente":"ara1048","porta":10480}`
- `GET /api/demo`
- `POST /api/risks` with the JSON shape of `exemplo/entrada.json`

## Tests

```sh
make check
```

Clean-room check: copy the folder elsewhere and run `make check` (tests, chart diff, demo and the main command on the example). Tests also cover the three UI languages (same i18n keys in EN/PT/ES, selector, saved preference) and the three linked READMEs.

## Privacy

Local and private: binds only to `127.0.0.1`, no external network, no CDN, no telemetry, standard library only, zero dependencies. Demo data is fictional and fixed.

## Honest limits

Decision support only: scores come from the numbers you type, not from laboratory analysis. It does not certify water as safe to drink and does not replace the water utility, health surveillance or official testing.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
