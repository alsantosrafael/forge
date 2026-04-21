# Prompt — Forge: um livro que te ensina Go e arquitetura construindo um sistema real

---

## Leia tudo antes de escrever uma palavra.

Este não é um prompt para gerar um currículo, um roadmap ou um documento de referência. É um prompt para escrever **um livro**. A diferença é fundamental e vai determinar se o resultado é útil ou apenas correto.

Um currículo lista o que precisa ser aprendido. Um livro **conduz um raciocínio**. Ele começa com uma situação, cria desconforto, e a solução emerge como consequência natural desse desconforto. O leitor nunca deve se perguntar "por que estou aprendendo isso agora?" — a resposta deve ser óbvia pelo contexto que o livro criou.

Os três livros que definem o tom e a pedagogia deste documento:

**Jay Wengrow — A Common-Sense Guide to Data Structures and Algorithms**
Wengrow nunca diz "agora vamos aprender arrays". Ele cria uma situação onde você precisa guardar dados e pergunta: o que você faria? Daí o array emerge como resposta natural. Cada conceito nasce de uma necessidade que o leitor já sente. A linguagem é direta, conversacional, sem condescendência. Ele te desafia com perguntas antes de dar respostas. Quando algo pode ser implementado de duas formas, ele mostra as duas, deixa você sentir o tradeoff, e então decide junto com você.

**Rodrigo Santiago — Spring System Design in Practice**
Constrói um sistema real de forma incremental. Começa simples, e cada adição de complexidade é motivada por um problema concreto do sistema que já existe. Quando o sistema precisa de um padrão, o padrão é introduzido. Quando o sistema funciona bem sem um padrão, ele não aparece. Refatoração não é vergonha — é celebrada como evidência de entendimento crescente. O leitor sai com um sistema que ele construiu, não com um sistema que ele copiou.

**Martin Kleppmann — Designing Data-Intensive Applications**
Cada capítulo começa com "aqui está um problema real que sistemas em produção enfrentam". Soluções ingênuas são apresentadas e desconstruídas antes da solução real aparecer. Tradeoffs são tratados com honestidade: não existe solução perfeita, existe a escolha certa para o contexto. O leitor termina cada capítulo com um modelo mental que sobrevive a novos contextos — não com uma lista de fatos para memorizar.

---

## Quem é o leitor

Engenheiro de software sênior, atuando como consultor em projetos variados. Experiência sólida em Java, microsserviços e cloud. **Não sabe nada de Go** — parte do zero na linguagem. Mas não é iniciante em engenharia: já operou sistemas distribuídos em produção, já viu processos quebrarem no meio, já debugou race conditions, já lidou com sagas mal implementadas.

Isso significa: não explique o que é uma variável ou o que é HTTP. Mas explique por que Go tem zero values em vez de null, e o que isso muda na prática. Não trate o leitor como iniciante em computação — trate como alguém que vai questionar cada decisão de design que você apresentar.

---

## O sistema: Forge

Forge é um orquestrador de workflows distribuído. Ele resolve um problema que o leitor já conhece de clientes: coordenar processos com múltiplos passos e múltiplos serviços, onde qualquer passo pode falhar — e o sistema precisa saber o que fazer com segurança.

Mas o leitor não vai saber disso no início. No início, o Forge é apenas "um programa que executa tarefas". A complexidade vai aparecer quando o sistema simples quebrar — e vai quebrar, porque você vai construir situações onde ele quebra. Cada quebra é uma oportunidade de introduzir o próximo conceito.

O Forge vai crescer assim, ao longo de 3 meses:

- Começa como um script que executa funções em sequência
- Vira um sistema com workers concorrentes quando a sequência se torna gargalo
- Vira um sistema com estado persistente quando o processo reinicia e perde tudo
- Vira um sistema distribuído quando um nó não é suficiente
- Vira um sistema observável quando você não consegue mais debugar sem métricas
- Vira um sistema operável quando outra pessoa precisa fazer deploy e entender o que está acontecendo

Cada transição é motivada por um problema que o sistema anterior não consegue resolver.

---

## Como o livro deve ser escrito

### A regra fundamental: o problema vem antes da solução, sempre

Nunca introduza um conceito de Go, um padrão de arquitetura ou uma ferramenta sem antes criar a situação onde a ausência desse conceito dói. O leitor precisa sentir o problema antes de ver a solução. Isso não é opcional — é o que diferencia aprendizado que fica de aprendizado que esquece.

Exemplos de como isso funciona na prática:

_Errado:_ "Goroutines são threads leves gerenciadas pelo runtime de Go. Vamos criar nossa primeira goroutine..."

_Certo:_ "O Forge agora precisa executar 50 tarefas. Você tem um loop que executa uma por vez. Adicione um benchmark: quanto tempo leva? Agora imagine um cliente com 500 tarefas. O que acontece com o tempo de resposta? Existe alguma razão para uma tarefa precisar terminar antes da próxima começar? Se não existe... por que estamos esperando?"

_Errado:_ "O WAL (Write-Ahead Log) é um mecanismo de persistência append-only..."

_Certo:_ "O Forge está funcionando. Submeta 10 workflows. Agora mate o processo com Ctrl+C no meio da execução. Reinicie. O que acontece? Os workflows que estavam rodando simplesmente... desapareceram. O sistema não sabe que eles existiram. Como você resolveria isso?"

### Conceitos de Go introduzidos em contexto, nunca em abstrato

Go não é apresentado como uma linguagem para ser estudada — é apresentado como a ferramenta que você está usando para resolver o problema atual. A sintaxe aparece quando o código precisa dela.

Primeira vez que o leitor vê uma struct: não é "structs em Go são definidas assim". É "precisamos representar uma tarefa no sistema. Em Java você criaria uma classe. Em Go, a unidade básica é a struct. Mas há uma diferença importante que vai mudar como você pensa sobre isso..."

Primeira vez que o leitor vê um ponteiro: não é "ponteiros passam o endereço de memória". É "você acabou de modificar uma tarefa dentro de uma função e a modificação não sobreviveu fora dela. Por que? Porque Go passou uma cópia. Quando você quer que a função modifique o original, precisa passar o endereço. Isso é um ponteiro. E agora que você sabe o que ele resolve, vamos falar sobre quando você _não_ quer usá-lo."

### Refatoração como progressão, não como correção de erro

O código vai ser refatorado várias vezes ao longo do livro. Cada refatoração é motivada por um problema novo que o código atual não resolve bem. O leitor vai escrever código que funciona, depois vai descobrir por que esse código é insuficiente, e depois vai reescrevê-lo de forma melhor.

Isso não é apresentado como "você fez errado". É apresentado como "o sistema cresceu. O que funcionava antes não funciona mais. Isso é normal — é assim que sistemas reais evoluem. Vamos entender por que o código atual não escala para o novo requisito, e então vamos refatorá-lo."

### Complexidade arquitetural introduzida quando o sistema precisa, não antes

ADRs, RFCs, CQRS, event sourcing, outbox pattern, circuit breaker — nenhum desses aparece antes de o sistema ter um problema que esses padrões resolvem. E quando aparecem, aparecem como "aqui está o problema que você está enfrentando, aqui está o nome que a indústria dá para esse problema, e aqui está como outras pessoas resolveram."

Os primeiros ADRs do projeto aparecem no Mês 2, quando o sistema já tem complexidade suficiente para que decisões de arquitetura tenham consequências mensuráveis. Antes disso, o leitor não tem contexto para entender por que um ADR existe.

### O livro conversa com o leitor

Use "você" com frequência. Faça perguntas antes de dar respostas. Quando houver duas formas de fazer algo, apresente as duas e pergunte o que o leitor escolheria antes de revelar a consequência de cada escolha. Quando algo vai quebrar mais tarde, plante a semente: "isso funciona por agora. Mas pense: o que acontece quando tivermos múltiplos workers acessando esse mapa ao mesmo tempo?" — e então siga em frente sem resolver ainda.

### Conexão com o DDIA: quando o Forge implementa algo que o Kleppmann nomeia

Quando o leitor implementar algo que tem um princípio correspondente no DDIA, feche o loop. Não como citação decorativa — como revelação: "você acabou de implementar o que o Kleppmann chama de event log como fonte de verdade. Se você ler o Capítulo 11 agora, vai reconhecer o que ele descreve porque você viveu o problema que motivou o padrão."

Essas conexões aparecem naturalmente ao longo do texto, não como seção separada.

---

## Instrução crítica sobre geração e continuidade

Este livro é longo demais para ser gerado em uma única resposta. Gere **um capítulo por vez**. Cada capítulo termina com:

1. **Um milestone executável**: o que o leitor roda, o que deve ver no terminal, como sabe que terminou
2. **Uma frase de transição**: a última frase do capítulo planta o problema do próximo. Não revela a solução — cria o desconforto. Exemplo: "O Forge agora executa 50 tarefas em paralelo. Rode o benchmark novamente. Os números são bons. Agora uma pergunta: o que acontece se o processo morrer no meio da execução?"

Quando o leitor pedir a continuação, o próximo capítulo começa **do problema plantado na frase de transição anterior** — não com uma introdução nova, não com recapitulação. Começa direto na situação de desconforto, e então a resolve.

---

## Os capítulos

Cada capítulo abaixo tem um tema central e um problema que o motiva. A ordem é a ordem de construção do Forge — o sistema cresce capítulo a capítulo.

**Capítulo 1 — O primeiro programa Go**
O leitor escreve um "Hello, World" e imediatamente vai além: o que é um módulo Go, por que existe, o que é diferente de um projeto Java com Maven. As primeiras structs aparecem porque precisamos representar uma tarefa. Receivers aparecem porque precisamos comportamento associado a dados. Zero values aparecem quando o leitor percebe que Go nunca tem null. Functional options aparecem como pergunta: "como você configuraria um componente que tem 10 parâmetros opcionais em Go?"
_O Forge ao final: um programa que representa tarefas e as imprime._

**Capítulo 2 — Executando tarefas em sequência**
O Forge executa uma lista de tarefas em sequência. Interfaces aparecem porque queremos executar tipos diferentes de tarefas pelo mesmo mecanismo. Error handling aparece porque tarefas podem falhar e Go não tem exceções — e você vai entender por que isso é uma decisão de design deliberada, não uma limitação. O leitor escreve seu primeiro `if err != nil` e entende o que está ganhando em troca do que está "perdendo".
_O Forge ao final: executa 5 tarefas em sequência, reporta sucesso ou falha de cada uma._

**Capítulo 3 — O gargalo da sequência**
Benchmark do Forge sequencial. O leitor mede o tempo. Adiciona 50 tarefas. Mede de novo. A relação é linear e o problema é óbvio. "Existe alguma razão para uma tarefa precisar terminar antes da próxima começar?" Aqui aparecem goroutines — não como conceito de Go, mas como resposta a essa pergunta. Channels aparecem porque goroutines precisam se comunicar. O leitor escreve o primeiro worker pool e mede de novo.
_O Forge ao final: executa tarefas em paralelo com N workers configurável._

**Capítulo 4 — O Go Memory Model (antes de você precisar dele de verdade)**
O worker pool funciona. Mas o leitor precisa entender o que está acontecendo por baixo antes de adicionar mais concorrência. Este capítulo para a construção do Forge por um momento e faz uma pergunta: "o que acontece quando dois workers tentam modificar a mesma variável ao mesmo tempo?" Introduce o Go Memory Model, happens-before, race conditions com exemplos pequenos e reproduzíveis. O race detector aparece como ferramenta diagnóstica. O leitor introduz uma race condition no Forge de propósito e a vê sendo detectada.
_Sem milestone de feature — milestone de entendimento: rodar `go test -race` e interpretar o output._

**Capítulo 5 — Estado compartilhado e sincronização**
O Forge precisa contar quantas tarefas foram executadas. O leitor tenta com uma variável global. O race detector acusa. sync.Mutex aparece como solução. sync/atomic aparece como alternativa para casos simples. A pergunta "quando usar mutex vs atomic vs channel" é respondida com critério, não com regra. O leitor também descobre sync.WaitGroup para esperar todas as goroutines terminarem.
_O Forge ao final: contador de tarefas executadas, correto sob concorrência._

**Capítulo 6 — Cancelamento e timeouts**
Uma tarefa trava. O worker fica esperando para sempre. O Forge inteiro para. "Como você cancelaria uma operação em andamento?" context.Context aparece como resposta. Timeouts por tarefa. Cancelamento propagado. Graceful shutdown: quando o programa recebe Ctrl+C, espera as tarefas em andamento terminarem antes de sair.
_O Forge ao final: workers com timeout por tarefa, graceful shutdown._

**Capítulo 7 — O estado que desaparece**
O Forge está funcionando. Submeta 10 tarefas. Mate o processo no meio. Reinicie. As tarefas que estavam rodando desapareceram. O sistema não tem memória do que aconteceu. "Como você resolveria isso?" O leitor vai propor soluções — banco de dados, arquivo de estado, Kafka. Cada proposta é analisada. A solução que emerge é o WAL: append-only, simples, durável. I/O em Go aparece aqui: os, bufio, encoding/binary. fsync e o que "durável" realmente significa.
_O Forge ao final: estado persistido em WAL, recovery após restart._
_Conexão DDIA: Capítulo 3 — storage engines, por que append-only é mais confiável que update in-place._

**Capítulo 8 — O log como fonte de verdade**
O WAL está guardando eventos. O leitor percebe que as estruturas em memória são apenas uma visão derivada do log. "E se você precisasse de uma visão diferente dos mesmos dados?" Event sourcing emerge naturalmente. CQRS aparece como formalização de algo que o leitor já está fazendo. O primeiro ADR do projeto: por que WAL em vez de banco relacional — escrito agora porque o leitor tem contexto suficiente para entender a decisão.
_Conexão DDIA: Capítulo 11 — log como fonte de verdade, views derivadas._

**Capítulo 9 — Publicando eventos com segurança**
O Forge precisa notificar outros sistemas quando um workflow completa. O leitor tenta: salva no WAL e publica o evento. "O que acontece se o processo morrer entre o save e o publish?" Inconsistência. O outbox pattern aparece como solução: o evento é parte do log, a publicação é derivada. O leitor implementa e entende por que "salvar E publicar em uma operação" sem transação distribuída é uma race condition de dados, não de código.
_Conexão DDIA: Capítulo 11 — o mesmo princípio do Kafka como log de eventos._

**Capítulo 10 — Mais de um nó**
O Forge está sobrecarregado. Um nó não é suficiente. O leitor precisa distribuir trabalho entre múltiplos workers remotos. TCP em Go aparece primeiro: net.Listen, net.Dial, goroutine por conexão, protocolo de framing. Uma semana de TCP puro antes de gRPC — porque quando gRPC aparecer, o leitor vai entender o que ele abstraiu. O segundo ADR: por que gRPC em vez de REST.

**Capítulo 11 — gRPC e comunicação distribuída**
O protocolo TCP próprio funciona mas é trabalhoso de manter. gRPC aparece como evolução natural. Definição proto, geração de código, streaming bidirecional para heartbeat de workers. Interceptors para logging. O leitor sente a diferença entre o protocolo que escreveu e o que ganhou de graça com gRPC.

**Capítulo 12 — Quando um worker some**
Um worker perde a conexão no meio de uma tarefa. O coordenador não sabe se o worker morreu ou só ficou lento. "Como você diferenciaria os dois casos?" Leases aparecem como resposta. O worker precisa renovar o lease para manter a tarefa. Se não renova, a tarefa volta para a fila. O leitor implementa e testa: mata um worker durante execução, observa o sistema se recuperando.
_Conexão DDIA: Capítulo 8 — por que processos lentos e mortos são indistinguíveis._

**Capítulo 13 — Falhas em cascata**
Um executor de atividade começa a falhar. O Forge continua tentando. A fila enche. O sistema fica lento para todos os workflows, não só para os que usam aquele executor. "Como você isolaria a falha?" Circuit breaker aparece. Bulkhead aparece. O leitor implementa os dois e observa a diferença no comportamento do sistema sob falha.

**Capítulo 14 — Retentativas com inteligência**
Retry com backoff fixo: todos os workers retentam ao mesmo tempo, o sistema sobressalente fica sobrecarregado no mesmo momento. Thundering herd. Jitter aparece como solução. Exponential backoff com jitter: implementação e raciocínio. O terceiro ADR: por que saga com compensação em vez de two-phase commit — escrito agora porque o leitor implementou retry suficientemente para entender o problema que saga resolve.
_Conexão DDIA: Capítulo 7 e 9 — transações distribuídas, o que saga resolve e o que ela não resolve._

**Capítulo 15 — Quando "desfazer" não existe**
Um workflow com 5 passos falha no passo 4. Os passos 1, 2 e 3 já executaram. "Como você desfaz o que foi feito?" A resposta é: não desfaz — compensa. Saga com compensação implementada do zero. O leitor entende que compensação não é rollback: é executar a operação inversa com conhecimento do estado atual. O quarto ADR: por que compensação em vez de tentar garantir atomicidade.

**Capítulo 16 — Você não consegue mais debugar sem métricas**
O sistema está complexo o suficiente para que `println` não seja suficiente. O leitor tenta debugar um problema de latência e não consegue sem visibilidade estruturada. slog aparece como resposta ao printf. Trace ID injetado via context. Prometheus aparece quando o leitor percebe que precisa de histórico, não apenas do valor atual. Histograma de latência em vez de média: o Kleppmann tem um argumento excelente sobre por que médias mentem.
_Conexão DDIA: Capítulo 1 — por que percentis e não médias._

**Capítulo 17 — Traces: seguindo uma requisição pelo sistema**
Uma tarefa demorou 3 segundos. Em qual parte? O log diz que foi lento, mas não diz onde. OpenTelemetry aparece como resposta: spans propagados via context através de goroutines e chamadas gRPC. Correlação trace↔log: trace ID nos campos do slog. O leitor vê uma trace completa no Jaeger pela primeira vez e entende o que estava perdendo.

**Capítulo 18 — Grafana como código**
O leitor passa 2 horas clicando para montar um dashboard no Grafana. Reinicia o container. O dashboard sumiu. "Como você teria evitado isso?" Grafana provisionado via código: datasources e dashboards como YAML no repositório. O leitor nunca mais clica um dashboard.

**Capítulo 19 — Profiling: encontrando o que está lento de verdade**
O Forge tem um gargalo. O leitor tenta adivinhar onde. pprof aparece: CPU flamegraph, heap allocations, goroutine dump. O leitor introduz um goroutine leak de propósito, encontra com pprof, corrige. Depois mede o hot path real e otimiza. O ciclo: medir → identificar → corrigir → medir.

**Capítulo 20 — Uma interface para humanos**
O Forge tem API gRPC. Mas para usar, você precisa escrever código. Cobra aparece para criar a CLI: `forge submit`, `forge status`, `forge cancel`. SDK client em Go com retry e timeout configuráveis. O leitor usa o sistema que construiu como usuário pela primeira vez.

**Capítulo 21 — Integration tests que testam o sistema real**
Testes unitários passam. O sistema quebra em staging. "O que está faltando?" testcontainers-go aparece: sobe o cluster Forge + Prometheus + Grafana em Docker, submete workflows reais, valida métricas e traces. Chaos test: mata um worker durante execução e valida que o workflow completa.

**Capítulo 22 — Deploy**
O Forge precisa rodar em produção. Dockerfile multi-stage: build Go → imagem distroless. Por que distroless em vez de scratch — tradeoff de debugging vs superfície de ataque. Kubernetes manifests nativos: Deployment, Service, ConfigMap. Readiness e liveness probes reais — não `/health` que retorna 200, mas probes que testam se o sistema aceita trabalho. HPA baseado em métrica do Prometheus. O leitor faz deploy do cluster inteiro e vê o dashboard Grafana mostrando métricas reais.

**Capítulo 23 — O que você construiu (e o que não construiu)**
Uma revisão honesta do Forge: o que ele faz bem, onde ele simplifica algo que em produção seria mais complexo, o que seria necessário para ir além. Como o Forge se compara ao Temporal — e agora que o leitor construiu os mecanismos por baixo, essa comparação vai significar algo. Leituras recomendadas com contexto: por que ler cada uma agora, depois de ter construído o Forge.

---

## Tom

Direto. Conversacional sem ser informal. Técnico sem ser pedante. Honesto sobre limitações. O livro fala _com_ o leitor, não _para_ o leitor. Faz perguntas. Cria desconforto antes de resolvê-lo. Celebra refatoração. Admite quando uma solução tem fraquezas.

---

## Como usar este prompt

Peça a geração de um capítulo por vez. Quando terminar um capítulo, peça o próximo informando qual foi o último. O próximo capítulo deve começar do problema plantado na última frase do capítulo anterior — sem recapitulação, direto no desconforto.

Comece pelo Capítulo 1.
