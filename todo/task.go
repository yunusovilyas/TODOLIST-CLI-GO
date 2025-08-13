package todo

import "time"

// Структура для хранения информации о задаче
type Task struct {
	Description string
	Text        string
	IsDone      bool

	CreatedAt time.Time
	DoneAt    *time.Time
}

// Конструктор для создания нового экземпляра Task
func NewTask(description string, text string) Task {
	return Task{
		Description: description,
		Text:        text,
		IsDone:      false,

		CreatedAt: time.Now(),
		DoneAt:    nil,
	}
}

// Done помечает задачу как выполненную и фиксирует время выполнения
func (t *Task) Done() {
	doneTime := time.Now()

	t.IsDone = true
	t.DoneAt = &doneTime
}
