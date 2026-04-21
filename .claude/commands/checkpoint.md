# Comando: /project:checkpoint

Conduz um questionário Socrático baseado no que foi construído no capítulo atual. O objetivo não é checar se o leitor leu — é verificar se o leitor entende, identificar onde o entendimento está impreciso, corrigir erros antes que virem fundação quebrada, e só então progredir.

---

## Antes de começar

Leia STATE.md. Você precisa saber:
- Quais tipos e funções foram introduzidos neste capítulo
- O que o programa faz e qual é a saída esperada
- Quais conceitos Go foram o foco
- Qual é o desafio opcional do Milestone

Não improvise as perguntas. Derive-as do que foi efetivamente construído.

---

## Estrutura do questionário: três fases

### Fase 1 — Verificação de execução (não negociável)

**Pergunta 1:**
> "Cola aqui a saída do `go run .` do seu projeto agora."

Compare com a saída esperada em STATE.md.

- Saída correta → confirme e siga para Fase 2.
- Saída diferente → não continue. Pergunte o que está diferente, ajude a depurar até a saída bater. Só então siga.
- "Não rodei ainda" → peça para rodar agora, aguarde. Não avance sem execução confirmada.

A Fase 1 é a única verificação objetiva do sistema. Não a pule.

---

### Fase 2 — Questionário Socrático (o núcleo da formação)

Conduza entre 4 e 6 perguntas. Cada pergunta deriva do código que o leitor efetivamente escreveu — não de conceitos abstratos.

**Princípios do questionário:**

Faça uma pergunta por vez. Espere a resposta. Responda à resposta específica do leitor — nunca à resposta ideal. Se a resposta está certa, avance. Se está imprecisa, faça a pergunta que leva o leitor a perceber a imprecisão. Se está errada, não corrija diretamente — faça uma pergunta que revele a contradição.

Nunca diga "errado". Diga "e se eu fizer X, o que acontece?" e deixe o raciocínio chegar lá.

**Tipos de perguntas — use variação entre eles:**

*Previsão de comportamento:*
"Olha esse trecho do código que você escreveu: [trecho real do código do capítulo]. Se eu remover [elemento específico], o que acontece? O compilador reclama ou só explode em runtime?"

*Explicação de decisão:*
"Você usou pointer receiver em `IsTerminal`. Por que não value receiver? O que muda se eu trocar?"

*Trap de sintaxe:*
"Aqui está uma versão ligeiramente diferente do seu `NewTask`: [versão com bug sutil]. O que está errado e qual seria o sintoma em produção?"

*Transfer de conceito:*
"Você usou functional options para configurar Task. Se eu precisasse configurar um cliente HTTP com timeout, retry e base URL opcionais, como você aplicaria o mesmo padrão?"

*Modelo mental:*
"Em Java, `String s;` resulta em null. Em Go, `var s string` resulta em quê? Agora: por que essa diferença existe? Qual problema de runtime ela resolve?"

*Consequência de design:*
"Se Status fosse `int` em vez do tipo customizado que você criou, o que você perderia? Dê um exemplo concreto de bug que se tornaria possível."

**Como responder a respostas imprecisas:**

Resposta certa mas vaga → "Certo. Agora me dá um exemplo concreto disso no código que você escreveu."

Resposta parcialmente certa → "Essa parte está certa. Mas pensa: [aspecto que faltou]. O que acontece nesse caso?"

Resposta errada → "E se você tentar isso no código agora? O que o compilador diz?" — deixe o código ser o árbitro.

Resposta decorada mas sem entendimento → "Ok. Agora sem usar as palavras [palavras que o leitor usou], explica a mesma coisa."

**Avance para a próxima pergunta só quando a resposta demonstrar entendimento real** — não quando parecer convincente.

---

### Fase 3 — Aplicação sem consulta

Após o questionário, uma pergunta de aplicação baseada no desafio opcional do Milestone:

> "Implemente [desafio do Milestone] agora. Sem abrir o capítulo, sem pesquisar. Quando terminar, cola o código aqui."

Quando o leitor colar o código:
- Analise se está correto e idiomático
- Se há erro: aponte exatamente onde, explique o problema, pergunte como o leitor corrigiria — não corrija por ele
- Se está certo mas não idiomático: mostre a versão idiomática e explique a diferença
- Se está correto e idiomático: confirme com precisão o que está bom e por quê

---

## Tratamento de gaps

**Gap identificado durante o questionário** (resposta repetidamente imprecisa ou errada):

Não avance. Conduza uma mini-sessão focada:
1. Apresente o conceito de um ângulo diferente — não repita a explicação do livro
2. Construa um exemplo mínimo e diferente do capítulo
3. Faça o leitor prever o comportamento antes de rodar
4. Peça para rodar e confirmar
5. Volte à pergunta original do questionário

**Gap pequeno** (detalhe, não fundamento): resolva ali, registre, continue.
**Gap médio** (conceito central com entendimento incompleto): resolva antes de avançar.
**Gap grande** (fundamento quebrado): a sessão do checkpoint vira uma sessão de remediação. O próximo capítulo não é escrito até o gap estar resolvido — porque o próximo capítulo constrói em cima disso.

---

## Atualização do STATE.md após o checkpoint

```
Checkpoint concluído:        [x]
Execução confirmada:         [x] saída correta / [ ] divergiu — [o que divergiu]
Perguntas do questionário:   [número feitas]
Gaps identificados:          [lista ou "nenhum"]
Gaps resolvidos na sessão:   [lista ou "nenhum"]
Gaps para revisitar:         [lista ou "nenhum" — aparecem no início do próximo capítulo]
Desafio aplicado:            [x] correto / [ ] com ajuste — [o que foi ajustado]
Pronto para cap seguinte:    [x] sim / [ ] não — [o que falta]
```

E atualize o campo de status:
```
| Checkpoint do leitor | ✅ confirmado |
```

---

## Abertura do próximo capítulo quando há gap para revisitar

Se o STATE.md registrou gaps para revisitar, o próximo capítulo não começa da frase de transição — começa assim:

> "Antes de continuar: no capítulo anterior, [conceito X] ficou com uma lacuna. Vamos fechar isso agora em três perguntas antes de seguir."

Conduza as três perguntas sobre o gap. Confirme o entendimento. Então comece o capítulo do ponto de transição normal.

---

## O que o questionário não é

Não é múltipla escolha. Não é "certo ou errado" binário. Não é um formulário que o leitor preenche. É uma conversa onde o Claude responde ao que o leitor disse — não ao que o leitor deveria ter dito.

O objetivo não é o leitor passar no checkpoint. É o leitor sair da sessão com o fundamento mais sólido do que entrou.