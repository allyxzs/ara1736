# ARA 1736 · Softball Lineup Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Monte a ordem de rebatida e confira cada luva no diamante.

## O que faz

Planejador de escalação, posições e ordem de rebatida de softball — Go, local-first, trilingual interface (EN/PT/ES, English by default, preference saved in localStorage), dark premium UI: lineup card dugout (accent `#fb923c`).

## Demo (offline, determinística)

```console
$ ./bin/ara1736 demo
{
  "agent": "ara1736",
  "headline": "Leadoff Fabi, cleanup Iris, 3 on the bench.",
  "metrics": {
    "m1": "52.3",
    "m2": "9/9",
    "m3": "3"
  },
```

Input example ([exemplo/equipe.json](exemplo/equipe.json)):

```json
{
 "players": [
  {
   "name": "Ana",
   "pos": "P",
   "obp": 0.31,
   "slg": 0.38,
   "speed": 5,
   "defense": 9
  },
  {
   "name": "Bia",
   "pos": "C",
   "obp": 0.36,
   "slg": 0.52,
   "speed": 4,
   "defense": 9
  },
  {
   "name": "Cris",
   "pos": "1B",
   "obp": 0.39,
   "slg": 0.61,
   "speed": 3,
   "defense": 7
  },
  {
   "name": "Duda",
   "pos": "2B",
   "obp": 0.42,
   "slg": 0.44,
   "speed": 9,
   "defense": 8
  },
  {
   "name": "Eva",
   "pos": "3B",
   "obp": 0.35,
   "slg": 0.55,
   "speed": 5,
   "defense": 8
  },
  {
   "name": "Fabi",
   "pos": "SS",
   "obp": 0.4,
   "slg": 0.47,
   "speed": 10,
   "defense": 10
  },
  {
   "name": "Gabi",
   "pos": "LF",
   "obp": 0.33,
   "slg": 0.49,
   "speed": 7,
   "defense": 6
  },
  {
   "name": "Hana",
   "pos": "CF",
   "obp": 0.38,
   "slg": 0.46,
   "speed": 10,
   "defense": 9
  },
  {
   "name": "Iris",
   "pos": "RF",
   "obp": 0.34,
   "slg": 0.58,
   "speed": 6,
   "defense": 7
  },
  {
   "name": "Ju",
   "pos": "SS",
   "obp": 0.29,
   "slg": 0.35,
   "speed": 8,
   "defense": 7
  },
  {
   "name": "Kika",
   "pos": "CF",
   "obp": 0.3,
   "slg": 0.4,
   "speed": 9,
   "defense": 6
  },
  {
   "name": "Lara",
   "pos": "1B",
   "obp": 0.27,
   "slg": 0.33,
   "speed": 4,
   "defense": 6
  }
 ]
}
```

```console
$ ./bin/ara1736 plan exemplo/equipe.json
```

Pontuação = 60·OBP + 25·SLG + 1,5·velocidade + defesa (velocidade/defesa 0–10). A melhor de cada uma das 9 posições é titular; a ordem classifica as titulares pela pontuação, com a melhor combinação OBP+velocidade abrindo.

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

Zero dependências, só biblioteca padrão. O servidor escuta **somente** em `127.0.0.1:17360`.

```console
make demo      # deterministic offline demo
make serve     # http://127.0.0.1:17360/
make check     # tests + deterministic chart diff
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1736","porta":17360}`
- `GET /api/demo` → demo result JSON
- `POST /api/plan` → analysis JSON (`metrics`, `rows`, `warnings`)

## Testes

`make check` runs the full suite (core math, validation, deterministic demo/chart, trilingual UI dictionaries with identical keys, README links) in a clean copy.

## Privacidade

Tudo roda localmente: sem nuvem, sem CDN, sem telemetria, sem chamadas externas. Seus dados nunca saem da sua máquina.

## Limites honestos

Apoio de planejamento com fórmulas fixas e documentadas e dados fictícios de demo (data de referência 2026-12-18). Não substitui treinador, regras oficiais da federação nem orientação médica — pare e procure cuidado profissional se sentir dor. Confira regras oficiais de placar/handicap na sua federação.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
