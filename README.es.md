# ARA 1116 · Guía de Salud Mental

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![ARA 1116 Guía de Salud Mental demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1116 logo" width="96" align="left">

**Tarjetas de orientación en lenguaje simple bajo un faro sereno — comprensión primero, nunca diagnóstico.**

ARA 1116 orienta con lenguaje simple sobre salud mental: ocho tarjetas en lenguaje simple (estrés, sueño, sentimientos de ansiedad, ánimo bajo, duelo, enfoque, relaciones y pedir ayuda), cada una con explicación suave, un paso pequeño y cuándo buscar apoyo profesional. Elige temas, nivel de lectura (simple o estándar) y los minutos que tienes; crea un paquete de guía que cabe en tu tiempo, siempre incluyendo la tarjeta de pedir ayuda, y pospone el resto con honestidad. La página es un faro sereno lavanda/azul marino con tarjetas de orientación. Todo se ejecuta en tu máquina: sin cuenta, sin telemetría, sin red externa, cero dependencias (solo biblioteca estándar de Go).

<br clear="left">

![Página trilingüe](assets/print.png)

## Qué hace

- **Ocho tarjetas en lenguaje simple** — estrés, sueño, ansiedad, ánimo bajo, duelo, enfoque, relaciones y pedir ayuda — explicación, paso pequeño, cuándo buscar apoyo.
- **Paquete que cabe en tu tiempo** — temas + nivel de lectura + minutos entran; tarjetas incluidas, posposiciones honestas y estimación de lectura salen.
- **Seguridad por construcción** — la tarjeta de pedir ayuda siempre se incluye, incluso sobre el presupuesto; la orientación de crisis siempre está visible.
- **Página faro** — panel lavanda/azul marino con haz que barre, píldoras de temas y tarjetas que se filtran a tu paquete.
- **Interfaz trilingüe** — UI completa en inglés (predeterminado), portugués y español — cada tarjeta totalmente traducida — con selector y preferencia guardada.

![Gráfico generado por el agente](assets/grafico.svg)

## Ejemplo real (demo determinista)

```console
$ ./bin/ara1116 demo
ARA 1116 Mental Health Guide — demo (fictional pack) (2026-12-17)
Cards included: 4 · saved for later: 0 · reading ~3 min · level standard
  - card_asking_help ~50s (included)
  - card_stress ~44s (included)
  - card_sleep ~40s (included)
  - card_anxiety ~43s (included)
Plain-language guidance only — not therapy, diagnosis or crisis care.
If you ever feel you might act on thoughts of harming yourself, or you feel unsafe, please reach out right now: contact your local emergency services, go to the nearest emergency department, or talk to a trusted person or a qualified mental-health professional. You deserve support, and help exists in every country — this guide cannot provide it.
```

Analiza tu propia entrada desde un archivo JSON (ver `exemplo/topicos.json`):

```console
$ ./bin/ara1116 guide exemplo/topicos.json
```

## Cómo ejecutarlo

```console
$ ./bin/ara1116 serve
```

Luego abre http://127.0.0.1:11160 — interfaz completa en inglés (predeterminado), portugués y español, con selector EN/PT/ES visible y preferencia guardada en `localStorage`.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1116","porta":11160}`
- `GET /api/demo` → guide pack for the fictional demo topics
- `POST /api/guide` → `{"topics":["stress","sleep"],"level":"simple","minutes":10}` (topics also accepts a comma string)

## Pruebas

```console
$ go test ./... -count=1
$ make check
```

## Privacidad

Todo se ejecuta localmente en `127.0.0.1:11160`. Sin cuenta, sin telemetría, sin red externa, sin CDN, cero dependencias (solo biblioteca estándar de Go). Tus datos nunca salen de tu máquina.

## Límites honestos

**Esta guía no es terapia, diagnóstico, tratamiento ni atención de crisis, y no puede decir qué está pasando en tu caso específico.** Explica experiencias comunes en lenguaje simple para que las conversaciones con profesionales y personas de confianza empiecen más fácil. Si alguna vez sientes que podrías actuar sobre pensamientos de hacerte daño, o te sientes inseguro, busca ayuda ahora: contacta a los servicios de emergencia locales, ve al servicio de urgencias más cercano o habla con una persona de confianza o un profesional de salud mental calificado. Mereces apoyo, y existe ayuda en todos los países — esta guía no puede proporcionarla.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
