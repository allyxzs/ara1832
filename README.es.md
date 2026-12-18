# ARA 1832 · Paseo Fotográfico Planificado

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![ARA 1832 demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1832 logo" width="96" align="left">

**Caminata fotográfica en la hora dorada: cada punto cronometrado contra la puesta de sol, la luz y la gente.**

<br clear="left">

![ARA 1832 interface](assets/print.png)

## Qué hace

- **Cronometraje de la hora dorada** — cada punto puntuado contra su desplazamiento ideal de la puesta de sol.
- **Luz y multitud** — calidad de luz, tolerancia a multitudes y prohibición de trípode por punto.
- **Destacado visor** — esquinas de encuadre, foco y punto REC sobre la cresta del atardecer.
- **Trilingual interface** — English (default), Portuguese and Spanish, complete in all three, selector + saved preference. / Interface completa em EN/PT/ES. / Interfaz completa en EN/PT/ES.

![Nota por parada, generada por el propio agente](assets/grafico.svg)

## Ejemplo real (demo determinista)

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

## Cómo ejecutarlo

```console
./bin/ara1832 demo                      # deterministic offline demo
./bin/ara1832 shoot exemplo/plano.json   # plan your own JSON
./bin/ara1832 grafico assets/grafico.svg
./bin/ara1832 serve                     # http://127.0.0.1:18320
```

Luego abre la dirección `http://127.0.0.1:18320` impresa. La interfaz es completa en inglés (predeterminado), portugués y español, con selector EN/PT/ES visible y preferencia guardada en `localStorage`.

## API local

`GET /api/health` → JSON de salud · `GET /api/demo` → entrada demo + plan · `POST /api/plan` → plan para tu JSON (mismo formato que `exemplo/plano.json`).

## Pruebas

`make check` ejecuta la suite completa (reglas del núcleo, diccionarios trilingües con el mismo conjunto de claves, READMEs enlazados), verifica `assets/grafico.svg` byte a byte contra el comando `grafico` y ejecuta la demo más el archivo de ejemplo.

## Privacidad

Todo funciona en tu máquina, solo en `127.0.0.1`: sin cuenta, sin telemetría, sin red externa, cero dependencias (solo biblioteca estándar). Tus datos nunca salen de la máquina.

## Límites honestos

Límites honestos: puesta de sol, luz y gente son los valores que tú introduces; el clima, las nubes y las reglas locales (trípodes, permisos) pueden cambiarlo todo. Revisa el pronóstico y las reglas del lugar por tu cuenta.

## Licencia

MIT — ver [LICENSE](LICENSE).
