# ARA 1832 · Passeio Fotográfico Planejado

[English](README.md) · **Português** · [Español](README.es.md)

![ARA 1832 demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1832 logo" width="96" align="left">

**Caminhada fotográfica na hora dourada: cada ponto cronometrado contra o pôr do sol, a luz e o movimento.**

<br clear="left">

![ARA 1832 interface](assets/print.png)

## O que faz

- **Cronometragem da hora dourada** — cada ponto pontuado contra seu deslocamento ideal do pôr do sol.
- **Luz e multidão** — qualidade da luz, tolerância a multidão e proibição de tripé por ponto.
- **Destaque visor** — cantos de enquadramento, foco e ponto REC sobre a crista do pôr do sol.
- **Trilingual interface** — English (default), Portuguese and Spanish, complete in all three, selector + saved preference. / Interface completa em EN/PT/ES. / Interfaz completa en EN/PT/ES.

![Nota por parada, gerada pelo próprio agente](assets/grafico.svg)

## Exemplo real (demo determinística)

```console
$ ./bin/ara1832 demo
ARA 1832 Photography Walk Planner — demo (fictional data) (2026-12-18)
Score: 78.1/100 · Finish 20:08 · Total 148 min
Summary: 18:12–19:32 · 84
Stops:
  17:48→18:03 Old Town Alley (score 66.6) ideal 17:57 · light 72 · crowd 35
  18:13→18:33 Cathedral Steps (score 73.6) ideal 18:27 · light 85 · crowd 80
  18:45→19:05 River Bend Rail (score 87.8) ideal 18:57 · light 95 · crowd 55
  19:14→19:29 Harbor Cranes (score 88.2) ideal 19:17 · light 90 · crowd 30
  19:43→20:08 Lighthouse Point (score 74.4) ideal 19:37 · light 78 · crowd 20
Alert: crowded — Cathedral Steps
Alert: no_tripod — Cathedral Steps
Recommendations: travel_light, stay_blue_hour
```

## Como rodar

```console
./bin/ara1832 demo                      # deterministic offline demo
./bin/ara1832 shoot exemplo/plano.json   # plan your own JSON
./bin/ara1832 grafico assets/grafico.svg
./bin/ara1832 serve                     # http://127.0.0.1:18320
```

Depois abra o endereço `http://127.0.0.1:18320` impresso. A interface é completa em inglês (padrão), português e espanhol, com seletor EN/PT/ES visível e preferência salva em `localStorage`.

## API local

`GET /api/health` → JSON de saúde · `GET /api/demo` → entrada demo + plano · `POST /api/plan` → plano para o seu JSON (mesmo formato de `exemplo/plano.json`).

## Testes

`make check` roda a suíte completa (regras do núcleo, dicionários trilíngues com o mesmo conjunto de chaves, READMEs linkados), confere `assets/grafico.svg` byte a byte contra o comando `grafico` e roda a demo mais o arquivo de exemplo.

## Privacidade

Tudo roda na sua máquina, só em `127.0.0.1`: sem conta, sem telemetria, sem rede externa, zero dependências (só biblioteca padrão). Seus dados nunca saem da máquina.

## Limites honestos

Limites honestos: pôr do sol, luz e movimento são os valores que você informa; clima, nuvens e regras locais (tripés, licenças) podem mudar tudo. Confira a previsão e as regras do local por conta própria.

## Licença

MIT — veja [LICENSE](LICENSE).
