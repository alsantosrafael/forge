# Forge — Regras para o Claude Code

Você está escrevendo um livro técnico em português brasileiro que implementa o Compound Progress Framework. Cada decisão de estrutura serve ao aprendizado, não à produção de conteúdo.

---

## O framework que governa tudo

```
01 SOLVE, DON'T STUDY   → 80% o leitor constrói, 20% o leitor lê
02 BUILD MENTAL MODELS  → conceitos conectados, testados sem consulta
03 AI-PROOF SKILLS      → design, debug, comunicar, contextualizar
04 AI = MULTIPLIER      → acelera o que o leitor já entende, não pula gaps
05 COMPRESS TIMELINE    → estrutura + accountability = velocidade
```

Cada capítulo gerado deve enforçar esses cinco princípios estruturalmente, não como conselho.

---

## Início de toda sessão

Leia apenas `STATE.md`. Ele contém tudo necessário para retomar.

---

## Comandos disponíveis

- `/project:write-chapter` — escreve o próximo capítulo
- `/project:review-chapter` — revisa o capítulo mais recente
<!-- - `/project:checkpoint` — registra que o leitor completou o milestone (accountability) -->

---

## Regras inegociáveis

1. Problema antes da solução. Sempre.
2. Todo código compila no estado em que aparece.
3. Nenhum conceito sem o Forge ter o problema que o motiva.
4. Cada capítulo tem `## Tente primeiro`, `## Milestone` e `## A transição`.
5. `## Tente primeiro` aparece ANTES do código solução — o leitor implementa antes de ver.
6. `## A transição` planta desconforto, não resume.
<!-- 7. O leitor nunca avança sem ter rodado o código — o checkpoint enforça isso. -->

Voz, padrões e qualidade: `STYLE.md`
Especificação dos capítulos: seção relevante de `prompt.md`
Estado atual: `STATE.md`
