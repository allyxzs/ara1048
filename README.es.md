# ARA 1048 — Guardián del Agua Potable

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Proteja el agua antes de que el riesgo sea una emergencia.

## Qué hace

Puntúa cada fuente de agua en contaminación, sequía, fugas y algas (pesos 35/20/20/25), enciende un semáforo verde/ámbar/rojo por fuente y lista acciones concretas de prevención para los riesgos dominantes. El héroe es una matriz de riesgos, no un gráfico genérico.

![print](assets/print.png)

![chart](assets/grafico.svg)

## Demo determinista

```text
Reservoir North  risk 27.0/100  green
Well East        risk 31.8/100  amber
River Intake     risk 54.8/100  amber
overall 37.9/100 — prevention: inspect intake, algae watch
```

## Cómo ejecutar

```sh
./bin/ara1048 demo
./bin/ara1048 avaliar exemplo/entrada.json
./bin/ara1048 grafico assets/grafico.svg
./bin/ara1048 serve   # http://127.0.0.1:10480
./bin/ara1048 --version
```

La interfaz web es completa en inglés, portugués y español (selector EN/PT/ES, preferencia guardada en localStorage, inglés por defecto).

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1048","porta":10480}`
- `GET /api/demo`
- `POST /api/risks` with the JSON shape of `exemplo/entrada.json`

## Pruebas

```sh
make check
```

Verificación en carpeta limpia: copie la carpeta a otro lugar y ejecute `make check` (pruebas, diff del gráfico, demo y comando principal en el ejemplo). Tests also cover the three UI languages (same i18n keys in EN/PT/ES, selector, saved preference) and the three linked READMEs.

## Privacidad

Local y privado: escucha solo en `127.0.0.1`, sin red externa, sin CDN, sin telemetría, solo biblioteca estándar, cero dependencias. Los datos de la demo son ficticios y fijos.

## Límites honestos

Solo apoyo a la decisión: las puntuaciones vienen de los números escritos, no de análisis de laboratorio. No certifica el agua como potable ni sustituye a la empresa de agua, la vigilancia sanitaria o las pruebas oficiales.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
