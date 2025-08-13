package scanner

import "time"

// Событие в программе
type Event struct {
	Description string
	UserInput   string
	DateAt      time.Time
}

// Конструктор для создания нового экземпляра Event
func NewEvent(description string, userInput string) Event {
	return Event{
		Description: description,
		UserInput:   userInput,
		DateAt:      time.Now(),
	}
}
