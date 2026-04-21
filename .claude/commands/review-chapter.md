# Comando: /project:review-chapter

Revisa o capítulo mais recente contra a spec dele e contra os padrões do projeto. Diagnóstico bilateral: encontra problemas, aponta o que está funcionando.

A ordem é proposital: **spec primeiro, depois código, depois narrativa, depois voz**. Gaps de spec são bloqueantes — eles representam drift entre intenção e execução.

---

## Contexto mínimo necessário

1. Leia `STATE.md` — identifique qual capítulo revisar
2. Leia `.claude/specs/cap-[XX].md` — o contrato deste capítulo
3. Leia `docs/forge-capitulo-[XX].md` — o capítulo a revisar
4. Consulte `STYLE.md` apenas se precisar verificar uma regra específica que a spec não cobre

Se a spec não existe (capítulo escrito antes do workflow de spec), sinalize no relatório e faça review apenas contra `STYLE.md` + `STATE.md` — mas recomende gerar a spec retroativa como parte da correção.

---

## Bloco 0 — Conformidade com a spec (bloqueante, primeiro)

Leia `.claude/specs/cap-[XX].md` e percorra cada seção. Para cada item:

**Entrada**
- Abertura sai da frase de transição literal especificada na spec?
- Estado inicial do código assumido pelo capítulo bate com o especificado?

**Conceitos**
- Todos os conceitos listados foram introduzidos?
- Na ordem especificada?
- Cada um precedido do problema motivador especificado?

**Seções mandatórias**
- `## Tente primeiro` presente nos pontos especificados? O que o leitor implementa bate com a spec? Critério de parada presente?
- `## Debug intencional` presente? Quebra é a especificada? Pergunta condutora aparece?
- `## Milestone` presente? Comando + saída esperada + verificações + desafio sem AI conforme spec?
- `## A transição` presente? Planta o desconforto especificado sem revelar a solução? Última frase cria desconforto?

**Código**
- Passos de evolução seguiram o que a spec listou?
- Estado final bate com o especificado (arquivos, tipos, funções, output literal)?

**Não-metas e tradeoffs**
- Nenhum item das não-metas apareceu no capítulo?
- Todos os tradeoffs listados foram nomeados no texto?
- Comparativo Java / DDIA aparecem conforme spec (presente quando marcado, ausente quando "não se aplica")?

Para cada item que falhou → **Gap de spec**. Bloqueante. Anote:
- Localização exata no capítulo (ou "ausente")
- Descrição da divergência
- Resolução proposta: **reescrever trecho** X **OU atualizar a spec com justificativa** (se a divergência é melhoria legítima descoberta durante a escrita)

Gap de spec nunca é observação menor — ou o capítulo muda, ou a spec muda, mas a divergência não pode ficar em silêncio.

---

## Bloco 1 — Código (objetivo, depois da spec)

Para cada bloco de código no capítulo:

**a) Consistência com STATE.md + spec**
O código usa tipos/funções que não existiam no estado inicial (per spec) e que não foram introduzidos _dentro_ deste capítulo? → **alucinação de código**.

**b) Compilabilidade**
Compila no estado em que aparece, considerando o que já foi definido no capítulo?

**c) Evolução visível**
O leitor vê o que mudou em relação ao bloco anterior sem merge mental?

**d) Saída esperada**
Após cada `go run .` / `go test`, a saída está mostrada?

---

## Bloco 2 — Narrativa (em sequência)

**a) Início**
Começa do desconforto plantado pelo anterior (confere com a frase de transição na spec)?

**b) Para cada conceito novo**
O problema veio antes da solução? Existe um momento em que o Forge "sente o problema" antes da solução aparecer? → cada conceito que aparece sem problema: anote.

**c) Desafio ao leitor**
Em algum ponto o texto convida o leitor a prever/tentar antes de continuar? → se nunca, sugira onde inserir.

**d) Milestone**
Comando executável, saída esperada, desafio sem AI? (Mesmo que o Bloco 0 já tenha verificado contra a spec, confira se a execução do Milestone tem qualidade — verificações concretas, não formulárias.)

**e) Transição**
Planta problema sem revelar solução? Última frase cria desconforto?

---

## Bloco 3 — Voz (amostra, não varredura completa)

Revise os dois primeiros parágrafos, um parágrafo do meio e os dois últimos parágrafos antes do Milestone.

- "Você" consistente?
- Uso de "simples" / "apenas" / "trivial" para algo não-trivial?
- Comparativo Java aparecendo onde não ilumina?
- Tom direto ou hedging?

---

## Relatório

```markdown
# Revisão — Capítulo [XX]

## Veredicto

[Uma linha: aprovado / aprovado com ajustes em X / reescrever seção Y / spec ausente — gerar antes de avançar]

## Gaps de spec (Bloco 0 — bloqueantes)

[Cada um: item da spec → localização no capítulo ou "ausente" → divergência → resolução (reescrever trecho OU atualizar spec com justificativa)]

## Problemas críticos (Bloco 1 + estruturais do Bloco 2)

[Cada um: localização exata → descrição → como corrigir]

## Problemas de qualidade

[Cada um: localização → descrição → como corrigir]

## Observações menores

[Lista curta]

## O que está funcionando

[2-3 pontos específicos — revisão é bilateral]
```

**Classificação de severidade:**

- **Gap de spec** — Bloco 0. Sempre bloqueante. Ou o capítulo muda, ou a spec muda.
- **Crítico** — alucinação de código, não compila, capítulo não parte do desconforto anterior, conceito sem problema motivador, Transição ausente ou reveladora.
- **Qualidade** — desafio ao leitor ausente, Milestone sem saída esperada, voz inconsistente, tradeoff não nomeado (mesmo os não listados na spec, se relevantes).
- **Observação** — oportunidade de DDIA não aproveitada, nome de variável fraco, tom ligeiramente off.
