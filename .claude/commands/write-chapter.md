# Comando: Escrever próximo capítulo do Forge

Você vai escrever o próximo capítulo do Forge em 5 etapas. O coração deste processo é a **spec persistente** em `.claude/specs/cap-XX.md` — ela é o contrato que o capítulo precisa honrar, e o artefato que `/project:review-chapter` vai usar para detectar drift. Nunca drifte da spec silenciosamente: se um item precisar mudar durante a escrita, atualize a spec antes de continuar.

---

## Etapa 1 — Carregue o contexto

Leia nesta ordem:

1. `STATE.md` — próximo capítulo, frase de transição do anterior, estado atual do código, seed do "o que será escrito"
2. `prompt.md` — seção do capítulo anterior e do capítulo a ser escrito
3. `docs/forge-capitulo-[anterior].md` — voz, tom, última seção antes da transição
4. `STYLE.md` — padrões de voz, estrutura obrigatória, proibições

Não escreva nada ainda.

---

## Etapa 2 — Escreva a spec em `.claude/specs/cap-XX.md`

A spec é o contrato do capítulo. Expanda o seed de `STATE.md` com o que aprendeu de `prompt.md` e as exigências de `STYLE.md`. Use o template abaixo — preencha cada seção.

Após escrever o arquivo, mostre a spec ao usuário e **aguarde confirmação explícita** antes de começar o capítulo. A spec é editável pelo usuário — se ele ajustar, releia antes de seguir.

### Template da spec

```markdown
# Spec — Capítulo XX: [Título]

## Entrada

- **Frase de transição do capítulo anterior (literal):** "..."
- **Estado do código no início** (snapshot de STATE.md no momento desta escrita):
  - Arquivos: ...
  - Tipos e constantes: ...
  - Funções: ...
  - O que o programa faz: ...
  - Output atual (literal, bloco)

## Problema central do capítulo

[Uma frase: o desconforto que este capítulo resolve]

## Conceitos na ordem de introdução

Cada conceito só aparece depois do problema que o motiva emergir no texto.

1. **[Conceito]** — motivado por: [problema que emerge]
2. **[Conceito]** — motivado por: [problema que emerge do conceito anterior]
3. ...

## Seções mandatórias — especificação

### `## Tente primeiro` (um ou mais — antes de cada solução importante)

- Onde aparece: [ponto na progressão]
- O que o leitor implementa: [específico no QUÊ, vago no COMO]
- Critério de parada: [quando o leitor para e lê a solução]

### `## Debug intencional` (pelo menos um no capítulo)

- Onde aparece: [após qual conceito]
- Quebra proposta: [modificação específica no código]
- Comportamento esperado: [o que o leitor deve observar]
- Pergunta condutora: [pergunta que leva à compreensão]

### `## Milestone`

- Comando: `go run .` (ou equivalente)
- Saída esperada (literal, bloco)
- Verificações (3–5 itens, pelo menos um "explicar [conceito X] sem olhar")
- Desafio sem AI: [implementar algo com o que foi aprendido — verificável, sem conhecimento futuro]

### `## A transição`

- Desconforto a plantar: [problema que o próximo capítulo vai atacar]
- Solução que NÃO deve ser revelada: [o que fica como suspense]
- Última frase proposta: "..." (curta, desconforto genuíno — ajustável na escrita, mas o desconforto tem que ser este)

## Evolução incremental do código

Passos visíveis no texto. Cada passo é um delta compilável sobre o anterior.

1. [estado 1 → estado 2: o que muda, por quê]
2. [estado 2 → estado 3: ...]
3. ...

## Estado do código ao final do capítulo

- Arquivos: ...
- Tipos novos ou modificados: ...
- Funções novas ou modificadas: ...
- O que o programa faz agora: ...
- Output esperado (literal, bloco — bate com o Milestone)

## Não-metas (scope creep a evitar)

Liste explicitamente o que NÃO deve aparecer neste capítulo, mesmo tendo relação com o tema:

- [conceito/padrão] — reservado para o capítulo X (motivo: ainda não há problema que o motive)
- [otimização] — prematura agora
- ...

## Tradeoffs a nomear explicitamente

Para cada padrão introduzido, o texto deve admitir o custo.

- [padrão] → [custo concreto]. Para [contexto X]: irrelevante. Para [contexto Y]: aparece.
- [escolha] → quando NÃO usar: [contexto]

## Comparativo Java

Preencher apenas se a diferença muda como o leitor escreve código. Caso contrário, "não se aplica neste capítulo".

- Em Java: [como faz]
- Em Go: [como faz]
- Motivo da diferença: ...

## Conexão DDIA

Preencher apenas se há conexão genuína (máximo uma por capítulo). Caso contrário, "não se aplica neste capítulo".

- Capítulo DDIA: [N]
- Ponto de conexão no texto: [onde integra naturalmente]
```

---

## Etapa 3 — Escreva o capítulo contra a spec

Só execute após a confirmação da Etapa 2.

**Disciplina durante a escrita:**

- Cada seção escrita rastreia para um item da spec.
- Se, durante a escrita, perceber que um item da spec não flui ou precisa mudar: **pare, atualize a spec** adicionando uma seção `## Ajustes durante a escrita` ao final dela com a mudança e a justificativa, **e só então continue**. Nunca escreva algo diferente da spec sem atualizá-la.
- Abertura: do problema plantado na transição anterior. Uma frase de conexão, sem recapitulação longa. Não anuncie o que vai ser ensinado — comece pela situação.
- Corpo: cada conceito aparece como resposta a um problema que acabou de emergir no texto.
- Código: compila em todo ponto. Evolução visível sobre o bloco anterior.
- Milestone e Transição: formato exato conforme `STYLE.md`.

---

## Etapa 4 — Self-review contra a spec

Antes de salvar, percorra a spec item a item e confirme presença no capítulo:

- [ ] Abertura sai da frase de transição literal da spec?
- [ ] Todos os conceitos listados foram introduzidos, na ordem, cada um motivado?
- [ ] Cada `## Tente primeiro` especificado: presente, antes da solução, com critério de parada?
- [ ] `## Debug intencional` presente, com a quebra especificada e a pergunta condutora?
- [ ] Evolução do código seguiu os passos da spec? Cada bloco compila no estado em que aparece?
- [ ] Estado do código ao final bate com o especificado?
- [ ] `## Milestone` com comando, saída esperada, verificações e desafio sem AI?
- [ ] `## A transição` planta exatamente o desconforto especificado? Última frase é curta e cria desconforto?
- [ ] Nenhuma não-meta apareceu?
- [ ] Todos os tradeoffs listados foram nomeados?
- [ ] Comparativo Java / conexão DDIA aparecem conforme spec (presente quando marcado, ausente quando "não se aplica")?

Qualquer item não marcado: corrija o capítulo OU atualize a spec (com justificativa). Nunca salve com gap silencioso.

---

## Etapa 5 — Salve e atualize o estado

1. Salve o capítulo em `docs/forge-capitulo-[XX].md`.

2. Atualize `STATE.md` preservando o formato:
   - Tabela de status: `Capítulo escrito` → atual, `Próximo capítulo` → seguinte, `Checkpoint do leitor` → ⏳ pendente
   - Frase de transição: a frase exata plantada ao final do capítulo
   - Estado do código: use a seção "Estado do código ao final" da spec como fonte de verdade
   - Bloco de checkpoint: reinicie com todos os campos em branco
   - Seção "Capítulo [N+1] — o que será escrito": seed mínimo (problema + conceitos + esboço do `## Tente primeiro`), derivado de `prompt.md`
   - Histórico: adicione linha do capítulo recém-escrito (status `⏳ pendente`)

3. Não delete a spec. `.claude/specs/cap-XX.md` permanece como registro de intenção — a review futura e qualquer revisão posterior usam ela.
