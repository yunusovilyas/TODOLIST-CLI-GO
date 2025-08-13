package scanner

import (
	"bufio"
	"errors"
	"os"
	"strings"
	"todoapp/todo"
)

// Чтение пользовательского ввода и обработка команд
type Scanner struct {
	todoList *todo.List

	bufioScanner *bufio.Scanner

	events []Event
}

// Конструктор для создания нового экземпляра Scanner с указанным списком задач
func NewScanner(todoList *todo.List) Scanner {
	return Scanner{
		todoList: todoList,

		bufioScanner: bufio.NewScanner(os.Stdin),
	}
}

// Start запускает бесконечный цикл для обработки пользовательского ввода
func (s *Scanner) Start() {
	for {
		printPrompt()

		ok := s.bufioScanner.Scan()
		if !ok {
			break
		}

		inputString := s.bufioScanner.Text()

		err := s.process(inputString)

		if err != nil {
			if errors.Is(err, ErrNeedExit) {
				printExit()
				return
			}

			printResult(err.Error())
			printHelp()
		}

		eventDescription := ""
		if err != nil {
			eventDescription = err.Error()
		}

		event := NewEvent(eventDescription, inputString)
		s.events = append(s.events, event)
	}
}

// process анализирует пользовательский ввод, определяет команду и вызывает соответствующую функцию
func (s *Scanner) process(inputString string) error {
	fields := strings.Fields(inputString)

	if len(fields) == 0 {
		return ErrEmptyInput
	}

	cmd := fields[0]

	switch cmd {
	case "exit":
		return ErrNeedExit
	case "add":
		return s.cmdAdd(fields)
	case "list":
		return s.cmdList(fields)
	case "del":
		return s.cmdDel(fields)
	case "done":
		return s.cmdDone(fields)
	case "events":
		return s.cmdEvents(fields)
	case "help":
		return s.cmdHelp(fields)
	default:
		return ErrUnknownCommand
	}
}

// cmdAdd добавляет новую задачу в список
func (s *Scanner) cmdAdd(fields []string) error {
	if len(fields) < 3 {
		return ErrWrongArgs
	}

	taskDescription := fields[1]

	taskText := ""
	for i := 2; i < len(fields); i++ {
		taskText += fields[i]
		if i != len(fields)-1 {
			taskText += " "
		}
	}

	task := todo.NewTask(taskDescription, taskText)
	s.todoList.AddTask(task)
	printAdd(taskDescription)

	return nil
}

// cmdList выводит на экран все задачи из списка
func (s *Scanner) cmdList(fields []string) error {
	if len(fields) != 1 {
		return ErrWrongArgs
	}

	tasks := s.todoList.ListTasks()
	printTasks(tasks)

	return nil
}

// cmdDone отмечает задачу как выполненную
func (s *Scanner) cmdDone(fields []string) error {
	if len(fields) != 2 {
		return ErrWrongArgs
	}

	taskDescription := fields[1]
	err := s.todoList.DoneTask(taskDescription)
	if err != nil {
		return err
	}

	printDone(taskDescription)

	return nil
}

// cmdDel удаляет задачу из списка
func (s *Scanner) cmdDel(fields []string) error {
	if len(fields) != 2 {
		return ErrWrongArgs
	}

	taskDescription := fields[1]

	err := s.todoList.DeleteTask(taskDescription)
	if err != nil {
		return err
	}

	printDel(taskDescription)

	return nil
}

// cmdEvents выводит список всех событий, произошедших в программе
func (s *Scanner) cmdEvents(fields []string) error {
	if len(fields) != 1 {
		return ErrWrongArgs
	}

	printEvents(s.events)

	return nil
}

// cmdHelp выводит список доступных команд и их формат
func (s *Scanner) cmdHelp(fields []string) error {
	if len(fields) != 1 {
		return ErrWrongArgs
	}

	printHelp()

	return nil
}
