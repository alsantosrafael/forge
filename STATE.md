# STATE.md — Fonte de verdade do harness

> Lido no início de toda sessão. Suficiente para retomar sem ler mais nada primeiro.
> Atualizado após cada capítulo escrito E após cada checkpoint do leitor.

---

## Status atual

| Campo | Valor |
|-------|-------|
| Capítulo escrito | 02 |
| Checkpoint do leitor | ⏳ pendente |
| Próximo capítulo | 03 |
| Leitor bloqueado? | não |

> **Regra:** o capítulo 03 só é escrito após checkpoint do capítulo 02 confirmado.

---

## Frase de transição do capítulo 02

> "Existe alguma razão para uma task precisar terminar antes da próxima começar?"

O capítulo 03 começa daqui. O Forge executa em sequência — o problema é óbvio, a solução ainda não.

---

## Estado atual do código Forge

**Arquivos:** `main.go` e `executor.go`, raiz do módulo

**Tipos e constantes (main.go):**
```go
type Status string
const (
    StatusPending   Status = "pending"
    StatusRunning   Status = "running"
    StatusCompleted Status = "completed"
    StatusFailed    Status = "failed"
)

type Task struct {
    ID         string
    Name       string
    Status     Status
    Priority   int
    MaxRetries int
    Timeout    time.Duration
}

type TaskOption func(*Task)
```

**Funções (main.go):**
```go
func NewTask(id, name string, opts ...TaskOption) Task
func WithPriority(p int) TaskOption
func WithMaxRetries(n int) TaskOption
func WithTimeout(d time.Duration) TaskOption
func (t *Task) IsTerminal() bool
func runTask(t *Task, executor ActivityExecutor) error
```

**Interface e implementações (executor.go):**
```go
type ActivityExecutor interface {
    Execute(t *Task) error
}

type HTTPExecutor struct { BaseURL string }
type FilesystemExecutor struct { BasePath string }
type TimeoutExecutor struct { After time.Duration }
```

**O que o programa faz:** cria 3 tasks, executa cada uma com um executor diferente, reporta resultado.

**Output atual:**
```
Forge iniciado — 3 tarefas registradas

Executando task-1 (Enviar email de boas-vindas)... ok [230ms]
Executando task-2 (Processar pagamento)... erro: timeout excedido [2s]
Executando task-3 (Gerar relatório diário)... ok [450ms]

Resultado: 2 concluídas, 1 falhou
```

---

## Checkpoint do leitor — capítulo 02

```
Checkpoint concluído:        [ ]
Execução confirmada:         [ ]
Perguntas do questionário:   0
Gaps identificados:          ________________________
Gaps resolvidos na sessão:   ________________________
Gaps para revisitar:         ________________________
Desafio RetryExecutor feito: [ ] sim  [ ] pulei
Pronto para cap seguinte:    [ ]
```

> Preenchido via `/project:checkpoint`. Não edite manualmente.

---

## Capítulo 03 — o que será escrito

**Problema:** o Forge executa tasks em sequência. Uma task lenta bloqueia todas as outras. Existe alguma razão para uma task precisar terminar antes da próxima começar?

**Conceitos (ordem motivada pelo Forge):**
1. Goroutines — não como conceito, mas como resposta à pergunta acima
2. `sync.WaitGroup` — esperar todas as goroutines terminarem
3. Channels — goroutines precisam comunicar resultados
4. Worker pool com N workers configurável

**Seção `## Tente primeiro` do cap 03:**
Antes de mostrar goroutines, o leitor tenta executar as 3 tasks "ao mesmo tempo" — vai querer usar `go func()` instintivamente ou vai perceber que não sabe como. Isso motiva a sintaxe de goroutine.

**Estado do código ao final:**
- `main.go` atualizado: executa tasks em paralelo com N workers
- `executor.go`: sem mudança

**Transição a plantar:** workers concorrentes funcionam. Agora o leitor adiciona um contador de tasks executadas. Dois workers incrementam ao mesmo tempo. O contador fica errado.

---

## Histórico

| Cap | Título | Conceitos Go | Checkpoint |
|-----|--------|-------------|-----------|
| 01 | O primeiro programa Go | struct, zero value, receiver, functional options | ✅ confirmado |
| 02 | Executando tarefas | error como valor, interface, satisfação implícita | ⏳ pendente |

---

## Regra de avanço

```
Capítulo N escrito → leitor completa milestone → /project:checkpoint → capítulo N+1 escrito
```

Nunca escreva o próximo capítulo se o checkpoint do atual está pendente.
Se o leitor reportar gap no checkpoint, o próximo capítulo começa revisitando esse gap — não avança ignorando.