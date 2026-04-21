package main

import (
	"fmt"
	"time"
)
type Status string

const (
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed Status = "failed"
)

type Tag string
const (
	TagNotification Tag = "notification"
	TagReport Tag = "report"
	TagWebHook Tag = "webhook"
)

type Task struct {
	ID 				 string
	Name       string
	Status     Status
	Priority   int
	MaxRetries int
	Timeout    time.Duration
	Tags			 []string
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
func WithTags(tags []string) TaskOption {
	return func(t *Task) { t.Tags = tags }
}

func NewTask(id, name string, opts ...TaskOption) Task {
	t := Task{
		ID:		id,
		Name: name,
		Status: StatusPending,
		MaxRetries: 3,
		Timeout: 30 * time.Second,
	}
	for _, opt := range opts { // range do python, conta index
			opt(&t) //acessar chave?
	}
	return t
}

func (t *Task) IsTerminal() bool {
    return t.Status == StatusCompleted || t.Status == StatusFailed
}



func main() {
	tags := []string{"notification", "info", "checkpoint"}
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
		NewTask("task-4", "Avisar que terminou",
			WithTimeout(10*time.Minute),
			WithTags(tags),
		),
	}
	fmt.Printf("Forge iniciado - %d tarefas registradas\n\n", len(tasks))
    for _, t := range tasks {
        fmt.Printf("  [%s] %-35s status=%s prioridade=%d timeout=%v\n",
            t.ID, t.Name, t.Status, t.Priority, t.Timeout)
    }
}
