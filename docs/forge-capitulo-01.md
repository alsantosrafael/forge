# Capítulo 1 — O primeiro programa Go

## Antes de qualquer código

Você vai construir o Forge.

O Forge é um orquestrador de workflows distribuído. Se isso não diz muita coisa agora, ótimo. No capítulo final, você vai olhar para trás e reconhecer cada decisão que fez o Forge ser o que ele é. Por enquanto, pense no Forge como um programa que recebe trabalho e garante que ele seja executado — mesmo quando processos morrem, workers desaparecem, redes falham.

Esse é o destino. O começo é outra coisa.

Hoje, o Forge é um programa que representa tarefas. Só isso. Ele não executa nada. Não fala com nenhum outro serviço. Não persiste estado. É apenas um programa Go que cria alguns objetos em memória e os imprime no terminal.

Isso parece pouco. É pouco. Mas é o único jeito honesto de começar um sistema que vai crescer. Se você começa grande, termina com um monstro que funciona por acidente e que você não sabe explicar. Se começa pequeno e deixa cada pedaço de complexidade aparecer quando há um problema real que a motiva, termina com um sistema que você entende em cada linha.

Vamos começar.

## Hello, World — e por que isso já não é trivial

Você provavelmente já escreveu "Hello, World" em alguma linguagem. Em Java é:

```java
public class Main {
    public static void main(String[] args) {
        System.out.println("Hello, World");
    }
}
```

Em Go é:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World")
}
```

Duas coisas para notar antes de rodar.

Primeira: `package main`. Todo arquivo Go pertence a um pacote. Um pacote é uma unidade de código — mais ou menos o que um pacote Java é, mas com uma diferença importante: em Go, um pacote corresponde a um diretório. Todos os arquivos `.go` no mesmo diretório precisam declarar o mesmo pacote. Isso não é convenção, é regra do compilador.

O pacote `main` é especial: ele diz ao compilador que esse pacote vai virar um executável, não uma biblioteca. O ponto de entrada é a função `main()`, sem argumentos e sem retorno. Argumentos de linha de comando existem, mas não entram por aqui — são lidos de `os.Args`. Você vai ver isso mais para frente.

Segunda: `import "fmt"`. O `fmt` é o pacote de formatação da biblioteca padrão — é onde vivem `Println`, `Printf`, `Sprintf` e parentes. O import é explícito, por string, e o compilador é obstinado em dois aspectos: **todo import precisa ser usado** e **todo símbolo usado precisa ser importado**. Um import não utilizado não é warning: é erro de compilação. Uma variável declarada e não usada também. Go é agressivo sobre código morto.

Para rodar, você precisa de um diretório e de um arquivo. Mas antes de criar o arquivo, crie o módulo. Esse é o passo que a maioria das pessoas vindas de Java estranha no começo:

```bash
mkdir forge
cd forge
go mod init github.com/seu-usuario/forge
```

Isso cria um arquivo `go.mod` com o conteúdo:

```
module github.com/seu-usuario/forge

go 1.22
```

## O que é um módulo Go, e por que ele existe

Pare um momento aqui. Em Java, você tem Maven ou Gradle, um `pom.xml` ou `build.gradle`, um groupId e um artifactId, um repositório central (Maven Central), e um sistema de resolução de dependências que cuida de transitividades, conflitos de versão e escopos (compile, test, runtime, provided). É um sistema poderoso — e complexo.

Go fez escolhas diferentes. Um módulo Go é um conjunto de pacotes que são versionados juntos. O módulo é identificado pelo caminho do seu repositório — literalmente `github.com/seu-usuario/forge` é o nome do módulo. Não existe um registro central de pacotes Go. Quando você faz `import "github.com/google/uuid"`, o Go vai buscar diretamente no repositório do GitHub.

A raiz do módulo é o diretório que contém o `go.mod`. Todos os pacotes dentro desse diretório fazem parte do módulo. Dependências externas vão para `go.mod` e suas versões exatas vão para `go.sum` (um arquivo de checksums).

Três coisas que são diferentes de Java e que importam:

1. **Não existe escopo de dependência** (compile/test/runtime). Todas as dependências são uma só categoria. Dependências só de teste costumam ser isoladas em arquivos `_test.go`, e o compilador ignora esses arquivos em builds não-teste — mas não existe um conceito formal equivalente a `<scope>test</scope>`.

2. **Versão única, sempre**. Em Java você pode ter duas versões da mesma biblioteca via classloaders diferentes (e sofrer). Em Go, um módulo tem exatamente uma versão de cada dependência. O sistema de resolução é chamado _minimum version selection_ e é deliberadamente mais simples (e mais previsível) que o do Maven.

3. **O caminho do import é a identidade**. Não existe `groupId` separado do `artifactId`. O nome do módulo é o caminho onde você o publica. Isso significa que renomear um módulo é uma operação não-trivial, e existe um mecanismo específico (`replace` no `go.mod`) para lidar com casos em que você precisa.

Volte ao seu diretório. Crie o arquivo `main.go`:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Forge")
}
```

E rode:

```bash
go run .
```

Você deve ver `Hello, Forge` no terminal. Se não viu, confirme que o `main.go` está na raiz do módulo (o mesmo diretório do `go.mod`) e que o pacote é `main`.

`go run .` compila e executa. `go build` só compila, gerando um binário no diretório atual. `go install` compila e instala o binário em `$GOPATH/bin` (ou `$GOBIN`, se configurado). Para esse capítulo, `go run .` é o que você vai usar.

Isso é o "Hello, World". Agora vamos fazer o que importa.

## O que é uma tarefa?

O Forge vai executar tarefas. Antes de executar qualquer coisa, você precisa representar uma tarefa. Pergunta honesta: o que é uma tarefa, no mínimo?

Tente responder antes de continuar.

Minha resposta: uma tarefa tem um identificador (para você conseguir se referir a ela depois), um nome (para que humanos entendam o que ela faz) e algum estado (porque ela vai ser criada, depois executada, depois terminada — e precisamos saber em qual desses pontos ela está).

Em Java, você criaria uma classe:

```java
public class Task {
    private String id;
    private String name;
    private Status status;
    // getters, setters, construtor, equals, hashCode...
}
```

Em Go, a unidade básica é a `struct`:

```go
type Task struct {
    ID     string
    Name   string
    Status string
}
```

Três diferenças importantes.

**Não existe `class` em Go.** Uma struct é um agregado de campos. Ela não tem construtor. Não tem métodos privados e públicos no sentido Java — visibilidade em Go é definida pela primeira letra do nome: se começa com maiúscula, é exportada (visível fora do pacote); se começa com minúscula, é privada ao pacote. Isso vale para tipos, campos, funções e métodos. `ID` é exportado. `id` não é.

**Campos têm valores padrão previsíveis, sempre.** Em Java, se você não inicializa um campo `String`, ele é `null`. Em Go, se você não inicializa um campo `string`, ele é `""` (string vazia). Um `int` não inicializado é `0`. Um `bool` não inicializado é `false`. Uma struct não inicializada tem todos os campos em seus zero values. Isso é chamado de _zero value_ e é um dos aspectos mais importantes do design de Go. Vamos voltar a isso em alguns parágrafos, porque muda como você escreve código.

**Não há herança.** Go não tem `extends`. Tem composição (embedding), que cobre boa parte dos casos de uso de herança, mas não é a mesma coisa. E tem interfaces, que cobrem o resto — só que as interfaces de Go são estruturalmente tipadas, não nominais. Uma struct não "implementa" uma interface por declaração. Ela implementa uma interface se tem os métodos corretos. Você vai ver isso no próximo capítulo.

Crie uma tarefa no `main`:

```go
package main

import "fmt"

type Task struct {
    ID     string
    Name   string
    Status string
}

func main() {
    t := Task{
        ID:     "task-1",
        Name:   "Enviar email de boas-vindas",
        Status: "pending",
    }
    fmt.Println(t)
}
```

Rode. Você deve ver algo como:

```
{task-1 Enviar email de boas-vindas pending}
```

O `fmt.Println` imprime a struct mostrando os valores dos campos entre chaves. Se quiser ver os nomes dos campos também, use `fmt.Printf("%+v\n", t)` — o `%+v` é o verbo que mostra `campo=valor`.

## Status como string: uma má ideia que você vai corrigir

Espera. `Status` é `string`? Isso significa que você pode fazer:

```go
t := Task{ID: "task-1", Name: "...", Status: "pendng"} // digitou errado
```

E o compilador não reclama. O programa vai rodar. O bug vai aparecer em produção quando alguém filtrar por `pending` e não encontrar essa tarefa.

Em Java você usaria um `enum`:

```java
public enum Status { PENDING, RUNNING, COMPLETED, FAILED }
```

Go não tem enums no mesmo sentido. Mas tem uma ideia equivalente, menos sofisticada e igualmente eficaz:

```go
type Status string

const (
    StatusPending   Status = "pending"
    StatusRunning   Status = "running"
    StatusCompleted Status = "completed"
    StatusFailed    Status = "failed"
)
```

O que aconteceu aqui:

- `type Status string` cria um tipo nomeado baseado em `string`. `Status` é um novo tipo — não é a mesma coisa que `string`, mesmo tendo a mesma representação. O compilador não vai deixar você atribuir uma `string` qualquer a um campo `Status` sem conversão explícita.
- `const (...)` declara um bloco de constantes do tipo `Status`.
- Convenção de nomenclatura: prefixo do tipo seguido do valor. `StatusPending`, não `Pending`. Isso é convenção — Go não tem namespaces dentro de um pacote, então o prefixo evita colisões e torna o uso mais claro.

Agora atualize a struct:

```go
type Task struct {
    ID     string
    Name   string
    Status Status
}
```

E o `main`:

```go
t := Task{
    ID:     "task-1",
    Name:   "Enviar email de boas-vindas",
    Status: StatusPending,
}
```

Se você tentar `Status: "pendng"`, o compilador reclama: `cannot use "pendng" (untyped string constant) as Status value in struct literal`. Typo capturado em tempo de compilação, que é onde você quer capturar typos.

Uma pergunta que vai surgir: "mas e se eu quiser transitar o valor como JSON? `"pending"` é uma string nas bordas do sistema." Boa pergunta. `Status` tem a mesma representação binária de uma `string`, e Go sabe serializá-lo como string em JSON automaticamente (você vai ver isso em um capítulo mais à frente, quando o Forge expuser uma API). O tipo nomeado te dá segurança dentro do código; a serialização nas bordas não sofre.

## Dando comportamento à tarefa

Uma tarefa que só existe como dados é pouco útil. Eventualmente você vai querer perguntar: "essa tarefa está em um estado terminal? Posso removê-la da fila?" Em Java isso seria um método na classe `Task`. Em Go, é uma função com um _receiver_:

```go
func (t Task) IsTerminal() bool {
    return t.Status == StatusCompleted || t.Status == StatusFailed
}
```

Leia assim: "a função `IsTerminal` recebe `t` do tipo `Task`, retorna `bool`". O `(t Task)` antes do nome é o receiver. É o equivalente a um método de instância — `t` é o "this", mas explícito e nomeado.

Isso é bom? Depende de quem você pergunta. Vindo de Java, parece verboso. Mas tem uma vantagem concreta: você sempre vê a qual tipo o método pertence olhando a assinatura. E, mais importante, você decide o nome do receiver. Convenção em Go: receivers são nomeados com 1 ou 2 letras, geralmente a inicial do tipo (`t` para `Task`, `w` para `Worker`). Nada de `this` ou `self`.

Use no `main`:

```go
func main() {
    t := Task{
        ID:     "task-1",
        Name:   "Enviar email de boas-vindas",
        Status: StatusPending,
    }
    fmt.Printf("%+v — terminal? %v\n", t, t.IsTerminal())

    t.Status = StatusCompleted
    fmt.Printf("%+v — terminal? %v\n", t, t.IsTerminal())
}
```

Saída esperada:

```
{ID:task-1 Name:Enviar email de boas-vindas Status:pending} — terminal? false
{ID:task-1 Name:Enviar email de boas-vindas Status:completed} — terminal? true
```

## O receiver que te trai

Agora uma pergunta incômoda. Crie um método que muda o status:

```go
func (t Task) Complete() {
    t.Status = StatusCompleted
}
```

E use:

```go
t := Task{ID: "task-1", Name: "...", Status: StatusPending}
t.Complete()
fmt.Println(t.Status)
```

O que imprime? Pare e pense antes de rodar.

Imprime `pending`.

Por quê? Porque o receiver `(t Task)` recebe uma **cópia** da struct. Dentro de `Complete`, você modificou a cópia. A tarefa original, fora do método, continua igual. Sua modificação morreu quando a função retornou.

Para um desenvolvedor Java, isso é estranho. Em Java, quando você faz `task.complete()`, o método opera sobre o objeto ao qual a referência `task` aponta — e objetos são sempre acessados por referência. Em Go, o comportamento default é por valor: passar um `Task` para uma função significa copiar os campos.

Para modificar a original, você precisa de um _pointer receiver_:

```go
func (t *Task) Complete() {
    t.Status = StatusCompleted
}
```

Aquele `*` antes de `Task` é um ponteiro. Dentro do método, `t` agora aponta para a struct original — modificá-la via `t.Status = ...` modifica a instância fora do método. Uma conveniência sintática importante: você não escreve `(*t).Status`, escreve `t.Status`. O compilador faz o deref automaticamente quando você acessa um campo através de um ponteiro.

Agora o programa imprime `completed`. Como você esperava.

Aqui entra uma pergunta que não é óbvia e não tem resposta universal: **quando usar value receiver e quando usar pointer receiver?**

Algumas heurísticas que funcionam bem no começo:

- Se o método **modifica** a struct, precisa ser pointer receiver. Não tem escolha.
- Se a struct é **grande** (muitos campos, ou campos grandes), pointer receiver evita a cópia. A cópia é barata para structs pequenas, mas para structs com dezenas de campos pode aparecer em profiles.
- Se a struct contém campos que **não devem ser copiados** (um `sync.Mutex`, por exemplo), pointer receiver é obrigatório. Copiar um mutex quebra sua semântica.
- Se você está escrevendo um método que implementa uma interface, o tipo do receiver afeta se `Task` ou `*Task` (ou ambos) satisfazem a interface — voltaremos a isso.
- Se nenhum desses se aplica, value receiver é a opção mais simples e torna explícito que o método não muta nada.

Uma regra prática que funciona: se você já usa pointer receiver para algum método da struct, use pointer receiver para **todos** os métodos da mesma struct. Mistura confunde. Consistência dentro de um tipo é mais importante que otimização linha-a-linha.

Por enquanto, `Task` vai usar pointer receivers — o Forge eventualmente vai mutar tarefas (mudar status, registrar tentativas, gravar timestamps), então é o caminho que vamos seguir.

## O operador `&` e o que acontece com pointer receiver em interfaces

Você acabou de ver que pointer receiver trabalha com a original; value receiver trabalha com uma cópia. Agora vamos ver uma consequência disso que parece sutil, mas que vai aparecer toda vez que você usar interfaces.

Primeiro, o operador `&`.

Quando você escreve `Task{...}`, você cria uma struct — os campos estão ali, na memória, como um bloco de dados. Quando você escreve `&Task{...}`, você cria a mesma struct, mas recebe de volta **o endereço dela** — um ponteiro que diz onde no programa aquela struct está.

Pense assim: `Task{...}` é a caixa. `&Task{...}` é o número do endereço de onde essa caixa está guardada.

```go
t := Task{ID: "task-1", Name: "Enviar email", Status: StatusPending}
// t é a caixa — uma Task por valor

pt := &t
// pt é o endereço da caixa — um *Task (ponteiro para Task)
```

Você também pode criar direto como ponteiro:

```go
pt := &Task{ID: "task-1", Name: "Enviar email", Status: StatusPending}
// pt é *Task desde o começo
```

Os dois chegam ao mesmo lugar. A diferença é que no segundo caso a struct nasce já como ponteiro.

Agora: por que isso importa?

Porque quando você define um método com pointer receiver:

```go
func (t *Task) IsTerminal() bool { ... }
```

Você está dizendo: "esse método pertence ao **endereço** da Task, não à cópia". O compilador registra `IsTerminal` em `*Task` — não em `Task`.

Isso tem uma consequência direta quando você usa interfaces. No próximo capítulo você vai criar uma interface. Imagine uma simples:

```go
type Terminal interface {
    IsTerminal() bool
}
```

Para uma `Task` satisfazer essa interface, ela precisa ter `IsTerminal`. Mas `IsTerminal` está registrado em `*Task`, não em `Task`. Então:

```go
var _ Terminal = &Task{}  // funciona: *Task tem IsTerminal
var _ Terminal = Task{}   // ERRO de compilação: Task does not implement Terminal
```

Por que o compilador não conserta isso sozinho? Porque ele não pode. Se ele pegasse um `Task` por valor (uma cópia) e tentasse chamar um pointer receiver sobre ela, qualquer modificação dentro do método afetaria a cópia — não a original. Isso seria um bug silencioso. O compilador prefere errar em voz alta.

A regra que fecha isso:

> Se todos os métodos de `Task` são pointer receiver, só `*Task` satisfaz interfaces. Use `&task` ou `&Task{...}` quando precisar passar uma `Task` para uma interface.

Quando o compilador disser `Task does not implement AlgumaInterface`, verifique primeiro: você passou `Task` onde deveria ter passado `*Task`? Adicione `&` e o erro some.

## O valor que nunca é nulo

Aqui está um experimento. Declare uma variável do tipo `Task` sem inicializar:

```go
var t Task
fmt.Printf("%+v\n", t)
```

Saída:

```
{ID: Name: Status:}
```

A struct existe. Todos os campos estão em seus zero values: `ID` é string vazia, `Name` é string vazia, `Status` é string vazia (porque `Status` é baseado em `string`).

A struct **não é nil**. Não existe `nil` para uma `Task`. `Task` é um tipo de valor, e valores não podem ser nulos em Go — eles têm um estado zero, mas existem.

Existe `nil` em Go. Mas é limitado: ponteiros podem ser nil, interfaces podem ser nil, slices podem ser nil, maps podem ser nil, channels podem ser nil, funções podem ser nil. Structs, não. Inteiros, não. Strings, não.

Isso soa pequeno. É enorme. Em Java, um campo `status` é uma referência. Sempre que você acessa `task.getStatus().toString()`, precisa considerar: e se `status` for null? Você adiciona um check, ou aceita o NPE. Em Go, a mesma struct tem status em "estado zero". Ele existe. Você pode compará-lo, imprimi-lo, serializá-lo. Ele é `""` — o valor vazio — mas é um valor válido.

Isso muda como você desenha tipos. Em Java, você cria um `Optional<String>` quando quer deixar explícito que o valor pode estar ausente. Em Go, você usa um ponteiro (`*string`) quando precisa distinguir "não tem valor" de "tem o valor vazio". Mas na maioria dos casos, o zero value já é uma resposta semanticamente válida — e você não precisa de um tipo à parte para representar ausência.

O corolário é importante: **desenhe seus tipos para que o zero value seja útil**. Se a tarefa recém-criada tem `Status: ""`, isso é um bug em espera. Em vez disso, faça com que o zero value seja significativo — ou use uma função construtora que garante a inicialização correta:

```go
func NewTask(id, name string) Task {
    return Task{
        ID:     id,
        Name:   name,
        Status: StatusPending,
    }
}
```

Go não tem construtores como Java tem. Convenção: uma função `NewTipo` que retorna o valor (ou o ponteiro) inicializado corretamente. Nada impede você de ignorar a função e criar a struct diretamente — Go confia no programador, não força encapsulamento no nível da linguagem. Cabe a você (e à revisão de código) usar `NewTask` quando for apropriado.

## Quando a struct tem configuração demais

Avance um pouco. Imagine que a `Task` agora tem mais campos — alguns obrigatórios, outros opcionais com defaults sensatos:

```go
type Task struct {
    ID         string
    Name       string
    Status     Status
    Priority   int           // default: 0 (normal)
    MaxRetries int           // default: 3
    Timeout    time.Duration // default: 30s
    Tags       []string      // default: nenhuma
    Metadata   map[string]string
}
```

Em Java, o padrão para isso é um Builder:

```java
Task t = new Task.Builder("task-1", "Enviar email")
    .priority(5)
    .maxRetries(10)
    .build();
```

Em Go, você tem opções. Pode passar tudo no construtor:

```go
func NewTask(id, name string, priority, maxRetries int, timeout time.Duration, tags []string, metadata map[string]string) Task { ... }
```

Péssimo. O chamador precisa passar todos os parâmetros, mesmo os que quer deixar no default. E a ordem é frágil — trocar dois `int`s entre si compila e explode em runtime.

Pode usar uma struct de config:

```go
type TaskConfig struct {
    Priority   int
    MaxRetries int
    Timeout    time.Duration
    Tags       []string
    Metadata   map[string]string
}

func NewTask(id, name string, cfg TaskConfig) Task { ... }
```

Melhor. Agora o chamador preenche só o que quer — os outros campos ficam em zero value. Mas: como você diferencia "o chamador quis `MaxRetries: 0`" de "o chamador não passou `MaxRetries` e quer o default"? Com a struct direta, não dá. Você precisaria de ponteiros (`*int`) ou precisaria definir que o zero value **é** o default aceito.

Existe um padrão que resolve isso elegantemente em Go, chamado **functional options**. A ideia é: `NewTask` aceita uma lista variádica de funções que configuram o objeto.

```go
type TaskOption func(*Task)

func WithPriority(p int) TaskOption {
    return func(t *Task) { t.Priority = p }
}

func WithMaxRetries(n int) TaskOption {
    return func(t *Task) { t.MaxRetries = n }
}

func WithTimeout(d time.Duration) TaskOption {
    return func(t *Task) { t.Timeout = d }
}

func NewTask(id, name string, opts ...TaskOption) Task {
    t := Task{
        ID:         id,
        Name:       name,
        Status:     StatusPending,
        MaxRetries: 3,
        Timeout:    30 * time.Second,
    }
    for _, opt := range opts {
        opt(&t)
    }
    return t
}
```

Uso:

```go
t1 := NewTask("task-1", "Enviar email")
t2 := NewTask("task-2", "Processar pagamento",
    WithPriority(10),
    WithMaxRetries(5),
    WithTimeout(2*time.Minute),
)
```

Notas:

- `opts ...TaskOption` é um parâmetro variádico. Dentro da função, `opts` é uma `[]TaskOption`. Da chamada, o usuário passa zero ou mais argumentos.
- Cada `WithXxx` retorna uma `TaskOption` — ou seja, uma função que recebe `*Task` e o modifica.
- A ordem das opções não importa (exceto se duas configurarem o mesmo campo — aí vale a última).
- Defaults ficam no corpo de `NewTask`, não na struct. Se você quiser mudar o default, muda em um lugar só.

Este padrão é espalhado em código Go idiomático. Bibliotecas como `gRPC`, `zap` e `redis/go-redis` usam massivamente. É o equivalente funcional do Builder do Java, e uma vez que você se acostuma, a sintaxe fica fluida.

Existe tradeoff? Sim. Functional options adiciona indireção — cada opção é uma closure. Para objetos criados milhares de vezes por segundo, isso pode aparecer em benchmarks. Para código de configuração normal (criar uma tarefa, configurar um cliente HTTP), é irrelevante.

Quando _não_ usar functional options? Quando a struct tem poucas opções e todas são simples — aí `TaskConfig` passado diretamente é menos código para escrever e ler. Functional options brilham quando há muitas opções, vários defaults, e possibilidade de extensão futura.

## O primeiro Forge

Reúna tudo. Seu `main.go` deve estar assim:

```go
package main

import (
    "fmt"
    "time"
)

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

func WithPriority(p int) TaskOption {
    return func(t *Task) { t.Priority = p }
}

func WithMaxRetries(n int) TaskOption {
    return func(t *Task) { t.MaxRetries = n }
}

func WithTimeout(d time.Duration) TaskOption {
    return func(t *Task) { t.Timeout = d }
}

func NewTask(id, name string, opts ...TaskOption) Task {
    t := Task{
        ID:         id,
        Name:       name,
        Status:     StatusPending,
        MaxRetries: 3,
        Timeout:    30 * time.Second,
    }
    for _, opt := range opts {
        opt(&t)
    }
    return t
}

func (t *Task) IsTerminal() bool {
    return t.Status == StatusCompleted || t.Status == StatusFailed
}

func main() {
    tasks := []Task{
        NewTask("task-1", "Enviar email de boas-vindas"),
        NewTask("task-2", "Processar pagamento",
            WithPriority(10),
            WithMaxRetries(5),
            WithTimeout(2*time.Minute),
        ),
        NewTask("task-3", "Gerar relatório diário",
            WithTimeout(5*time.Minute),
        ),
    }

    fmt.Printf("Forge iniciado — %d tarefas registradas\n\n", len(tasks))
    for _, t := range tasks {
        fmt.Printf("  [%s] %-35s status=%s prioridade=%d timeout=%v\n",
            t.ID, t.Name, t.Status, t.Priority, t.Timeout)
    }
}
```

Rode:

```bash
go run .
```

Saída esperada:

```
Forge iniciado — 3 tarefas registradas

  [task-1] Enviar email de boas-vindas        status=pending prioridade=0 timeout=30s
  [task-2] Processar pagamento                status=pending prioridade=10 timeout=2m0s
  [task-3] Gerar relatório diário             status=pending prioridade=0 timeout=5m0s
```

Este é o Forge, versão 0. Ele representa tarefas. Não faz mais nada.

## Milestone

O que você deveria conseguir fazer, agora:

1. Ter um diretório `forge/` com `go.mod` e `main.go`.
2. Rodar `go run .` e ver as três tarefas impressas como acima.
3. Explicar para alguém: o que é um módulo Go, o que é uma struct, a diferença entre value receiver e pointer receiver, o que é um zero value, e o que functional options resolve.
4. Adicionar uma nova opção (`WithTags([]string)`) por conta própria — sem olhar o padrão `WithXxx` de antes. Se você conseguir, pegou o padrão.

Se o terminal imprimiu as três tarefas e você consegue defender cada linha do programa, pronto. Pode avançar.

## A transição

O Forge representa tarefas. Mas ele não _faz_ nada com elas — apenas imprime. Três tarefas estão lá, em `StatusPending`, esperando por algo que nunca vem.

Tarefas existem para serem executadas. Algumas vão rodar rápido. Outras vão demorar. E algumas — você já sabe — vão falhar. Um serviço HTTP fora do ar, um timeout, um JSON mal formatado. O Forge precisa executar essas tarefas e lidar com os dois resultados possíveis: deu certo ou deu errado.

Em Java, você sabe o que acontece quando algo dá errado: uma exceção sobe a pilha até alguém fazer `try/catch`. Em Go, não existem exceções. Isso não é um esquecimento — é uma decisão de design, e ela vai mudar como você escreve cada função que pode falhar.

O próximo passo do Forge é fazê-lo executar tarefas. E, para isso, você vai ter que aprender a lidar com erros de um jeito que provavelmente vai te incomodar antes de te convencer.
