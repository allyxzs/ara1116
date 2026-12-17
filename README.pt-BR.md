# ARA 1116 · Guia de Saúde Mental

[English](README.md) · **Português** · [Español](README.es.md)

![ARA 1116 Guia de Saúde Mental demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1116 logo" width="96" align="left">

**Cartões de orientação em linguagem simples sob um farol sereno — compreensão primeiro, nunca diagnóstico.**

O ARA 1116 orienta com linguagem simples sobre saúde mental: oito cartões em linguagem simples (estresse, sono, sentimentos de ansiedade, humor baixo, luto, foco, relações e pedir ajuda), cada um com explicação gentil, um passo pequeno e quando procurar apoio profissional. Escolha temas, nível de leitura (simples ou padrão) e os minutos que você tem; ele monta um pacote do guia que cabe no seu tempo, sempre incluindo o cartão de pedir ajuda, e adia o resto com honestidade. A página é um farol sereno lavanda/azul-marinho com cartões de orientação. Tudo roda na sua máquina: sem conta, sem telemetria, sem rede externa, zero dependências (só biblioteca padrão do Go).

<br clear="left">

![Página trilíngue](assets/print.png)

## O que faz

- **Oito cartões em linguagem simples** — estresse, sono, ansiedade, humor baixo, luto, foco, relações e pedir ajuda — explicação, passo pequeno, quando procurar apoio.
- **Pacote que cabe no tempo** — temas + nível de leitura + minutos entram; cartões incluídos, adiamentos honestos e estimativa de leitura saem.
- **Segurança por construção** — o cartão de pedir ajuda sempre entra, mesmo acima do orçamento; a orientação de crise está sempre visível.
- **Página farol** — dashboard lavanda/azul-marinho com feixe varrendo, pílulas de temas e cartões que filtram para o seu pacote.
- **Interface trilíngue** — UI completa em inglês (padrão), português e espanhol — cada cartão totalmente traduzido — com seletor e preferência salva.

![Gráfico gerado pelo agente](assets/grafico.svg)

## Exemplo real (demo determinística)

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

Analise sua própria entrada a partir de um arquivo JSON (veja `exemplo/topicos.json`):

```console
$ ./bin/ara1116 guide exemplo/topicos.json
```

## Como rodar

```console
$ ./bin/ara1116 serve
```

Depois abra http://127.0.0.1:11160 — interface completa em inglês (padrão), português e espanhol, com seletor EN/PT/ES visível e preferência salva em `localStorage`.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1116","porta":11160}`
- `GET /api/demo` → guide pack for the fictional demo topics
- `POST /api/guide` → `{"topics":["stress","sleep"],"level":"simple","minutes":10}` (topics also accepts a comma string)

## Testes

```console
$ go test ./... -count=1
$ make check
```

## Privacidade

Tudo roda localmente em `127.0.0.1:11160`. Sem conta, sem telemetria, sem rede externa, sem CDN, zero dependências (só biblioteca padrão do Go). Seus dados nunca saem da sua máquina.

## Limites honestos

**Este guia não é terapia, diagnóstico, tratamento nem cuidado de crise, e não pode dizer o que está acontecendo no seu caso específico.** Ele explica experiências comuns em linguagem simples para conversas com profissionais e pessoas de confiança começarem mais fácil. Se algum dia você sentir que pode agir sobre pensamentos de se machucar, ou se sentir inseguro, procure ajuda agora: contate os serviços de emergência locais, vá ao pronto-socorro mais próximo ou fale com uma pessoa de confiança ou um profissional de saúde mental qualificado. Você merece apoio, e existe ajuda em todos os países — este guia não pode fornecê-la.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
