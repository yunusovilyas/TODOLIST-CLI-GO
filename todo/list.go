package todo

// Структура для хранения списка задач
type List struct {
	tasks map[string]Task
}

// Конструктор для создания нового экземпляра List
func NewList() *List {
	return &List{
		tasks: make(map[string]Task),
	}
}

// AddTask добавляет новую задачу в список.
func (l *List) AddTask(task Task) {
	l.tasks[task.Description] = task
}

// ListTasks возвращает все задачи из списка
func (l *List) ListTasks() map[string]Task {
	return l.tasks
}

// DoneTask помечает задачу как выполненную по ее заголовку
func (l *List) DoneTask(description string) error {
	task, ok := l.tasks[description]
	if !ok {
		return ErrTaskNotFound
	}

	task.Done()

	l.tasks[description] = task

	return nil
}

// DeleteTask удаляет задачу из списка по ее заголовку
func (l *List) DeleteTask(description string) error {
	_, ok := l.tasks[description]
	if !ok {
		return ErrTaskNotFound
	}

	delete(l.tasks, description)

	return nil
}
