package scanner

import "errors"

var (
	ErrNeedExit      = errors.New("Запрос на выход из программы")
	ErrEmptyInput    = errors.New("Пустой ввод")
	ErrWrongArgs     = errors.New("Неверное количество аргументов")
	ErrUnknownCommand = errors.New("Неизвестная команда")
)