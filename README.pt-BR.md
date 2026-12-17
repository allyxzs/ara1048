# ARA 1048 — Guardião de Água Potável

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Proteja a água antes que o risco vire emergência.

## O que faz

Pontua cada fonte de água em contaminação, seca, vazamento e algas (pesos 35/20/20/25), acende um semáforo verde/âmbar/vermelho por fonte e lista ações concretas de prevenção para os riscos dominantes. O herói é uma matriz de riscos, não um gráfico genérico.

![print](assets/print.png)

![chart](assets/grafico.svg)

## Demo determinística

```text
Reservoir North  risk 27.0/100  green
Well East        risk 31.8/100  amber
River Intake     risk 54.8/100  amber
overall 37.9/100 — prevention: inspect intake, algae watch
```

## Como rodar

```sh
./bin/ara1048 demo
./bin/ara1048 avaliar exemplo/entrada.json
./bin/ara1048 grafico assets/grafico.svg
./bin/ara1048 serve   # http://127.0.0.1:10480
./bin/ara1048 --version
```

A interface web é completa em inglês, português e espanhol (seletor EN/PT/ES, preferência salva em localStorage, inglês padrão).

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1048","porta":10480}`
- `GET /api/demo`
- `POST /api/risks` with the JSON shape of `exemplo/entrada.json`

## Testes

```sh
make check
```

Verificação em pasta limpa: copie a pasta para outro lugar e rode `make check` (testes, diff do gráfico, demo e comando principal no exemplo). Tests also cover the three UI languages (same i18n keys in EN/PT/ES, selector, saved preference) and the three linked READMEs.

## Privacidade

Local e privado: escuta só em `127.0.0.1`, sem rede externa, sem CDN, sem telemetria, só biblioteca padrão, zero dependências. Os dados da demo são fictícios e fixos.

## Limites honestos

Apoio à decisão apenas: as pontuações vêm dos números digitados, não de análise laboratorial. Não certifica água como potável e não substitui a concessionária, a vigilância sanitária ou testes oficiais.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
