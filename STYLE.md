# STYLE.md — Padrão de voz, qualidade e framework de aprendizado

> Consulte quando precisar verificar um padrão. Não leia preventivamente.

---

## Voz

"Você" sempre. Direto, sem condescendência. Tradeoffs admitidos. Limitações antecipadas antes que o leitor perceba.

**Tom de referência:**
- "Isso parece pouco. É pouco. Mas é o único jeito honesto de começar."
- "Existe tradeoff? Sim." — seguido da resposta direta.
- "Quando *não* usar X?" — antecipa a objeção do leitor.

---

## Estrutura mandatória por capítulo

```
Abertura (do desconforto anterior)
  ↓
Problema no Forge
  ↓
## Tente primeiro        ← 80% do aprendizado vive aqui
  ↓
Solução + fundamento
  ↓
## Debug intencional     ← AI-proof skill
  ↓
[próximo conceito se houver — repete o ciclo]
  ↓
## Milestone             ← accountability
  ↓
## A transição           ← próximo desconforto
```

---

## Padrões de escrita

### Problema antes da solução
Mostre o código ruim, nomeie o problema, deixe o desconforto existir. Só então resolva.

### Tente primeiro (enforça princípios 01 e 03 do framework)
Antes de qualquer código solução:

```
## Tente primeiro

[O que implementar — específico no QUÊ, vago no COMO]

Não precisa funcionar perfeitamente. Anote onde travar.

---
[solução após a linha]
```

### Debug intencional (enforça princípio 03 do framework)
Uma vez por capítulo, após o conceito central:

```
## Debug intencional

Faça esta modificação: [instrução específica de quebra]

Rode `go run .`. O que acontece?

[pergunta sobre o comportamento]

Agora corrija.
```

### Desafio sem AI no Milestone (enforça princípios 01 e 04)
Sempre o último item do Milestone:
> "Implemente [X] sem consultar Claude, sem pesquisar. Só o que foi construído aqui. Se travar, anote onde."

### Comparativo Java
Só quando a diferença muda como o leitor escreve código. Formato:
> "Em Java, [como faz]. Em Go, [como faz]. [Por que essa diferença existe]."

### Tradeoff honesto
Após cada padrão:
> "Existe tradeoff? Sim. [custo concreto]. Para [contexto X]: irrelevante. Para [contexto Y]: aparece."
> "Quando *não* usar: [contexto específico]."

---

## Código

| Regra | Detalhe |
|-------|---------|
| Compila sempre | No estado em que aparece |
| Evolução visível | O leitor vê o que mudou, sem merge mental |
| Saída explícita | Após `go run .`, mostra o terminal |
| Consistência | Nunca cite tipo/função ausente do STATE.md |
| Comentários | Só onde o *motivo* não é óbvio |

---

## Seção Milestone

```markdown
## Milestone

**Rode agora — sem pular:**
go run .

Saída esperada:
[saída exata]

**Confirme:**
- [ ] O código rodou
- [ ] Você consegue explicar [conceito X] sem olhar
- [ ] Você entende por que [decisão de design Y] existe

**Desafio sem AI:**
[Implementar algo novo com o que foi aprendido — verificável, sem conhecimento futuro]

Quando terminar, rode `/project:checkpoint`.
```

---

## Seção A transição

```markdown
## A transição

[Consolida sem resumir — 1-2 parágrafos]

[Planta o próximo problema — sem revelar a solução]

[Última frase: curta, desconforto genuíno]
```

---

## Proibido

- "Simples" / "apenas" / "trivial" para algo não-trivial
- Solução antes do `## Tente primeiro`
- Código que não compila
- Conceito sem problema que o motive
- Capítulo sem `## Debug intencional`
- Milestone sem desafio sem AI e sem `go run .` com saída esperada
- Listas de conceitos no início do capítulo

---

## Conexão DDIA

Máximo uma por capítulo, integrada naturalmente no texto:
> "Você acabou de implementar o que o Kleppmann chama de [X] no Capítulo [N]. Se você ler aquela seção agora, vai reconhecer o problema porque você o viveu."