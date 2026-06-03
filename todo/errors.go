package todo

import "errors"

var ErrorTaskNotFound = errors.New("Задача не найдена")
var ErrorTaskAlreadyExists = errors.New("Задача уже существует")
